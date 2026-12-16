// Package proxyhat provides a Go client for the ProxyHat API (https://api.proxyhat.com/v1).
//
// Usage:
//
//	client := proxyhat.NewClient("your-api-key")
//	subs, err := client.SubUsers.List(context.Background())
//
// Traffic is always integer bytes, 1 GB = 10^9 bytes. Use GB(5) to write
// five gigabytes.
package proxyhat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.proxyhat.com/v1"
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the number of retries after the first attempt.
	DefaultMaxRetries = 2
)

// Client manages communication with the ProxyHat API.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int
	// sleep waits between retries; replaced in tests.
	sleep func(ctx context.Context, d time.Duration) error

	Auth             *AuthService
	SubUsers         *SubUsersService
	SubUserGroups    *SubUserGroupsService
	Locations        *LocationsService
	Analytics        *AnalyticsService
	ProxyPresets     *ProxyPresetsService
	ProxyDescriptors *ProxyDescriptorsService
	Profile          *ProfileService
	Coupons          *CouponsService
	Plans            *PlansService
	Payments         *PaymentsService
	Subscription     *SubscriptionService
	ISPProxies       *ISPProxiesService
	ISPStore         *ISPStoreService
	ISPSubscriptions *ISPSubscriptionsService
	Tools            *ToolsService
	Reseller         *ResellerService
}

// NewClient creates a new ProxyHat API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{},
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		sleep:      sleepCtx,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.httpClient.Timeout = c.timeout

	c.Auth = &AuthService{client: c}
	c.SubUsers = &SubUsersService{client: c}
	c.SubUserGroups = &SubUserGroupsService{client: c}
	c.Locations = &LocationsService{client: c}
	c.Analytics = &AnalyticsService{client: c}
	c.ProxyPresets = &ProxyPresetsService{client: c}
	c.ProxyDescriptors = &ProxyDescriptorsService{client: c}
	c.Profile = &ProfileService{client: c}
	c.Coupons = &CouponsService{client: c}
	c.Plans = &PlansService{client: c}
	c.Payments = &PaymentsService{client: c}
	c.Subscription = &SubscriptionService{client: c}
	c.ISPProxies = &ISPProxiesService{client: c}
	c.ISPStore = &ISPStoreService{client: c}
	c.ISPSubscriptions = &ISPSubscriptionsService{client: c}
	c.Tools = &ToolsService{client: c}
	c.Reseller = newResellerService(c)

	return c
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// request describes one API call.
type request struct {
	method  string
	path    string
	query   url.Values
	body    any
	headers map[string]string
	// accept overrides the Accept header (used for file downloads).
	accept string
}

// canRetryServerError reports whether 5xx / connection errors may be retried
// for the method. POST (and PATCH) are never retried on those: the request may
// already have been applied (a second POST /payments could charge twice).
func canRetryServerError(method string) bool {
	switch method {
	case http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodHead:
		return true
	}
	return false
}

func retryableStatus(code int) bool {
	return code == http.StatusBadGateway || code == http.StatusServiceUnavailable || code == http.StatusGatewayTimeout
}

// backoff returns the wait before retry number attempt (0-based).
func backoff(attempt int) time.Duration {
	d := 500 * time.Millisecond << uint(attempt)
	if d > 8*time.Second {
		d = 8 * time.Second
	}
	return d
}

// do sends the request, retrying per the rules above. On success it returns
// the response with its body already read (resp.Body is a replayable reader)
// and the body bytes. On an API error it returns *Error / *RateLimitError.
func (c *Client) do(ctx context.Context, r request) (*http.Response, []byte, error) {
	var payload []byte
	if r.body != nil {
		b, err := json.Marshal(r.body)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		payload = b
	}

	reqURL := strings.TrimRight(c.baseURL, "/") + "/" + strings.TrimLeft(r.path, "/")
	if len(r.query) > 0 {
		reqURL += "?" + r.query.Encode()
	}

	// A one-time twofa_code is spent on first use: never replay it.
	oneTime := hasOneTimeCode(payload)
	for attempt := 0; ; attempt++ {
		var bodyReader io.Reader
		if payload != nil {
			bodyReader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, r.method, reqURL, bodyReader)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		accept := r.accept
		if accept == "" {
			accept = "application/json"
		}
		req.Header.Set("Accept", accept)
		req.Header.Set("User-Agent", userAgent())
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range r.headers {
			req.Header.Set(k, v)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() == nil && attempt < c.maxRetries && canRetryServerError(r.method) && !oneTime {
				if serr := c.sleep(ctx, backoff(attempt)); serr != nil {
					return nil, nil, serr
				}
				continue
			}
			return nil, nil, fmt.Errorf("request failed: %w", err)
		}

		body, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr != nil {
			if ctx.Err() == nil && attempt < c.maxRetries && canRetryServerError(r.method) && !oneTime {
				if serr := c.sleep(ctx, backoff(attempt)); serr != nil {
					return nil, nil, serr
				}
				continue
			}
			return nil, nil, fmt.Errorf("failed to read response body: %w", rerr)
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))

		if attempt < c.maxRetries {
			switch {
			case resp.StatusCode == http.StatusTooManyRequests && !oneTime:
				// 429 means the request was rejected before running: safe for any method,
				// except a request carrying a one-time twofa_code (a retry would
				// replay a spent TOTP).
				wait := parseRetryAfter(resp.Header.Get("Retry-After"))
				if wait == 0 {
					wait = backoff(attempt)
				}
				if serr := c.sleep(ctx, wait); serr != nil {
					return nil, nil, serr
				}
				continue
			case retryableStatus(resp.StatusCode) && canRetryServerError(r.method) && !oneTime:
				wait := parseRetryAfter(resp.Header.Get("Retry-After"))
				if wait == 0 {
					wait = backoff(attempt)
				}
				if serr := c.sleep(ctx, wait); serr != nil {
					return nil, nil, serr
				}
				continue
			}
		}

		if err := checkResponse(resp, body); err != nil {
			return nil, nil, err
		}
		return resp, body, nil
	}
}

// unwrap returns the part of body to decode: "payload", else "data", else the whole body.
func unwrap(body []byte) []byte {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err == nil {
		if payload, ok := envelope["payload"]; ok {
			return payload
		}
		if data, ok := envelope["data"]; ok {
			return data
		}
	}
	return body
}

func decode(body []byte, result any, whole bool) error {
	if result == nil {
		return nil
	}
	if !whole {
		body = unwrap(body)
	}
	if len(bytes.TrimSpace(body)) == 0 || string(bytes.TrimSpace(body)) == "null" {
		return nil
	}
	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}
	return nil
}

// doRequest sends a JSON body (or none) and decodes the unwrapped payload into result.
func (c *Client) doRequest(ctx context.Context, method, path string, body any, result any) error {
	_, b, err := c.do(ctx, request{method: method, path: path, body: body})
	if err != nil {
		return err
	}
	return decode(b, result, false)
}

// doRequestWithParams sends a request with query parameters.
func (c *Client) doRequestWithParams(ctx context.Context, method, path string, params url.Values, result any) error {
	_, b, err := c.do(ctx, request{method: method, path: path, query: params})
	if err != nil {
		return err
	}
	return decode(b, result, false)
}

// doRequestWhole decodes the whole response body, with no envelope unwrapping.
func (c *Client) doRequestWhole(ctx context.Context, method, path string, body any, result any) error {
	_, b, err := c.do(ctx, request{method: method, path: path, body: body})
	if err != nil {
		return err
	}
	return decode(b, result, true)
}

// doEnvelope decodes the full {success,payload,meta,errors,description} envelope.
func (c *Client) doEnvelope(ctx context.Context, r request, env any) error {
	_, b, err := c.do(ctx, r)
	if err != nil {
		return err
	}
	return decode(b, env, true)
}

// doRequestRaw returns the HTTP response of a successful call with its body
// still readable (for file downloads). The caller should close the body.
func (c *Client) doRequestRaw(ctx context.Context, method, path string, params url.Values) (*http.Response, error) {
	resp, _, err := c.do(ctx, request{method: method, path: path, query: params, accept: "*/*"})
	return resp, err
}

// Envelope is the standard {success,payload,meta,errors,description} response.
type Envelope[T any] struct {
	Success     bool            `json:"success"`
	Payload     T               `json:"payload"`
	Meta        json.RawMessage `json:"meta,omitempty"`
	Errors      any             `json:"errors,omitempty"`
	Description string          `json:"description,omitempty"`
}

// Page is a Laravel paginator, used by the reseller list endpoints.
type Page[T any] struct {
	Data        []T `json:"data"`
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
}

// hasOneTimeCode reports whether a request body carries a TOTP code, which is
// spent on first use and so must never be replayed by a retry.
func hasOneTimeCode(payload []byte) bool {
	return bytes.Contains(payload, []byte(`"twofa_code"`)) || bytes.Contains(payload, []byte(`"two_factor_code"`))
}
