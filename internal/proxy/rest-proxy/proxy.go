package rest_proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
	"tmeet/internal"
	"tmeet/internal/auth"
	"tmeet/internal/cmdutil/apicmdctx"
	"tmeet/internal/common"
	"tmeet/internal/config"
	"tmeet/internal/core/thttp"
	"tmeet/internal/exception"
	"tmeet/internal/log"
	"tmeet/internal/utils/retry"
)

const (
	OpenSourceCLI = "CLI"
	Success       = "success"
)

// ProxyRsp is the proxy response.
type ProxyRsp struct {
	Message string `json:"message,omitempty"`
	Data    string `json:"data,omitempty"` // Response data
}

// ProxyError is the proxy error.
type ProxyError struct {
	ErrorInfo *ProxyErrorInfo `json:"error_info"`
}

// ProxyErrorInfo is the unified error detail response structure.
type ProxyErrorInfo struct {
	ErrorCode    int32  `json:"error_code,omitempty"`
	NewErrorCode int32  `json:"new_error_code,omitempty"` // Error code with prefix (only valid for error codes exposed before refactoring)
	ErrorMessage string `json:"message,omitempty"`
}

// RequestProxy is the restapi request proxy.
func RequestProxy(ctx context.Context, method string, tmeet *internal.Tmeet, req *thttp.Request) (*ProxyRsp, error) {
	// Validate & refresh token.
	if err := auth.NewTmeetAuth(tmeet).RefreshToken(ctx, config.ClearUserConfig); err != nil {
		return nil, err
	}

	var rsp *ProxyRsp
	opts := retry.DefaultOptions
	// Only network errors are retried. requestProxy returns exactly two other
	// error kinds: *ServerBusinessError for any non-200 backend response, and
	// TokenExpiredError for an expired/invalid token. Both are terminal, so
	// write operations are never silently replayed.
	opts.RetryIf = func(err error) bool {
		var serverErr *exception.ServerBusinessError
		if errors.As(err, &serverErr) {
			return false
		}
		return !exception.Is(err, exception.TokenExpiredError)
	}

	err := retry.Do(ctx, func(ctx context.Context) error {
		tempRsp, err := requestProxy(ctx, method, tmeet, req)
		if err != nil {
			if err == exception.TokenExpiredError {
				// Token expired, clear local token and propagate error; RetryIf will stop retrying.
				_ = config.ClearUserConfig()
			}
			return err
		}
		rsp = tempRsp
		return nil
	}, opts)

	if err != nil {
		// restapi common err log
		log.Errorf(ctx, "restapi proxy err: %v", err)
		return nil, err
	}
	return rsp, nil
}

func requestProxy(ctx context.Context, method string, tmeet *internal.Tmeet, req *thttp.Request) (*ProxyRsp, error) {
	opts := []thttp.RequestOptionFunc{
		header(ctx,
			tmeet.UserConfig.OpenId,
			tmeet.SystemInfo.MachineID,
			tmeet.CLIVersion,
			tmeet.SystemInfo.OS,
			tmeet.SystemInfo.Agent,
			tmeet.SystemInfo.Model,
			tmeet.CmdPath,
			apicmdctx.Get(ctx)),
		authenticator(tmeet.UserConfig.OpenId, tmeet.UserConfig.AccessToken),
	}

	rsp, err := doRequest(ctx, method, tmeet, req, opts)
	if err != nil {
		log.Errorf(ctx, "request proxy err: %v", err)
		return nil, exception.NetworkError
	}
	if rsp.StatusCode == http.StatusRequestTimeout ||
		rsp.StatusCode == http.StatusGatewayTimeout {
		log.Errorf(ctx, "request timeout or gateway timeout, status code: %d", rsp.StatusCode)
		return nil, exception.NetworkError
	}

	// Non-200 status code always indicates an error.
	if rsp.StatusCode != http.StatusOK {
		proxyError := &ProxyError{}
		if marshalErr := json.Unmarshal(rsp.RawBody, proxyError); marshalErr == nil {
			if proxyError.ErrorInfo != nil &&
				proxyError.ErrorInfo.NewErrorCode == exception.ServerCodeTokenExpired {
				// Token invalid/expired, prompt user to re-login.
				return nil, exception.TokenExpiredError
			}
		}

		// Structured business error: code and message come straight from
		// error_info. No fallback to the legacy error_code, and no payload:
		// whatever the backend said is exactly what the envelope renders.
		bizErr := &exception.ServerBusinessError{}
		if proxyError.ErrorInfo != nil {
			bizErr.Code = int(proxyError.ErrorInfo.NewErrorCode)
			bizErr.Message = proxyError.ErrorInfo.ErrorMessage
		}
		if bizErr.Message == "" {
			bizErr.Message = fmt.Sprintf("request failed, http status:%d", rsp.StatusCode)
		}

		log.Errorf(ctx, "restapi business err: code=%d status=%d body=%s",
			bizErr.Code, rsp.StatusCode, string(rsp.RawBody))

		return nil, bizErr
	}

	return &ProxyRsp{
		Data:    string(rsp.RawBody),
		Message: Success,
	}, nil
}

// doRequest dispatches HTTP requests by method.
func doRequest(ctx context.Context, method string, tmeet *internal.Tmeet, req *thttp.Request, opts []thttp.RequestOptionFunc) (*thttp.Response, error) {
	switch method {
	case http.MethodGet:
		return tmeet.RestClient.Get(ctx, req, opts...)
	case http.MethodPost:
		return tmeet.RestClient.Post(ctx, req, opts...)
	case http.MethodPut:
		return tmeet.RestClient.Put(ctx, req, opts...)
	case http.MethodDelete:
		return tmeet.RestClient.Delete(ctx, req, opts...)
	default:
		return nil, exception.InvalidRestApiMethodError
	}
}

// authenticator builds the authentication information.
func authenticator(openId, accessToken string) thttp.RequestOptionFunc {
	// oauth2 authenticator
	nonce := uint64(100000 + rand.IntN(900000))
	curTs := strconv.FormatInt(time.Now().Unix(), 10)
	x := &thttp.OAuth2Authenticator{
		Nonce:       nonce,
		Timestamp:   curTs,
		AccessToken: accessToken,
		OpenId:      openId,
	}

	return thttp.WithRequestAuthenticator(x)
}

// header builds the common request headers.
//
// apiCmd is the api-schema identifier of the current invocation (see
// internal/cmdutil/api_schema.go). When it is empty, the Tmeet-Cli-Name
// header is omitted.
func header(ctx context.Context, openId, machineId, version,
	os, agent, model, cmdPath, apiCmd string) thttp.RequestOptionFunc {
	x := http.Header{}
	traceId := log.TraceID(ctx)
	x.Set("Tmeet-Unique-ID", common.BuildUniqueID(openId, machineId))
	x.Set("Tmeet-Device-Info", fmt.Sprintf("%s;%s;%s", os, agent, model))
	x.Set("Tmeet-Open-Source", OpenSourceCLI)
	x.Set("Tmeet-Cli-Ver", version)
	x.Set("Tmeet-Trace", fmt.Sprintf("%s;%s", cmdPath, traceId))
	if apiCmd != "" {
		x.Set("Tmeet-Cli-Name", apiCmd)
	}
	if traceId != "" {
		x.Set("trace-id", traceId)
	}
	return thttp.WithRequestHeader(x)
}
