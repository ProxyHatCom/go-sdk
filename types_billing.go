package proxyhat

// Plan types

// RegularPlan is a one-off traffic plan. GB is a count of gigabytes.
type RegularPlan struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	GB         float64 `json:"gb"`
	PricePerGB float64 `json:"price_per_gb"`
	PriceTotal float64 `json:"price_total"`
	Currency   string  `json:"currency"`
}

// SubscriptionPlan is a recurring traffic plan.
type SubscriptionPlan struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	GB              float64 `json:"gb"`
	PricePerGB      float64 `json:"price_per_gb"`
	PriceTotal      float64 `json:"price_total"`
	Period          string  `json:"period"`
	RolloverEnabled bool    `json:"rollover_enabled"`
}

// ISPPlan is an ISP-proxy plan as returned by GET /plans/isp/{id}.
type ISPPlan = map[string]any

// Payment types

// PaymentCreateResponse is the flat response of POST /payments.
// For card and similar gates, send the customer to CheckoutURL.
type PaymentCreateResponse struct {
	Success             bool    `json:"success"`
	PaymentID           string  `json:"payment_id"`
	AmountUSD           float64 `json:"amount_usd"`
	CreditAppliedUSD    float64 `json:"credit_applied_usd"`
	CheckoutURL         *string `json:"checkout_url,omitempty"`
	PaddleTransactionID *string `json:"paddle_transaction_id,omitempty"`
}

type CryptoInfo struct {
	Code     string  `json:"code"`
	Currency string  `json:"currency"`
	Network  string  `json:"network"`
	Icon     *string `json:"icon"`
	Label    *string `json:"label"`
}

// PaymentDetails is GET /payments/{id}. Which fields are set depends on the
// gate: card/payhot set CheckoutURL, sbp adds AmountRUB, crypto sets PayAddress,
// CryptoAmount, HostedCheckout and Crypto.
type PaymentDetails struct {
	Gate             string      `json:"gate"`
	ProductType      string      `json:"product_type"`
	PlanName         *string     `json:"plan_name"`
	AmountUSD        float64     `json:"amount_usd"`
	AmountRUB        *float64    `json:"amount_rub,omitempty"`
	CreditAppliedUSD float64     `json:"credit_applied_usd"`
	Status           string      `json:"status"`
	CheckoutURL      *string     `json:"checkout_url,omitempty"`
	ExpiresAt        *string     `json:"expires_at"`
	CompletedAt      *string     `json:"completed_at"`
	IsFirstPaid      *bool       `json:"is_first_paid,omitempty"`
	PayAddress       *string     `json:"pay_address,omitempty"`
	CryptoAmount     any         `json:"crypto_amount,omitempty"`
	HostedCheckout   *bool       `json:"hosted_checkout,omitempty"`
	Crypto           *CryptoInfo `json:"crypto,omitempty"`
	TxHash           *string     `json:"tx_hash,omitempty"`
}

// PaymentTraffic is the WHOLE traffic balance of the account (regular,
// subscription and total, in bytes) read right after the payment completed.
// It is not the amount this payment credited; compare against an earlier
// balance snapshot if you need the delta.
type PaymentTraffic struct {
	RegularBytes          int64   `json:"regular_bytes"`
	RegularHuman          string  `json:"regular_human"`
	SubscriptionBytes     int64   `json:"subscription_bytes"`
	SubscriptionHuman     string  `json:"subscription_human"`
	TotalBytes            int64   `json:"total_bytes"`
	TotalHuman            string  `json:"total_human"`
	PeakBytes             int64   `json:"peak_bytes"`
	PercentRemaining      float64 `json:"percent_remaining"`
	SubscriptionStartsAt  *string `json:"subscription_starts_at"`
	SubscriptionExpiresAt *string `json:"subscription_expires_at"`
}

// PaymentStatus is GET /payments/{id}/check. Traffic (the account balance
// after completion, not the credited amount) is set once the payment is complete.
type PaymentStatus struct {
	Gate        string          `json:"gate"`
	ProductType string          `json:"product_type"`
	Status      string          `json:"status"`
	TxHash      *string         `json:"tx_hash"`
	IsFirstPaid *bool           `json:"is_first_paid,omitempty"`
	Traffic     *PaymentTraffic `json:"traffic,omitempty"`
}

// Payment is one row of GET /payments.
type Payment struct {
	ID               string   `json:"id"`
	InvoiceID        *string  `json:"invoice_id"`
	CreatedAt        *string  `json:"created_at"`
	ProductType      string   `json:"product_type"`
	PaymentType      *string  `json:"payment_type"`
	PurchaseCategory *string  `json:"purchase_category"`
	AmountTraffic    *float64 `json:"amount_traffic"`
	TotalPrice       string   `json:"total_price"`
	CreditApplied    any      `json:"credit_applied"`
	AmountCharged    any      `json:"amount_charged"`
	Status           string   `json:"status"`
	DownloadURL      *string  `json:"download_url"`
}

type Cryptocurrency struct {
	Code     string  `json:"code"`
	Currency string  `json:"currency"`
	Network  string  `json:"network"`
	Icon     *string `json:"icon"`
	Label    *string `json:"label"`
}

// PaymentGeo is GET /payments/geo: which payment methods are available for the
// caller's country, with discounts and caps.
type PaymentGeo struct {
	Success             bool           `json:"success"`
	CountryCode         string         `json:"country_code"`
	Methods             []string       `json:"methods"`
	MethodDiscounts     map[string]any `json:"method_discounts"`
	CryptoDiscountUntil *string        `json:"crypto_discount_until"`
	MethodMarkups       map[string]any `json:"method_markups"`
	PayhotFee           any            `json:"payhot_fee"`
	WaiverRequired      bool           `json:"waiver_required"`
	CardCap             any            `json:"card_cap"`
	TrancheDelivery     any            `json:"tranche_delivery"`
	CreditAvailable     any            `json:"credit_available"`
	MinGatewayChargeUSD any            `json:"min_gateway_charge_usd"`
	CreditHeld          map[string]any `json:"credit_held"`
}

// Subscription types

// SubscriptionCancelResult is the flat response of POST /subscription/cancel.
type SubscriptionCancelResult struct {
	Success          bool    `json:"success"`
	AccessUntil      *string `json:"access_until"`
	AlreadyCancelled bool    `json:"already_cancelled,omitempty"`
}

// BillingPortalResult is the flat response of POST /subscription/billing-portal.
type BillingPortalResult struct {
	Success   bool   `json:"success"`
	PortalURL string `json:"portal_url"`
}

// Proxy preset types

type ProxyPreset struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Data      map[string]any `json:"data"`
	CreatedAt *string        `json:"created_at"`
}
