package proxyhat

import "context"

// AnalyticsService handles analytics endpoints (all POST).
type AnalyticsService struct {
	client *Client
}

// Period selects the analytics window.
type Period int

const (
	Period24h Period = 1 // last 24 hours (default)
	Period7d  Period = 2 // last 7 days
	Period30d Period = 3 // last 30 days
	Period90d Period = 4 // last 90 days
)

// AnalyticsParams are the parameters shared by the analytics endpoints.
// All fields are optional; the zero value means the last 24 hours, all users, UTC.
type AnalyticsParams struct {
	// User is a sub-user uuid, or "All Users" (the default).
	User string `json:"user,omitempty"`
	// Agent is "you", "client:<uuid>" or "key:<id>".
	Agent string `json:"agent,omitempty"`
	// Period is one of Period24h..Period90d. 0 sends nothing (server default: 24h).
	Period Period `json:"period,omitempty"`
	// Timezone is an IANA name such as "Europe/Berlin" (server default: UTC).
	Timezone string `json:"timezone,omitempty"`
}

// DomainBreakdownParams adds Limit (1..500, server default 50) to AnalyticsParams.
type DomainBreakdownParams struct {
	AnalyticsParams
	Limit int `json:"limit,omitempty"`
}

func orEmpty(p *AnalyticsParams) any {
	if p == nil {
		return map[string]any{}
	}
	return p
}

// Traffic returns the traffic time series (bytes per bucket).
func (s *AnalyticsService) Traffic(ctx context.Context, params *AnalyticsParams) (*TimeSeriesResponse, error) {
	var result TimeSeriesResponse
	if err := s.client.doRequestWhole(ctx, "POST", "traffic", orEmpty(params), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// TrafficTotal returns total traffic bytes for the period and the previous one.
func (s *AnalyticsService) TrafficTotal(ctx context.Context, params *AnalyticsParams) (*TotalResponse, error) {
	var result TotalResponse
	if err := s.client.doRequestWhole(ctx, "POST", "traffic/period-total", orEmpty(params), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Requests returns the request-count time series.
func (s *AnalyticsService) Requests(ctx context.Context, params *AnalyticsParams) (*TimeSeriesResponse, error) {
	var result TimeSeriesResponse
	if err := s.client.doRequestWhole(ctx, "POST", "requests", orEmpty(params), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RequestsTotal returns the total request count for the period and the previous one.
func (s *AnalyticsService) RequestsTotal(ctx context.Context, params *AnalyticsParams) (*TotalResponse, error) {
	var result TotalResponse
	if err := s.client.doRequestWhole(ctx, "POST", "requests/period-total", orEmpty(params), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DomainBreakdown returns per-domain bandwidth (bytes) and request counts.
func (s *AnalyticsService) DomainBreakdown(ctx context.Context, params *DomainBreakdownParams) (*DomainBreakdownResponse, error) {
	var result DomainBreakdownResponse
	var body any = map[string]any{}
	if params != nil {
		body = params
	}
	if err := s.client.doRequestWhole(ctx, "POST", "domain-breakdown", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
