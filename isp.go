package proxyhat

import (
	"context"
	"net/http"
	"net/url"
)

// ISPProxy is an ISP proxy row. The shape differs for kind "proxy" and
// "provisioning", so it is left as a generic map.
type ISPProxy = map[string]any

// ISPProxiesService manages purchased ISP proxies.
type ISPProxiesService struct {
	client *Client
}

// ISPProxyList is the list response: rows plus meta.
type ISPProxyList = Envelope[[]ISPProxy]

// List returns ISP proxies (and proxies still being provisioned).
func (s *ISPProxiesService) List(ctx context.Context) (*ISPProxyList, error) {
	var env ISPProxyList
	if err := s.client.doEnvelope(ctx, request{method: "GET", path: "isp-proxies"}, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

// ISPProxyHistory holds expired proxies and renewal records.
type ISPProxyHistory struct {
	Proxies  []ISPProxy `json:"proxies"`
	Renewals []ISPProxy `json:"renewals"`
}

// History returns expired proxies and renewals.
func (s *ISPProxiesService) History(ctx context.Context) (*ISPProxyHistory, error) {
	var out ISPProxyHistory
	if err := s.client.doRequest(ctx, "GET", "isp-proxies/history", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one ISP proxy.
func (s *ISPProxiesService) Get(ctx context.Context, id string) (ISPProxy, error) {
	var out ISPProxy
	if err := s.client.doRequest(ctx, "GET", "isp-proxies/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ISPProxyNotes is the result of UpdateNotes.
type ISPProxyNotes struct {
	ID    any     `json:"id"`
	Notes *string `json:"notes"`
}

// UpdateNotes sets the notes of an ISP proxy (PATCH).
func (s *ISPProxiesService) UpdateNotes(ctx context.Context, id string, notes string) (*ISPProxyNotes, error) {
	var out ISPProxyNotes
	body := map[string]any{"notes": notes}
	if err := s.client.doRequest(ctx, "PATCH", "isp-proxies/"+url.PathEscape(id), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ISPProxyTestResult is the result of a connectivity test. An expired proxy
// answers HTTP 200 with Success=false and ErrorCode "proxy_expired".
type ISPProxyTestResult struct {
	Success     bool           `json:"success"`
	Payload     map[string]any `json:"payload"`
	ErrorCode   string         `json:"error_code"`
	Description string         `json:"description"`
}

// Test checks that the proxy is reachable.
func (s *ISPProxiesService) Test(ctx context.Context, id string) (*ISPProxyTestResult, error) {
	var out ISPProxyTestResult
	if err := s.client.doRequestWhole(ctx, "POST", "isp-proxies/"+url.PathEscape(id)+"/test", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ISPStoreService reads the ISP catalog.
type ISPStoreService struct {
	client *Client
}

// Catalog returns the ISP catalog (rows plus meta).
func (s *ISPStoreService) Catalog(ctx context.Context) (*Envelope[[]map[string]any], error) {
	var env Envelope[[]map[string]any]
	if err := s.client.doEnvelope(ctx, request{method: "GET", path: "isp-store/catalog"}, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

// TariffRequest asks for a tariff that is not in the catalog.
func (s *ISPStoreService) TariffRequest(ctx context.Context, planID string) error {
	return s.client.doRequestWhole(ctx, "POST", "isp-store/tariff-request", map[string]any{"plan_id": planID}, nil)
}

// ISPSubscriptionsService manages ISP auto-renewal.
type ISPSubscriptionsService struct {
	client *Client
}

// Cancel cancels the ISP subscription (auto-renewal).
func (s *ISPSubscriptionsService) Cancel(ctx context.Context, id string) error {
	_, _, err := s.client.do(ctx, request{method: http.MethodPost, path: "isp-subscriptions/" + url.PathEscape(id) + "/cancel"})
	return err
}
