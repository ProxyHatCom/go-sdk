package proxyhat

import (
	"context"
	"net/url"
)

// PlansService handles plan endpoints.
type PlansService struct {
	client *Client
}

// ListRegular returns all regular (one-time) plans.
func (s *PlansService) ListRegular(ctx context.Context) ([]RegularPlan, error) {
	var result []RegularPlan
	err := s.client.doRequest(ctx, "GET", "regular-options", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListSubscriptions returns all subscription plans.
func (s *PlansService) ListSubscriptions(ctx context.Context) ([]SubscriptionPlan, error) {
	var result []SubscriptionPlan
	err := s.client.doRequest(ctx, "GET", "subscription-plans", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetRegular returns a regular plan by name.
func (s *PlansService) GetRegular(ctx context.Context, name string) (*RegularPlan, error) {
	var result RegularPlan
	err := s.client.doRequest(ctx, "GET", "plans/regular/"+url.PathEscape(name), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSubscription returns a subscription plan by name.
func (s *PlansService) GetSubscription(ctx context.Context, name string) (*SubscriptionPlan, error) {
	var result SubscriptionPlan
	err := s.client.doRequest(ctx, "GET", "plans/subscription/"+url.PathEscape(name), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetISP returns an ISP plan by id. ISP sales are discontinued: the API
// answers 403/404/discontinued errors for most accounts.
func (s *PlansService) GetISP(ctx context.Context, id string) (ISPPlan, error) {
	var result ISPPlan
	err := s.client.doRequestWhole(ctx, "GET", "plans/isp/"+url.PathEscape(id), nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PricingRegular returns regular plan pricing.
func (s *PlansService) PricingRegular(ctx context.Context) ([]any, error) {
	var result []any
	err := s.client.doRequest(ctx, "GET", "pricing/regular", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PricingSubscriptions returns subscription plan pricing.
func (s *PlansService) PricingSubscriptions(ctx context.Context) ([]any, error) {
	var result []any
	err := s.client.doRequest(ctx, "GET", "pricing/subscriptions", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
