package proxyhat

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// ResellerService is the reseller (wholesale ISP proxy) API. It needs a
// reseller account (see Apply) with API access enabled.
type ResellerService struct {
	client *Client

	Catalog *ResellerCatalogService
	Topups  *ResellerTopupsService
	Orders  *ResellerOrdersService
	Proxies *ResellerProxiesService
	Webhook *ResellerWebhookService
}

func newResellerService(c *Client) *ResellerService {
	return &ResellerService{
		client:  c,
		Catalog: &ResellerCatalogService{client: c},
		Topups:  &ResellerTopupsService{client: c},
		Orders:  &ResellerOrdersService{client: c},
		Proxies: &ResellerProxiesService{client: c},
		Webhook: &ResellerWebhookService{client: c},
	}
}

// ResellerListParams are the common paging params of reseller lists.
type ResellerListParams struct {
	Page    *int
	PerPage *int
}

func setPagination(v url.Values, page, perPage *int) {
	if page != nil {
		v.Set("page", strconv.Itoa(*page))
	}
	if perPage != nil {
		v.Set("per_page", strconv.Itoa(*perPage))
	}
}

func setStr(v url.Values, k string, s *string) {
	if s != nil {
		v.Set(k, *s)
	}
}

// ResellerApplyParams are the parameters of Apply.
type ResellerApplyParams struct {
	Name           string  `json:"name"`
	Website        *string `json:"website,omitempty"`
	ExpectedVolume *string `json:"expected_volume,omitempty"`
}

// Apply submits a reseller application (idempotent per user).
func (s *ResellerService) Apply(ctx context.Context, p *ResellerApplyParams) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, "POST", "reseller/apply", p, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ResellerAccount is the reseller account snapshot.
type ResellerAccount struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	Status                 string  `json:"status"`
	APIEnabled             bool    `json:"api_enabled"`
	DiscountPct            float64 `json:"discount_pct"`
	BalanceUSD             float64 `json:"balance_usd"`
	LowBalanceThresholdUSD float64 `json:"low_balance_threshold_usd"`
	WebhookURL             *string `json:"webhook_url"`
	WebhookConfigured      bool    `json:"webhook_configured"`
}

// ResellerAccountMeta is the meta block of Account.
type ResellerAccountMeta struct {
	MaxBuyQty          int `json:"max_buy_qty"`
	RateLimitPerMinute int `json:"rate_limit_per_minute"`
}

// Account returns the reseller account and its limits.
func (s *ResellerService) Account(ctx context.Context) (*ResellerAccount, *ResellerAccountMeta, error) {
	var env struct {
		Payload ResellerAccount     `json:"payload"`
		Meta    ResellerAccountMeta `json:"meta"`
	}
	if err := s.client.doEnvelope(ctx, request{method: "GET", path: "reseller/account"}, &env); err != nil {
		return nil, nil, err
	}
	return &env.Payload, &env.Meta, nil
}

// ResellerLedgerParams filter the ledger. Type is deposit, purchase,
// renewal, refund or adjustment. From/To are dates. PerPage is at most 200.
type ResellerLedgerParams struct {
	Type    *string
	From    *string
	To      *string
	Page    *int
	PerPage *int
}

// ResellerLedgerEntry is one balance movement.
type ResellerLedgerEntry struct {
	ID              string  `json:"id"`
	Type            string  `json:"type"`
	AmountUSD       float64 `json:"amount_usd"`
	BalanceAfterUSD float64 `json:"balance_after_usd"`
	Reference       *struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	} `json:"reference"`
	Memo      *string `json:"memo"`
	CreatedAt string  `json:"created_at"`
}

// Ledger lists balance movements.
func (s *ResellerService) Ledger(ctx context.Context, p *ResellerLedgerParams) (*Page[ResellerLedgerEntry], error) {
	v := url.Values{}
	if p != nil {
		setStr(v, "type", p.Type)
		setStr(v, "from", p.From)
		setStr(v, "to", p.To)
		setPagination(v, p.Page, p.PerPage)
	}
	var out Page[ResellerLedgerEntry]
	if err := s.client.doRequestWithParams(ctx, "GET", "reseller/ledger", v, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Catalog ----

// ResellerCatalogService lists purchasable ISP plans.
type ResellerCatalogService struct{ client *Client }

// ResellerPlan is a catalog plan.
type ResellerPlan struct {
	ID           string   `json:"id"`
	CountryCode  string   `json:"country_code"`
	ISPName      string   `json:"isp_name"`
	Category     string   `json:"category"`
	Days         int      `json:"days"`
	TrafficLimit *int64   `json:"traffic_limit"`
	Protocols    []string `json:"protocols"`
	Price        float64  `json:"price"`
	CompareAt    *float64 `json:"compare_at"`
	Currency     string   `json:"currency"`
	Available    bool     `json:"available"`
}

// ResellerCatalogMeta is the meta of catalog responses.
type ResellerCatalogMeta struct {
	MaxBuyQty  int     `json:"max_buy_qty"`
	BalanceUSD float64 `json:"balance_usd"`
}

// List returns all plans visible to the reseller.
func (s *ResellerCatalogService) List(ctx context.Context) ([]ResellerPlan, *ResellerCatalogMeta, error) {
	var env struct {
		Payload []ResellerPlan      `json:"payload"`
		Meta    ResellerCatalogMeta `json:"meta"`
	}
	if err := s.client.doEnvelope(ctx, request{method: "GET", path: "reseller/catalog"}, &env); err != nil {
		return nil, nil, err
	}
	return env.Payload, &env.Meta, nil
}

// Get returns one plan.
func (s *ResellerCatalogService) Get(ctx context.Context, planID string) (*ResellerPlan, error) {
	var out ResellerPlan
	if err := s.client.doRequest(ctx, "GET", "reseller/catalog/"+url.PathEscape(planID), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Topups ----

// ResellerTopupsService manages balance top-ups.
type ResellerTopupsService struct{ client *Client }

// ResellerTopup is a balance top-up invoice.
type ResellerTopup struct {
	ID              string  `json:"id"`
	Status          string  `json:"status"`
	AmountUSD       float64 `json:"amount_usd"`
	Gateway         *string `json:"gateway"`
	InvoiceID       *string `json:"invoice_id"`
	PayAddress      *string `json:"pay_address"`
	PayAmountCrypto *string `json:"pay_amount_crypto"`
	Chain           *string `json:"chain"`
	Ticker          *string `json:"ticker"`
	PaymentURL      *string `json:"payment_url"`
	ExpiresAt       *string `json:"expires_at"`
	CompletedAt     *string `json:"completed_at"`
	CreatedAt       string  `json:"created_at"`
}

// CreateResellerTopupParams: AmountUSD is at least 0.01.
type CreateResellerTopupParams struct {
	AmountUSD          float64 `json:"amount_usd"`
	CryptocurrencyCode *string `json:"cryptocurrency_code,omitempty"`
}

// Create opens a top-up invoice. A below-minimum amount fails with Code
// "below_minimum".
func (s *ResellerTopupsService) Create(ctx context.Context, p *CreateResellerTopupParams) (*ResellerTopup, error) {
	var out ResellerTopup
	if err := s.client.doRequest(ctx, "POST", "reseller/topups", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List lists top-ups. Status is created, pending, completed, expired or failed.
func (s *ResellerTopupsService) List(ctx context.Context, status *string, p *ResellerListParams) (*Page[ResellerTopup], error) {
	v := url.Values{}
	setStr(v, "status", status)
	if p != nil {
		setPagination(v, p.Page, p.PerPage)
	}
	var out Page[ResellerTopup]
	if err := s.client.doRequestWithParams(ctx, "GET", "reseller/topups", v, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one top-up.
func (s *ResellerTopupsService) Get(ctx context.Context, id string) (*ResellerTopup, error) {
	var out ResellerTopup
	if err := s.client.doRequest(ctx, "GET", "reseller/topups/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Orders ----

// ResellerOrdersService buys ISP proxies.
type ResellerOrdersService struct{ client *Client }

// ResellerProxy is a proxy owned by the reseller.
type ResellerProxy struct {
	ID          string   `json:"id"`
	IP          string   `json:"ip"`
	Port        int      `json:"port"`
	Login       string   `json:"login"`
	Password    string   `json:"password"`
	HTTPURL     string   `json:"http_url"`
	Socks5URL   string   `json:"socks5_url"`
	CountryCode string   `json:"country_code"`
	ISPName     string   `json:"isp_name"`
	Category    string   `json:"category"`
	Protocols   []string `json:"protocols"`
	ExpiresAt   *string  `json:"expires_at"`
	AutoRenew   bool     `json:"auto_renew"`
	Status      string   `json:"status"`
	RenewalMode *string  `json:"renewal_mode"`
	ExternalRef *string  `json:"external_ref"`
	Notes       *string  `json:"notes"`
	OrderID     *string  `json:"order_id"`
}

// ResellerOrder is an order. Proxies is filled once fulfilled.
type ResellerOrder struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Status is pending, provisioning, fulfilled, failed or refunded.
	Status string `json:"status"`
	Plan   struct {
		ID          string `json:"id"`
		CountryCode string `json:"country_code"`
		ISPName     string `json:"isp_name"`
		Days        int    `json:"days"`
	} `json:"plan"`
	Quantity        int             `json:"quantity"`
	UnitPriceUSD    float64         `json:"unit_price_usd"`
	TotalUSD        float64         `json:"total_usd"`
	ExternalRef     *string         `json:"external_ref"`
	BalanceAfterUSD *float64        `json:"balance_after_usd"`
	ETAHours        *int            `json:"eta_hours"`
	Error           *string         `json:"error"`
	Proxies         []ResellerProxy `json:"proxies"`
	CreatedAt       string          `json:"created_at"`
	QueuedAt        *string         `json:"queued_at"`
	FulfilledAt     *string         `json:"fulfilled_at"`
	RefundedAt      *string         `json:"refunded_at"`
	// Replayed reports whether Create or Renew returned the original order for a repeated key.
	Replayed bool `json:"-"`
}

// ResellerQuoteParams are the parameters of Orders.Quote.
type ResellerQuoteParams struct {
	PlanID   string `json:"plan_id"`
	Quantity int    `json:"quantity,omitempty"`
}

// Quote prices an order without buying.
func (s *ResellerOrdersService) Quote(ctx context.Context, p *ResellerQuoteParams) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, "POST", "reseller/orders/quote", p, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateResellerOrderParams are the parameters of Orders.Create.
// Use a new params struct (or clear IdempotencyKey) for each new purchase;
// the SDK writes the generated key back so a retry of the same call is safe.
type CreateResellerOrderParams struct {
	PlanID         string  `json:"plan_id"`
	Quantity       int     `json:"quantity,omitempty"`
	ExternalRef    *string `json:"external_ref,omitempty"`
	AutoRenew      *bool   `json:"auto_renew,omitempty"`
	IdempotencyKey string  `json:"-"`
}

// Create buys proxies. The SDK never retries this POST on 5xx. A generated
// IdempotencyKey is written back into p, so after a network error call Create
// again with the same p: the server then returns the original order instead of
// buying twice. Errors carry Code
// insufficient_balance, out_of_stock, isp_discontinued,
// ISP_PURCHASE_BLOCKED or idempotency_conflict.
func (s *ResellerOrdersService) Create(ctx context.Context, p *CreateResellerOrderParams) (*ResellerOrder, error) {
	if p == nil {
		p = &CreateResellerOrderParams{}
	}
	if p.IdempotencyKey == "" {
		p.IdempotencyKey = randomSessionID() + randomSessionID()
	}
	return s.client.doResellerOrder(ctx, request{
		method: "POST", path: "reseller/orders", body: p,
		headers: map[string]string{"Idempotency-Key": p.IdempotencyKey},
	})
}

func (c *Client) doResellerOrder(ctx context.Context, r request) (*ResellerOrder, error) {
	var env Envelope[ResellerOrder]
	if err := c.doEnvelope(ctx, r, &env); err != nil {
		return nil, err
	}
	env.Payload.Replayed = strings.HasSuffix(strings.ToLower(env.Description), "(replayed)")
	return &env.Payload, nil
}

// ResellerOrdersParams filter Orders.List.
type ResellerOrdersParams struct {
	Status      *string
	ExternalRef *string
	From        *string
	To          *string
	Page        *int
	PerPage     *int
}

// List lists orders.
func (s *ResellerOrdersService) List(ctx context.Context, p *ResellerOrdersParams) (*Page[ResellerOrder], error) {
	v := url.Values{}
	if p != nil {
		setStr(v, "status", p.Status)
		setStr(v, "external_ref", p.ExternalRef)
		setStr(v, "from", p.From)
		setStr(v, "to", p.To)
		setPagination(v, p.Page, p.PerPage)
	}
	var out Page[ResellerOrder]
	if err := s.client.doRequestWithParams(ctx, "GET", "reseller/orders", v, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one order.
func (s *ResellerOrdersService) Get(ctx context.Context, id string) (*ResellerOrder, error) {
	var out ResellerOrder
	if err := s.client.doRequest(ctx, "GET", "reseller/orders/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Proxies ----

// ResellerProxiesService manages purchased proxies.
type ResellerProxiesService struct{ client *Client }

// ResellerProxiesParams filter Proxies.List. Country is a 2-letter code,
// Status is active or expired, ExpiringWithinDays is 1..365.
type ResellerProxiesParams struct {
	ExternalRef        *string
	Country            *string
	Status             *string
	ExpiringWithinDays *int
	Page               *int
	PerPage            *int
}

// List lists proxies.
func (s *ResellerProxiesService) List(ctx context.Context, p *ResellerProxiesParams) (*Page[ResellerProxy], error) {
	v := url.Values{}
	if p != nil {
		setStr(v, "external_ref", p.ExternalRef)
		setStr(v, "country", p.Country)
		setStr(v, "status", p.Status)
		if p.ExpiringWithinDays != nil {
			v.Set("expiring_within_days", strconv.Itoa(*p.ExpiringWithinDays))
		}
		setPagination(v, p.Page, p.PerPage)
	}
	var out Page[ResellerProxy]
	if err := s.client.doRequestWithParams(ctx, "GET", "reseller/proxies", v, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one proxy.
func (s *ResellerProxiesService) Get(ctx context.Context, id string) (*ResellerProxy, error) {
	var out ResellerProxy
	if err := s.client.doRequest(ctx, "GET", "reseller/proxies/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateResellerProxyParams: Notes up to 2000 chars, ExternalRef up to 191.
type UpdateResellerProxyParams struct {
	Notes       *string `json:"notes,omitempty"`
	ExternalRef *string `json:"external_ref,omitempty"`
	AutoRenew   *bool   `json:"auto_renew,omitempty"`
}

// Update changes notes, external reference or auto-renew (PATCH).
func (s *ResellerProxiesService) Update(ctx context.Context, id string, p *UpdateResellerProxyParams) (*ResellerProxy, error) {
	var out ResellerProxy
	if err := s.client.doRequest(ctx, "PATCH", "reseller/proxies/"+url.PathEscape(id), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RenewResellerProxyParams are the parameters of Proxies.Renew.
// Use a new params struct (or clear IdempotencyKey) for each new purchase;
// the SDK writes the generated key back so a retry of the same call is safe.
type RenewResellerProxyParams struct {
	IdempotencyKey string
}

// Renew renews a proxy and returns the renewal order. p may be nil, but then
// the generated key is lost and a retry after a network error is not safe.
func (s *ResellerProxiesService) Renew(ctx context.Context, id string, p *RenewResellerProxyParams) (*ResellerOrder, error) {
	if p == nil {
		p = &RenewResellerProxyParams{}
	}
	if p.IdempotencyKey == "" {
		p.IdempotencyKey = randomSessionID() + randomSessionID()
	}
	return s.client.doResellerOrder(ctx, request{
		method: "POST", path: "reseller/proxies/" + url.PathEscape(id) + "/renew",
		headers: map[string]string{"Idempotency-Key": p.IdempotencyKey},
	})
}

// Test checks the proxy; an expired one fails with Code proxy_expired.
func (s *ResellerProxiesService) Test(ctx context.Context, id string) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, "POST", "reseller/proxies/"+url.PathEscape(id)+"/test", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ---- Webhook ----

// ResellerWebhookService manages the order-event webhook.
type ResellerWebhookService struct{ client *Client }

// ResellerWebhook is the webhook configuration.
type ResellerWebhook struct {
	URL        *string  `json:"url"`
	Configured bool     `json:"configured"`
	Events     []string `json:"events"`
}

// Get returns the webhook configuration.
func (s *ResellerWebhookService) Get(ctx context.Context) (*ResellerWebhook, error) {
	var out ResellerWebhook
	if err := s.client.doRequest(ctx, "GET", "reseller/webhook", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update sets the webhook URL (https only, up to 500 chars).
func (s *ResellerWebhookService) Update(ctx context.Context, webhookURL string) (*ResellerWebhook, error) {
	var out ResellerWebhook
	if err := s.client.doRequest(ctx, "PUT", "reseller/webhook", map[string]any{"url": webhookURL}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResellerWebhookDelivery is one delivery attempt record.
type ResellerWebhookDelivery struct {
	ID             string  `json:"id"`
	Event          string  `json:"event"`
	Status         string  `json:"status"`
	Attempts       int     `json:"attempts"`
	ResponseStatus *int    `json:"response_status"`
	NextAttemptAt  *string `json:"next_attempt_at"`
	DeliveredAt    *string `json:"delivered_at"`
	CreatedAt      string  `json:"created_at"`
}

// Deliveries lists webhook deliveries.
func (s *ResellerWebhookService) Deliveries(ctx context.Context, p *ResellerListParams) (*Page[ResellerWebhookDelivery], error) {
	v := url.Values{}
	if p != nil {
		setPagination(v, p.Page, p.PerPage)
	}
	var out Page[ResellerWebhookDelivery]
	if err := s.client.doRequestWithParams(ctx, "GET", "reseller/webhook/deliveries", v, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResellerWebhookSecret is returned once by RotateSecret.
type ResellerWebhookSecret struct {
	Secret     string `json:"secret"`
	Configured bool   `json:"configured"`
}

// RotateSecret issues a new signing secret. Store it: it is shown once.
func (s *ResellerWebhookService) RotateSecret(ctx context.Context) (*ResellerWebhookSecret, error) {
	var out ResellerWebhookSecret
	if err := s.client.doRequest(ctx, "POST", "reseller/webhook/rotate-secret", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
