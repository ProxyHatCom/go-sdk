package proxyhat

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// These tests decode response bodies shaped exactly like the live API (numbers
// and booleans where the server sends numbers and booleans). A type mismatch
// here is a decode error for every real user.

func fixtureClient(t *testing.T, body string) *Client {
	t.Helper()
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	})
	return c
}

func TestFixtureRegularPlansFractionalGB(t *testing.T) {
	c := fixtureClient(t, `[{"id":"a","name":"0.5GB","gb":0.5,"price_per_gb":5.98,"price_total":2.99,"currency":"USD"}]`)
	plans, err := c.Plans.ListRegular(context.Background())
	if err != nil || len(plans) != 1 || plans[0].GB != 0.5 {
		t.Fatalf("%v %v", plans, err)
	}
}

func TestFixturePaymentsListNumericTraffic(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"data":[{"uuid":"x","id":"x","amount_traffic":5,"total_price":"$3.00","status":"completed"},{"id":"y","amount_traffic":0.5},{"id":"z","amount_traffic":null}]}`)
	ps, err := c.Payments.List(context.Background())
	if err != nil || len(ps) != 3 {
		t.Fatalf("%v %v", ps, err)
	}
	if ps[0].AmountTraffic == nil || *ps[0].AmountTraffic != 5 || *ps[1].AmountTraffic != 0.5 || ps[2].AmountTraffic != nil {
		t.Fatalf("%+v", ps)
	}
}

func TestFixturePaymentHostedCheckoutBool(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"data":{"uuid":"abc","hosted_checkout":true}}`)
	d, err := c.Payments.Get(context.Background(), "abc")
	if err != nil || d.HostedCheckout == nil || !*d.HostedCheckout {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestFixturePaymentCheckTrafficIsBalance(t *testing.T) {
	c := fixtureClient(t, `{"gate":"x","product_type":"Residential","status":"completed","tx_hash":null,"traffic":{"regular_bytes":1073741824,"regular_human":"1 GB","subscription_bytes":0,"subscription_human":"0 B","total_bytes":1073741824,"total_human":"1 GB","peak_bytes":1073741824,"percent_remaining":100,"subscription_starts_at":null,"subscription_expires_at":null}}`)
	st, err := c.Payments.Check(context.Background(), "abc")
	if err != nil || st.Traffic == nil || st.Traffic.TotalBytes != 1073741824 {
		t.Fatalf("%+v %v", st, err)
	}
}

func TestFixtureResellerAccount(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"payload":{"id":"r","name":"n","status":"active","api_enabled":true,"balance_usd":12.5,"discount_pct":10,"low_balance_threshold_usd":0,"webhook_url":null,"webhook_configured":false},"meta":{"max_buy_qty":1,"rate_limit_per_minute":120}}`)
	a, meta, err := c.Reseller.Account(context.Background())
	if err != nil || a.BalanceUSD != 12.5 || a.DiscountPct != 10 || meta == nil || meta.MaxBuyQty != 1 {
		t.Fatalf("%+v %+v %v", a, meta, err)
	}
}

func TestFixtureResellerLedger(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"payload":{"current_page":1,"data":[{"id":"e","type":"order","amount_usd":-3.5,"balance_after_usd":9,"reference":{"type":"order","id":"o"},"memo":null,"created_at":"2026-12-01T00:00:00.000000Z"}],"last_page":1,"per_page":50,"total":1},"meta":null,"errors":null}`)
	p, err := c.Reseller.Ledger(context.Background(), nil)
	if err != nil || len(p.Data) != 1 || p.Data[0].AmountUSD != -3.5 || p.Data[0].BalanceAfterUSD != 9 {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestFixtureResellerCatalog(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"payload":[{"id":"p","price":3.2,"compare_at":null,"traffic_limit":0},{"id":"q","price":3.2,"compare_at":4.5}],"meta":{"max_buy_qty":5,"balance_usd":12.5}}`)
	plans, meta, err := c.Reseller.Catalog.List(context.Background())
	if err != nil || len(plans) != 2 || plans[0].Price != 3.2 || plans[0].CompareAt != nil || *plans[1].CompareAt != 4.5 || meta.BalanceUSD != 12.5 {
		t.Fatalf("%+v %+v %v", plans, meta, err)
	}
}

func TestFixtureResellerOrderAndTopup(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"payload":{"id":"o","status":"pending","unit_price_usd":3.2,"total_usd":3.2,"balance_after_usd":9.3,"proxies":[]}}`)
	o, err := c.Reseller.Orders.Create(context.Background(), &CreateResellerOrderParams{PlanID: "p", Quantity: 1})
	if err != nil || o.UnitPriceUSD != 3.2 || o.TotalUSD != 3.2 || o.BalanceAfterUSD == nil || *o.BalanceAfterUSD != 9.3 {
		t.Fatalf("%+v %v", o, err)
	}
	c = fixtureClient(t, `{"success":true,"payload":{"id":"o","status":"pending","unit_price_usd":3.2,"total_usd":3.2,"balance_after_usd":null,"proxies":[]}}`)
	o, err = c.Reseller.Orders.Get(context.Background(), "o")
	if err != nil || o.BalanceAfterUSD != nil {
		t.Fatalf("%+v %v", o, err)
	}
	c = fixtureClient(t, `{"success":true,"payload":{"id":"t","amount_usd":100,"status":"created"}}`)
	tp, err := c.Reseller.Topups.Get(context.Background(), "t")
	if err != nil || tp.AmountUSD != 100 {
		t.Fatalf("%+v %v", tp, err)
	}
}

func TestFixtureTrafficSubscriptionObject(t *testing.T) {
	var ti TrafficInfo
	body := `{"subscription":{"id":"s","name":"Pro","gb":50},"subscription_starts_at":null,"subscription_expires_at":null,"regular_bytes":1,"total_bytes":1}`
	if err := json.Unmarshal([]byte(body), &ti); err != nil || !strings.Contains(string(ti.Subscription), "Pro") {
		t.Fatalf("%+v %v", ti, err)
	}
	if err := json.Unmarshal([]byte(`{"subscription":null}`), &ti); err != nil {
		t.Fatal(err)
	}
}

func TestFixtureCouponNumericID(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"coupon":{"id":42,"code":"X","type":"percent","discount":1.5,"final_amount":8.5}}`)
	r, err := c.Coupons.Validate(context.Background(), CouponParams{Code: "X"})
	if err != nil || r.Coupon == nil || r.Coupon.ID != 42 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestConnectionUsernameValidation(t *testing.T) {
	bad := []ConnectionOptions{
		{Username: "u", Country: "us-country-ru"},
		{Username: "u", Country: "us", Region: "a b"},
		{Username: "u", Country: "us", Region: "r", City: "x-y"},
		{Username: "u", Country: "us", ISP: "i-j"},
		{Username: "u", Session: SessionSticky, SessionID: "xyz"},
		{Username: "u", Session: SessionSticky, SessionID: "abc"},
	}
	for _, o := range bad {
		if u, err := ConnectionUsername(o); err == nil {
			t.Errorf("%+v accepted as %q", o, u)
		}
	}
	u, err := ConnectionUsername(ConnectionOptions{Username: "u", Country: "US", Session: SessionSticky, SessionID: "ABCDEF12"})
	if err != nil || u != "u-country-us-sid-abcdef12-ttl-30m" {
		t.Fatalf("%q %v", u, err)
	}
}

func TestDescriptorProtocolRequired(t *testing.T) {
	c := fixtureClient(t, `{}`)
	if _, err := c.ProxyDescriptors.Create(context.Background(), &CreateProxyDescriptorParams{SubUserUUID: "u"}); err == nil {
		t.Fatal("protocol must be required")
	}
}

func TestPathIDsAreEscaped(t *testing.T) {
	var raw string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw = r.URL.EscapedPath()
		w.Write([]byte(`{}`))
	})
	c.SubUsers.Get(context.Background(), "a/b?c")
	if raw != "/sub-users/a%2Fb%3Fc" {
		t.Fatalf("id not escaped: %s", raw)
	}
}

func TestRetryAfterCapped(t *testing.T) {
	if d := parseRetryAfter("86400"); d != 60*time.Second {
		t.Fatalf("%v", d)
	}
}

func TestNoRetryOn429WithTOTP(t *testing.T) {
	calls := 0
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(429)
		w.Write([]byte(`{"message":"slow down"}`))
	})
	c.sleep = func(context.Context, time.Duration) error { return nil }
	c.SubUsers.Delete(context.Background(), "u", String("123456"))
	if calls != 1 {
		t.Fatalf("TOTP request replayed: %d calls", calls)
	}
}

func TestIdempotencyKeyWrittenBack(t *testing.T) {
	c := fixtureClient(t, `{"success":true,"payload":{"id":"o"}}`)
	p := &CreateResellerOrderParams{PlanID: "p", Quantity: 1}
	c.Reseller.Orders.Create(context.Background(), p)
	if p.IdempotencyKey == "" {
		t.Fatal("generated key must be written back for safe retry")
	}
	rp := &RenewResellerProxyParams{}
	c.Reseller.Proxies.Renew(context.Background(), "x", rp)
	if rp.IdempotencyKey == "" {
		t.Fatal("renew key must be written back")
	}
}

func TestUpdateSubUserClearGroup(t *testing.T) {
	_, _, b, _ := capture(t, `{"success":true,"payload":{"uuid":"u"}}`, func(c *Client) {
		c.SubUsers.Update(context.Background(), "u", UpdateSubUserParams{ClearSubUserGroup: true})
	})
	if v, ok := b["sub_user_group_id"]; !ok || v != nil {
		t.Fatalf("%v", b)
	}
}

func TestCreateAPIKeyAbilities(t *testing.T) {
	_, _, b, _ := capture(t, `{"id":1,"name":"k"}`, func(c *Client) {
		c.Profile.CreateAPIKey(context.Background(), String("k"), "sub-users:read")
	})
	a, _ := b["abilities"].([]any)
	if len(a) != 1 || a[0] != "sub-users:read" {
		t.Fatalf("%v", b)
	}
}
