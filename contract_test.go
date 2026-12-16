package proxyhat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

type routeSpec struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

func loadRoutes(t *testing.T) []routeSpec {
	t.Helper()
	raw, err := os.ReadFile("testdata/api-routes.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Routes []routeSpec `json:"routes"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Routes) < 90 {
		t.Fatalf("route list looks truncated: %d", len(f.Routes))
	}
	return f.Routes
}

var placeholder = regexp.MustCompile(`\{[^/}]+\}`)

func routeRegexp(path string) *regexp.Regexp {
	q := regexp.QuoteMeta(path)
	q = strings.ReplaceAll(q, `\{`, "{")
	q = strings.ReplaceAll(q, `\}`, "}")
	return regexp.MustCompile("^" + placeholder.ReplaceAllString(q, `[^/]+`) + "$")
}

type recorded struct{ method, path string }

// TestContractEverySDKCallMatchesARoute drives every SDK method against a
// recording server and asserts that each request is a real API route.
func TestContractEverySDKCallMatchesARoute(t *testing.T) {
	routes := loadRoutes(t)

	var mu sync.Mutex
	var calls []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, recorded{r.Method, strings.TrimPrefix(r.URL.Path, "/v1")})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"payload":{}}`))
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL+"/v1"), WithMaxRetries(0))
	ctx := context.Background()
	s := func(v string) *string { return &v }
	ids := []string{"u1"}

	// Errors are ignored: the mock body is generic, only the request matters.
	c.Auth.Register(ctx, RegisterParams{})
	c.Auth.Login(ctx, LoginParams{})
	c.Auth.User(ctx)
	c.Auth.Logout(ctx)

	c.SubUsers.List(ctx)
	c.SubUsers.Create(ctx, CreateSubUserParams{})
	c.SubUsers.Get(ctx, "u1")
	c.SubUsers.Update(ctx, "u1", UpdateSubUserParams{})
	c.SubUsers.Delete(ctx, "u1", nil)
	c.SubUsers.ResetUsage(ctx, ids)
	c.SubUsers.BulkDelete(ctx, ids, nil)
	c.SubUsers.BulkMoveToGroup(ctx, ids, s("g1"))

	c.SubUserGroups.List(ctx)
	c.SubUserGroups.Create(ctx, CreateSubUserGroupParams{})
	c.SubUserGroups.Get(ctx, "g1")
	c.SubUserGroups.Update(ctx, "g1", UpdateSubUserGroupParams{})
	c.SubUserGroups.Delete(ctx, "g1")

	c.Locations.Countries(ctx, nil)
	c.Locations.Regions(ctx, nil)
	c.Locations.Cities(ctx, nil)
	c.Locations.ISPs(ctx, nil)
	c.Locations.Zipcodes(ctx, nil)

	c.Analytics.Traffic(ctx, nil)
	c.Analytics.TrafficTotal(ctx, nil)
	c.Analytics.Requests(ctx, nil)
	c.Analytics.RequestsTotal(ctx, nil)
	c.Analytics.DomainBreakdown(ctx, nil)

	c.ProxyPresets.List(ctx)
	c.ProxyPresets.Create(ctx, CreateProxyPresetParams{})
	c.ProxyPresets.Get(ctx, "p1")
	c.ProxyPresets.Update(ctx, "p1", UpdateProxyPresetParams{})
	c.ProxyPresets.Delete(ctx, "p1")

	c.ProxyDescriptors.Create(ctx, &CreateProxyDescriptorParams{SubUserUUID: "u1", Protocol: ProtocolHTTP})

	c.Connections.List(ctx, nil)
	c.Connections.Get(ctx, "c1")
	c.Connections.Revoke(ctx, "c1")

	c.ProxyTests.Create(ctx, &CreateProxyTestParams{CreateProxyDescriptorParams: CreateProxyDescriptorParams{ConnectionID: "c1"}})
	c.ProxyTests.Get(ctx, "t1")

	c.Profile.GetPreferences(ctx)
	c.Profile.UpdatePreferences(ctx, map[string]any{})
	c.Profile.ListAPIKeys(ctx)
	c.Profile.CreateAPIKey(ctx, nil)
	c.Profile.DeleteAPIKey(ctx, "1")
	c.Profile.RegenerateAPIKey(ctx, "1")

	c.Coupons.Validate(ctx, CouponParams{})
	c.Coupons.Apply(ctx, CouponParams{})
	c.Coupons.Redeem(ctx, "X")

	c.Plans.ListRegular(ctx)
	c.Plans.ListSubscriptions(ctx)
	c.Plans.GetRegular(ctx, "n")
	c.Plans.GetSubscription(ctx, "n")
	c.Plans.GetISP(ctx, "i1")
	c.Plans.PricingRegular(ctx)
	c.Plans.PricingSubscriptions(ctx)

	c.Payments.List(ctx)
	c.Payments.Create(ctx, CreatePaymentParams{Gate: GateCard})
	c.Payments.Get(ctx, "pay1")
	c.Payments.Check(ctx, "pay1")
	if resp, err := c.Payments.Invoice(ctx, "pay1", "pdf"); err == nil {
		resp.Body.Close()
	}
	c.Payments.Cryptocurrencies(ctx)
	c.Payments.Geo(ctx)

	c.Subscription.Cancel(ctx)
	c.Subscription.BillingPortal(ctx)

	c.ISPProxies.List(ctx)
	c.ISPProxies.History(ctx)
	c.ISPProxies.Get(ctx, "i1")
	c.ISPProxies.UpdateNotes(ctx, "i1", "n")
	c.ISPProxies.Test(ctx, "i1")
	c.ISPStore.Catalog(ctx)
	c.ISPStore.TariffRequest(ctx, "plan")
	c.ISPSubscriptions.Cancel(ctx, "s1")

	c.Tools.IPInfo(ctx, "1.1.1.1")
	c.Tools.ProxyCheck(ctx, "h:1:u:p", nil)

	r := c.Reseller
	r.Apply(ctx, &ResellerApplyParams{Name: "x"})
	r.Account(ctx)
	r.Ledger(ctx, nil)
	r.Catalog.List(ctx)
	r.Catalog.Get(ctx, "pl")
	r.Topups.Create(ctx, &CreateResellerTopupParams{AmountUSD: 5})
	r.Topups.List(ctx, nil, nil)
	r.Topups.Get(ctx, "t1")
	r.Orders.Quote(ctx, &ResellerQuoteParams{})
	r.Orders.Create(ctx, &CreateResellerOrderParams{})
	r.Orders.List(ctx, nil)
	r.Orders.Get(ctx, "o1")
	r.Proxies.List(ctx, nil)
	r.Proxies.Get(ctx, "x1")
	r.Proxies.Update(ctx, "x1", &UpdateResellerProxyParams{})
	r.Proxies.Renew(ctx, "x1", nil)
	r.Proxies.Test(ctx, "x1")
	r.Webhook.Get(ctx)
	r.Webhook.Update(ctx, "https://example.com/h")
	r.Webhook.Deliveries(ctx, nil)
	r.Webhook.RotateSecret(ctx)

	if !slices.Contains(calls, recorded{http.MethodPost, "/proxy-descriptors"}) {
		t.Error("missing POST /proxy-descriptors")
	}
	if len(calls) < 85 {
		t.Fatalf("expected at least 85 recorded calls, got %d", len(calls))
	}
	for _, call := range calls {
		ok := false
		for _, rt := range routes {
			if rt.Method == call.method && routeRegexp(rt.Path).MatchString(call.path) {
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("SDK call %s %s matches no route in api-routes.json", call.method, call.path)
		}
	}
	t.Logf("%d SDK calls matched real routes", len(calls))
}
