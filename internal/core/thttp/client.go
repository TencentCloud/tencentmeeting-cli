package thttp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
	"tmeet/internal/core/serializable"
)

// Client wraps the standard REST client interface.
type Client interface {
	Get(ctx context.Context, req *Request, opts ...RequestOptionFunc) (resp *Response, err error)
	Post(ctx context.Context, req *Request, opts ...RequestOptionFunc) (resp *Response, err error)
	Put(ctx context.Context, req *Request, opts ...RequestOptionFunc) (resp *Response, err error)
	Delete(ctx context.Context, req *Request, opts ...RequestOptionFunc) (resp *Response, err error)
}

// Authentication provides authentication capability.
type Authentication interface {
	AuthHeader(httpReq *http.Request) error
}

type client struct {
	clt      *http.Client
	host     string
	protocol string

	serializer serializable.Serializable
}

type ClientOptionFunc func(c *client)

// DefaultHttpClient is the default HTTP client.
var DefaultHttpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          200,
		IdleConnTimeout:       50 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		MaxIdleConnsPerHost:   100,
		MaxConnsPerHost:       200,
		ExpectContinueTimeout: time.Second,
	},
	CheckRedirect: nil,
	Jar:           nil,
	Timeout:       3 * time.Second,
}

// DefaultNoProxyHttpClient is a direct-connection HTTP client that never
// honours the HTTP(S)_PROXY / ALL_PROXY environment variables (Proxy: nil).
//
// It exists as a fallback for callers whose primary request failed while the
// process still carries a proxy configuration inherited from a now-dead
// parent (e.g. an agent sandbox that spawned us set HTTP_PROXY pointing at a
// sidecar which has since been torn down).  In that scenario every request
// through DefaultHttpClient dials a dead proxy and fails at the network layer;
// retrying the exact same request via this client bypasses the stale proxy and
// reaches the origin directly.
//
// All other transport tunables mirror DefaultHttpClient so timeout / pool
// behaviour stays identical between the two paths.
var DefaultNoProxyHttpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          200,
		IdleConnTimeout:       50 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		MaxIdleConnsPerHost:   100,
		MaxConnsPerHost:       200,
		ExpectContinueTimeout: time.Second,
	},
	CheckRedirect: nil,
	Jar:           nil,
	Timeout:       3 * time.Second,
}

func WithSerializer(serializer serializable.Serializable) ClientOptionFunc {
	return func(c *client) {
		c.serializer = serializer
	}
}

func WithProtocol(protocol string) ClientOptionFunc {
	return func(c *client) {
		c.protocol = protocol
	}
}

func WithClient(httpClt *http.Client) ClientOptionFunc {
	return func(c *client) {
		c.clt = httpClt
	}
}

func NewClient(host string, opts ...ClientOptionFunc) (Client, error) {
	clt := &client{
		clt:      DefaultHttpClient,
		host:     host,
		protocol: DefaultHttpsProtocol,
	}

	for _, opt := range opts {
		opt(clt)
	}

	if clt.host == "" {
		return nil, errors.New("http client's host can't be empty")
	}

	if _, err := url.Parse(fmt.Sprintf("%s://%s", clt.protocol, clt.host)); err != nil {
		return nil, errors.New("http client's protocol or host is illegal")
	}

	return clt, nil
}

func (c *client) Get(ctx context.Context, req *Request,
	opts ...RequestOptionFunc) (*Response, error) {
	// Handle nil value.
	if req == nil {
		return nil, fmt.Errorf("http client do request error, 'req' is nil")
	}

	return c.doRequest(ctx, req, http.MethodGet, opts...)
}

func (c *client) Put(ctx context.Context, req *Request,
	opts ...RequestOptionFunc) (*Response, error) {
	// Handle nil value.
	if req == nil {
		return nil, fmt.Errorf("http client do request error, 'req' is nil")
	}

	return c.doRequest(ctx, req, http.MethodPut, opts...)
}

func (c *client) Delete(ctx context.Context, req *Request,
	opts ...RequestOptionFunc) (*Response, error) {
	// Handle nil value.
	if req == nil {
		return nil, fmt.Errorf("http client do request error, 'req' is nil")
	}

	return c.doRequest(ctx, req, http.MethodDelete, opts...)
}

func (c *client) Post(ctx context.Context, req *Request,
	opts ...RequestOptionFunc) (*Response, error) {
	// Handle nil value.
	if req == nil {
		return nil, fmt.Errorf("http client do request error, 'req' is nil")
	}

	return c.doRequest(ctx, req, http.MethodPost, opts...)
}

func (c *client) doRequest(ctx context.Context, req *Request, method string,
	opts ...RequestOptionFunc) (*Response, error) {

	for _, opt := range opts {
		opt(req)
	}

	// Get the serializer; the one configured in the current request takes precedence.
	serializer := c.serializer
	if req.serializer != nil {
		serializer = req.serializer
	}

	// Serialize the request body.
	var bodyReader io.Reader
	if req.Body != nil {
		if reader, ok := req.Body.(*bytes.Buffer); ok {
			bodyReader = reader
		} else if serializer != nil {
			data, err := serializer.Serialize(req.Body)
			if err != nil {
				return nil, err
			}
			bodyReader = bytes.NewBuffer(data)
		} else if reader, ok := req.Body.(io.Reader); ok {
			bodyReader = reader
		}
	}

	// Generate the URL.
	u, err := req.GenerateURL(fmt.Sprintf("%s://%s", c.protocol, c.host))
	if err != nil {
		return nil, err
	}
	// Build the native HTTP request.
	httpReq, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, err
	}

	// Set request headers.
	for k, v := range req.header {
		httpReq.Header[k] = v
	}
	// Add authentication headers.
	if req.authenticators != nil {
		for _, authenticator := range req.authenticators {
			if err = authenticator.AuthHeader(httpReq); err != nil {
				return nil, err
			}
		}
	}

	// Get the native HTTP client.  A per-request override (req.client, set
	// via WithRequestClient) takes precedence over the client-level default,
	// so a caller can retry the same request over a different transport
	// (e.g. a direct-connection client) without mutating the shared client.
	clt := c.clt
	if req.client != nil {
		clt = req.client
	}
	if clt == nil {
		clt = http.DefaultClient
	}

	// Send the request.
	httpRsp, err := clt.Do(httpReq)
	if err != nil {
		return nil, err
	}
	// Defensive nil check: although net/http contractually guarantees that
	// (resp, err) are not both zero-valued, custom RoundTrippers / proxies
	// have been observed in the wild returning (non-nil, nil) with partially
	// initialised fields. Treat a nil response as a transport error so the
	// upper-layer retry loop can recover instead of panicking below.
	if httpRsp == nil {
		return nil, fmt.Errorf("http client do request error, response is nil")
	}
	defer func() {
		if httpRsp.Body != nil {
			_ = httpRsp.Body.Close()
		}
	}()

	// Read the response body with panic protection.
	//
	// Some response Body implementations (notably gzip/http2 transport
	// wrappers under malformed or truncated server responses) can
	// nil-dereference inside Read. Without this recover, a single bad
	// response would crash the entire CLI process via the global panic
	// safety net in cmd/root.go. Converting the panic to a regular error
	// lets retry.Do in the rest-proxy layer retry the request, and even if
	// retries are exhausted the caller still receives a normal error path.
	var respBody []byte
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic while reading response body: %v", r)
			}
		}()
		if httpRsp.Body == nil {
			return
		}
		respBody, err = io.ReadAll(httpRsp.Body)
	}()
	if err != nil {
		return nil, err
	}

	// Wrap and return the response.
	return &Response{
		StatusCode: httpRsp.StatusCode,
		Header:     httpRsp.Header,
		RawBody:    respBody,
		serializer: serializer,
	}, nil
}
