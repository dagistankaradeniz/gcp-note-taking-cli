// Package client is the HTTP client for the Quillink /v1 API.
package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const DefaultAPIBase = "https://note-taking-app-prod.web.app"

// Busy, when set, is called as each /v1 request starts and returns what
// to call once it's answered -- the CLI hangs its "working…" spinner on
// it. Left nil, nothing is shown.
var Busy func() (done func())

func busy() func() {
	if Busy == nil {
		return func() {}
	}
	return Busy()
}

// ProblemDetail mirrors the backend's RFC 7807 error shape, scoped to
// every /v1 response (see gcp-note-taking-backend app/models/api_access.py).
type ProblemDetail struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// APIError wraps a non-2xx /v1 response so callers can branch on Status
// for exit codes (see internal/output/exitcodes.go).
type APIError struct {
	Status  int
	Title   string
	Detail  string
	RawBody string
}

// folderLockedDetail: the API's 423 for an item inside a password-locked
// folder (backend app/services/folder_locks.py). Locked folders open only
// in the app, so the message says where to go.
const folderLockedDetail = "folder_locked"

func (e *APIError) Error() string {
	if e.Status == http.StatusLocked && e.Detail == folderLockedDetail {
		return "this is in a locked folder: unlock the folder in the Quillink app, or move the item out of it"
	}
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s", e.Title, e.Detail)
	}
	return e.Title
}

// requireHTTPS refuses plain HTTP, except to this machine (local backend):
// over HTTP the bearer token -- or, during login, the newly issued one --
// would cross the network in clear text.
func requireHTTPS(u *url.URL) error {
	if u.Scheme == "https" {
		return nil
	}
	host := u.Hostname()
	if u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1") {
		return nil
	}
	return fmt.Errorf("refusing to connect to %s://%s: the API base must use https (http is only allowed for localhost)", u.Scheme, u.Host)
}

// keepAlive, once set, makes every Client reuse one transport per API base
// (kept in sharedTransports) instead of opening a connection per request.
var (
	keepAlive        bool
	sharedTransports sync.Map // API base -> *http.Transport
)

// KeepConnections reuses connections between requests, for the interactive
// session: each command then skips the TLS handshake. Connections are
// dropped well before a server would close them, which keeps clear of the
// idle-close race described in New.
func KeepConnections() {
	keepAlive = true
}

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
	// strictTLS: the post-quantum TLS rule applies (see pqtls.go).
	strictTLS bool
	// Refresh, when set, gets a new access token after a 401 (an expired
	// one-hour login token); the request is then tried once more.
	Refresh func() (string, error)
}

// retryUnauthorized runs send, and once more with a refreshed token if it
// was refused with 401 and the client can refresh.
func (c *Client) retryUnauthorized(send func() error) error {
	err := send()
	var apiErr *APIError
	if c.Refresh == nil || !errors.As(err, &apiErr) || apiErr.Status != http.StatusUnauthorized {
		return err
	}
	token, rerr := c.Refresh()
	if rerr != nil {
		return rerr
	}
	c.Token = token
	return send()
}

func New(baseURL, token string) *Client {
	transport := transportFor(baseURL, keepAlive)
	if keepAlive {
		cached, _ := sharedTransports.LoadOrStore(baseURL, transport)
		transport = cached.(*http.Transport)
	}
	return &Client{
		strictTLS: transport.TLSClientConfig != nil,
		BaseURL:   baseURL,
		Token:     token,
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
			// A low-frequency CLI (single request, or a device-grant poll
			// every few seconds) gains nothing from keep-alive connection
			// reuse but is exposed to the classic Go http.Client race: the
			// server closes an idle pooled connection right as a new
			// request tries to reuse it, surfacing as a bare EOF instead
			// of a clean error. One connection per request avoids it.
			Transport: transport,
			// Never follow a redirect down to plain HTTP.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return requireHTTPS(req.URL)
			},
		},
	}
}

// Do issues a /v1 request. path must start with "/v1/". body, if non-nil,
// is marshaled as the JSON request body. out, if non-nil, receives the
// unmarshaled JSON response body.
func (c *Client) Do(method, path string, query url.Values, body, out any) error {
	return c.retryUnauthorized(func() error { return c.do(method, path, query, body, out) })
}

func (c *Client) do(method, path string, query url.Values, body, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if err := requireHTTPS(req.URL); err != nil {
		return err
	}
	if c.Token == "" {
		return fmt.Errorf("not logged in; run `quillink login` or set QUILLINK_TOKEN")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "quillink-cli/"+Version)
	// The usage-tracking middleware reads this specific header, not
	// User-Agent (see gcp-note-taking-backend app/middleware/auth.py) --
	// this is what lets a CLI version be deprecated deliberately (see CLI
	// Access Confluence page, "Distribution").
	req.Header.Set("X-Client-Version", "quillink-cli/"+Version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	done := busy()
	resp, err := c.HTTP.Do(req)
	err = explainTLSError(err, c.strictTLS)
	if err != nil {
		done()
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	done()
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var problem ProblemDetail
		apiErr := &APIError{Status: resp.StatusCode, RawBody: string(respBody)}
		if json.Unmarshal(respBody, &problem) == nil && problem.Title != "" {
			apiErr.Title = problem.Title
			apiErr.Detail = problem.Detail
		} else {
			apiErr.Title = http.StatusText(resp.StatusCode)
			apiErr.Detail = string(respBody)
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// DoRaw issues a GET /v1 request and returns the raw response body
// unparsed -- for endpoints that return plain text/markdown or NDJSON
// rather than a single JSON document (see note_export.go).
func (c *Client) DoRaw(path string, query url.Values) ([]byte, error) {
	var out []byte
	err := c.retryUnauthorized(func() error {
		var err error
		out, err = c.doRaw(path, query)
		return err
	})
	return out, err
}

func (c *Client) doRaw(path string, query url.Values) ([]byte, error) {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if err := requireHTTPS(req.URL); err != nil {
		return nil, err
	}
	if c.Token == "" {
		return nil, fmt.Errorf("not logged in; run `quillink login` or set QUILLINK_TOKEN")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "quillink-cli/"+Version)
	req.Header.Set("X-Client-Version", "quillink-cli/"+Version)

	done := busy()
	resp, err := c.HTTP.Do(req)
	err = explainTLSError(err, c.strictTLS)
	if err != nil {
		done()
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	done()
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var problem ProblemDetail
		apiErr := &APIError{Status: resp.StatusCode, RawBody: string(respBody)}
		if json.Unmarshal(respBody, &problem) == nil && problem.Title != "" {
			apiErr.Title = problem.Title
			apiErr.Detail = problem.Detail
		} else {
			apiErr.Title = http.StatusText(resp.StatusCode)
			apiErr.Detail = string(respBody)
		}
		return nil, apiErr
	}
	return respBody, nil
}

// DeviceCodeRequest/Response and OAuthTokenResponse are unauthenticated
// endpoints (RFC 8628) called without a bearer token, so they bypass Do.
func (c *Client) PostPublic(path string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode request body: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, c.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if err := requireHTTPS(req.URL); err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "quillink-cli/"+Version)
	req.Header.Set("X-Client-Version", "quillink-cli/"+Version)

	resp, err := c.HTTP.Do(req)
	err = explainTLSError(err, c.strictTLS)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var problem struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(respBody, &problem)
		return &APIError{Status: resp.StatusCode, Title: "request failed", Detail: problem.Detail, RawBody: string(respBody)}
	}

	if out != nil && len(respBody) > 0 {
		return json.Unmarshal(respBody, out)
	}
	return nil
}
