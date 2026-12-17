package app

import (
	"context"
	"net/http"

	"tmeet/internal"
	"tmeet/internal/core/thttp"
	restProxy "tmeet/internal/proxy/rest-proxy"
)

// fetchAppDetail performs a plain GET of the current CLI app info and returns
// the raw response data. It mirrors the request issued by `app get` so the
// read-back output is identical to what a direct `app get` would print.
func fetchAppDetail(ctx context.Context, tmeet *internal.Tmeet) (string, error) {
	queryParams := thttp.QueryParams{}
	queryParams.Set("operator_id", tmeet.UserConfig.OpenId)
	queryParams.Set("operator_id_type", "2") // openId

	req := &thttp.Request{
		ApiURI:      "/v1/cli/app-detail",
		QueryParams: queryParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return "", err
	}
	return rsp.Data, nil
}
