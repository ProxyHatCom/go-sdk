package proxyhat

import "context"

// SubscriptionService manages the recurring (Creem) subscription.
type SubscriptionService struct {
	client *Client
}

// Cancel cancels the active subscription. Access stays until AccessUntil.
// Errors carry Code NO_ACTIVE_SUBSCRIPTION or CANCEL_FAILED.
func (s *SubscriptionService) Cancel(ctx context.Context) (*SubscriptionCancelResult, error) {
	var result SubscriptionCancelResult
	if err := s.client.doRequestWhole(ctx, "POST", "subscription/cancel", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// BillingPortal returns a link to the customer billing portal.
// Errors carry Code NO_BILLING_PORTAL or PORTAL_CREATION_FAILED.
func (s *SubscriptionService) BillingPortal(ctx context.Context) (*BillingPortalResult, error) {
	var result BillingPortalResult
	if err := s.client.doRequestWhole(ctx, "POST", "subscription/billing-portal", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
