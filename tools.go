package proxyhat

import (
	"context"
	"net/url"
)

// ToolsService exposes the public IP and proxy diagnostic tools.
type ToolsService struct {
	client *Client
}

// IPInfo looks up geolocation and network data for an IP address.
func (s *ToolsService) IPInfo(ctx context.Context, ip string) (map[string]any, error) {
	var out map[string]any
	q := url.Values{"ip": {ip}}
	if err := s.client.doRequestWithParams(ctx, "GET", "tools/ip-info", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ProxyCheck tests proxies given as newline-separated "host:port:user:pass"
// lines. The endpoint is public; when the server has Turnstile enabled it
// requires turnstileToken for every caller, including API-key requests.
// The result items are returned as generic maps under "results".
func (s *ToolsService) ProxyCheck(ctx context.Context, proxies string, turnstileToken *string) (map[string]any, error) {
	body := map[string]any{"proxies": proxies}
	if turnstileToken != nil {
		body["cf_turnstile_token"] = *turnstileToken
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, "POST", "tools/proxy-check", body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
