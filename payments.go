package proxyhat

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// PaymentsService handles payment endpoints.
type PaymentsService struct {
	client *Client
}

// Payment gates accepted by POST /payments.
const (
	GateCard         = "card"
	GatePayhot       = "payhot"
	GateCrypto       = "crypto"
	GateCryptoSetype = "crypto_setype"
	GateSBP          = "sbp"
)

// Payment product types.
const (
	PaymentTypeRegular      = "regular"
	PaymentTypeSubscription = "subscription"
	PaymentTypeISP          = "isp"
)

// CreatePaymentParams are the fields of POST /payments.
type CreatePaymentParams struct {
	// Type is "regular", "subscription" or "isp".
	Type string `json:"type"`
	// PlanID is the plan id (see Plans.ListRegular / ListSubscriptions).
	PlanID string `json:"plan_id"`
	// Gate is one of the Gate* constants. There is no default: pick one
	// (see Payments.Geo for the methods open to the caller).
	Gate string `json:"gate"`
	// CryptocurrencyCode is required only for Gate == GateCrypto
	// (a code from Payments.Cryptocurrencies).
	CryptocurrencyCode string  `json:"cryptocurrency_code,omitempty"`
	CouponCode         *string `json:"coupon_code,omitempty"`
	Quantity           *int    `json:"quantity,omitempty"`
	AutoRenew          *bool   `json:"auto_renew,omitempty"`
	UseCredit          *bool   `json:"use_credit,omitempty"`
	RenewProxyID       *string `json:"renew_proxy_id,omitempty"`
}

// List returns all payments.
func (s *PaymentsService) List(ctx context.Context) ([]Payment, error) {
	var result []Payment
	err := s.client.doRequest(ctx, "GET", "payments", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Create creates a new payment. POST is never retried on a server error, so
// a failed call can be repeated by you only after checking Payments.List.
//
// Business refusals come back as *Error with Code set (for example
// ISP_DISCONTINUED, SBP_REGION_BLOCKED); use ErrorCode(err).
func (s *PaymentsService) Create(ctx context.Context, params CreatePaymentParams) (*PaymentCreateResponse, error) {
	if params.Gate == GateCrypto && params.CryptocurrencyCode == "" {
		return nil, errors.New("proxyhat: CryptocurrencyCode is required when Gate is \"crypto\"")
	}
	var result PaymentCreateResponse
	err := s.client.doRequestWhole(ctx, "POST", "payments", params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get returns a payment by ID.
func (s *PaymentsService) Get(ctx context.Context, id string) (*PaymentDetails, error) {
	var result PaymentDetails
	err := s.client.doRequest(ctx, "GET", "payments/"+url.PathEscape(id), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Check returns the status of a payment and, once paid, the current account
// traffic balance (not the amount this payment credited).
func (s *PaymentsService) Check(ctx context.Context, id string) (*PaymentStatus, error) {
	var result PaymentStatus
	err := s.client.doRequest(ctx, "GET", "payments/"+url.PathEscape(id)+"/check", nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Invoice downloads a payment invoice. The caller must close the response body.
func (s *PaymentsService) Invoice(ctx context.Context, id string, format string) (*http.Response, error) {
	if format == "" {
		format = "pdf"
	}
	params := url.Values{}
	params.Set("format", format)
	return s.client.doRequestRaw(ctx, "GET", "payments/"+url.PathEscape(id)+"/invoice", params)
}

// Cryptocurrencies returns the list of supported cryptocurrencies.
func (s *PaymentsService) Cryptocurrencies(ctx context.Context) ([]Cryptocurrency, error) {
	var result []Cryptocurrency
	err := s.client.doRequest(ctx, "GET", "payments/cryptocurrencies", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Geo returns the payment methods, discounts and caps for the caller's country.
func (s *PaymentsService) Geo(ctx context.Context) (*PaymentGeo, error) {
	var result PaymentGeo
	err := s.client.doRequestWhole(ctx, "GET", "payments/geo", nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
