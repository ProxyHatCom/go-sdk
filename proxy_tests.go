package proxyhat

import (
	"context"
	"errors"
	"net/url"
)

// ProxyTestsService tests residential and mobile proxies through the gateway.
type ProxyTestsService struct {
	client *Client
}

// CreateProxyTestParams are the parameters of ProxyTests.Create. Supply a
// saved ConnectionID or the same target fields as ProxyDescriptors.Create.
type CreateProxyTestParams struct {
	CreateProxyDescriptorParams
	// Mode is "full" (default) or "summary" to allow a cached success.
	Mode           string           `json:"mode,omitempty"`
	IdempotencyKey string           `json:"idempotency_key,omitempty"`
	Budget         *ProxyTestBudget `json:"budget,omitempty"`
}

// ProxyTestBudget limits attempts (1..3) and estimated payload (2048..65536 bytes).
type ProxyTestBudget struct {
	MaxAttempts     int   `json:"max_attempts,omitempty"`
	MaxPayloadBytes int64 `json:"max_payload_bytes,omitempty"`
}

// ProxyTestOperation is a running, succeeded or failed proxy test.
type ProxyTestOperation struct {
	OperationID  string             `json:"operation_id"`
	Type         string             `json:"type"`
	Status       string             `json:"status"`
	ConnectionID *string            `json:"connection_id"`
	CreatedAt    *string            `json:"created_at"`
	Target       *ProxyTestTarget   `json:"target"`
	Observed     *ProxyTestObserved `json:"observed"`
	Session      *ProxyTestSession  `json:"session"`
	Timing       *ProxyTestTiming   `json:"timing"`
	Usage        *ProxyTestUsage    `json:"usage"`
	Error        *ProxyTestError    `json:"error"`
	Cached       bool               `json:"cached"`
	AgeSeconds   *int               `json:"age_seconds"`
	Replayed     bool               `json:"replayed"`
}

// ProxyTestTarget describes the gateway and requested exit.
type ProxyTestTarget struct {
	Protocol       string             `json:"protocol"`
	Host           string             `json:"host"`
	Port           int                `json:"port"`
	SubUserUUID    string             `json:"sub_user_uuid"`
	Location       DescriptorLocation `json:"location"`
	ConnectionType string             `json:"connection_type"`
	Filter         string             `json:"filter"`
}

// ProxyTestObserved describes the exit seen by the checker.
type ProxyTestObserved struct {
	IP           string  `json:"ip"`
	Family       string  `json:"family"`
	Country      *string `json:"country"`
	CountryName  *string `json:"country_name"`
	City         *string `json:"city"`
	GeoSource    string  `json:"geo_source"`
	CountryMatch string  `json:"country_match"`
	FamilyMatch  string  `json:"family_match"`
}

// ProxyTestSession describes the effective rotation settings.
type ProxyTestSession struct {
	Mode                string  `json:"mode"`
	ID                  *string `json:"id"`
	TTLEffectiveSeconds *int    `json:"ttl_effective_seconds"`
}

// ProxyTestTiming records the attempts and latency.
type ProxyTestTiming struct {
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	LatencyMS  *int   `json:"latency_ms"`
	Attempts   int    `json:"attempts"`
}

// ProxyTestUsage estimates traffic. The gateway counts exact bytes separately.
type ProxyTestUsage struct {
	MaxPayloadBytes  int64  `json:"max_payload_bytes"`
	EstimatedBytes   int64  `json:"estimated_bytes"`
	BillableBytes    *int64 `json:"billable_bytes"`
	AccountingStatus string `json:"accounting_status"`
	Note             string `json:"note"`
}

// ProxyTestError describes a failed probe.
type ProxyTestError struct {
	Code       string  `json:"code"`
	Message    string  `json:"message"`
	Detail     *string `json:"detail"`
	HTTPStatus *int    `json:"http_status"`
}

// Create tests a proxy using the sub-user's traffic. A failed probe returns
// an operation with Status "failed" and a populated Error.
func (s *ProxyTestsService) Create(ctx context.Context, params *CreateProxyTestParams) (*ProxyTestOperation, error) {
	if params == nil {
		return nil, errors.New("proxyhat: proxy test parameters are required")
	}
	if err := params.CreateProxyDescriptorParams.validate(); err != nil {
		return nil, err
	}
	var out ProxyTestOperation
	if err := s.client.doRequest(ctx, "POST", "proxy-tests", params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a proxy test by operation ID. Tests are kept for 90 days.
func (s *ProxyTestsService) Get(ctx context.Context, id string) (*ProxyTestOperation, error) {
	var out ProxyTestOperation
	if err := s.client.doRequest(ctx, "GET", "proxy-tests/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
