package proxyhat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

func asError(err error, target **Error) bool { return errors.As(err, target) }

// capture runs fn against a server that records method, path and JSON body.
func capture(t *testing.T, reply string, fn func(c *Client)) (method, path string, body map[string]any, query string) {
	t.Helper()
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path, query = r.Method, r.URL.Path, r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			json.Unmarshal(b, &body)
		}
		w.Write([]byte(reply))
	})
	fn(c)
	return
}

func TestSubUserUpdateSendsUUIDInPathAndBody(t *testing.T) {
	m, p, b, _ := capture(t, `{"success":true,"payload":{"uuid":"u1","traffic_limit":0}}`, func(c *Client) {
		su, err := c.SubUsers.Update(context.Background(), "u1", UpdateSubUserParams{TrafficLimit: Int64(0)})
		if err != nil || su.UUID != "u1" {
			t.Fatalf("%v %v", su, err)
		}
	})
	if m != "PUT" || p != "/sub-users/u1" || b["uuid"] != "u1" {
		t.Fatalf("%s %s %v", m, p, b)
	}
	if v, ok := b["traffic_limit"]; !ok || v.(float64) != 0 {
		t.Fatalf("traffic_limit 0 must be sent (it cuts the user off): %v", b)
	}
}

func TestSubUserDeleteBody(t *testing.T) {
	m, p, b, _ := capture(t, `{"success":true,"payload":null}`, func(c *Client) {
		if err := c.SubUsers.Delete(context.Background(), "u1", String("123456")); err != nil {
			t.Fatal(err)
		}
	})
	if m != "DELETE" || p != "/sub-users/u1" || b["uuid"] != "u1" || b["twofa_code"] != "123456" {
		t.Fatalf("%s %s %v", m, p, b)
	}
}

func TestSubUserCreateBytes(t *testing.T) {
	_, _, b, _ := capture(t, `{"success":true,"payload":{"uuid":"u"}}`, func(c *Client) {
		c.SubUsers.Create(context.Background(), CreateSubUserParams{ProxyPassword: "abcdefghi", TrafficLimit: Int64(GB(5))})
	})
	if b["traffic_limit"].(float64) != 5e9 || b["proxy_password"] != "abcdefghi" {
		t.Fatalf("%v", b)
	}
}

func TestResetUsagePath(t *testing.T) {
	m, p, b, _ := capture(t, `{"success":true,"payload":[]}`, func(c *Client) {
		c.SubUsers.ResetUsage(context.Background(), []string{"a", "b"})
	})
	if m != "POST" || p != "/sub-users/reset-usage" || len(b["ids"].([]any)) != 2 {
		t.Fatalf("%s %s %v", m, p, b)
	}
}

func TestAnalyticsPeriodIsInteger(t *testing.T) {
	m, p, b, _ := capture(t, `{"data":[1,2],"labels":["a","b"]}`, func(c *Client) {
		r, err := c.Analytics.Traffic(context.Background(), &AnalyticsParams{Period: Period7d})
		if err != nil || len(r.Data) != 2 {
			t.Fatalf("%v %v", r, err)
		}
	})
	if m != "POST" || p != "/traffic" || b["period"].(float64) != 2 {
		t.Fatalf("%s %s %v", m, p, b)
	}
}

func TestPaymentsCreateFlatResponseAndGate(t *testing.T) {
	_, p, b, _ := capture(t, `{"success":true,"payment_id":"p1","checkout_url":"https://x","amount_usd":5}`, func(c *Client) {
		r, err := c.Payments.Create(context.Background(), CreatePaymentParams{Type: "regular", PlanID: "pl", Gate: GateCard})
		if err != nil || r.PaymentID != "p1" || r.CheckoutURL == nil || *r.CheckoutURL != "https://x" {
			t.Fatalf("%+v %v", r, err)
		}
	})
	if p != "/payments" || b["gate"] != "card" {
		t.Fatalf("%s %v", p, b)
	}
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call API") })
	if _, err := c.Payments.Create(context.Background(), CreatePaymentParams{Gate: GateCrypto}); err == nil {
		t.Fatal("crypto without code must fail client-side")
	}
}

func TestGroupGetFiltersList(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"success":true,"payload":[{"id":"g1","name":"A"},{"id":"g2","name":"B"}]}`))
	})
	g, err := c.SubUserGroups.Get(context.Background(), "g2")
	if err != nil || g.Name != "B" {
		t.Fatalf("%v %v", g, err)
	}
	if _, err := c.SubUserGroups.Get(context.Background(), "nope"); !IsNotFoundError(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestResellerOrderIdempotencyKey(t *testing.T) {
	var key string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		key = r.Header.Get("Idempotency-Key")
		w.Write([]byte(`{"success":true,"payload":{"id":"o1","status":"pending"}}`))
	})
	o, err := c.Reseller.Orders.Create(context.Background(), &CreateResellerOrderParams{PlanID: "pl", Quantity: 1})
	if err != nil || o.ID != "o1" || len(key) < 16 {
		t.Fatalf("%v %v key=%q", o, err, key)
	}
	c.Reseller.Orders.Create(context.Background(), &CreateResellerOrderParams{PlanID: "pl", Quantity: 1, IdempotencyKey: "mine"})
	if key != "mine" {
		t.Fatalf("explicit key not sent: %q", key)
	}
}

func TestISPTestExpiredDecodesWholeBody(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"success":false,"payload":null,"error_code":"proxy_expired","description":"expired"}`))
	})
	r, err := c.ISPProxies.Test(context.Background(), "i1")
	if err != nil || r.Success || r.ErrorCode != "proxy_expired" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestToolsIPInfoQuery(t *testing.T) {
	_, p, _, q := capture(t, `{"data":{"ip":"1.1.1.1"}}`, func(c *Client) {
		out, err := c.Tools.IPInfo(context.Background(), "1.1.1.1")
		if err != nil || out["ip"] != "1.1.1.1" {
			t.Fatalf("%v %v", out, err)
		}
	})
	if p != "/tools/ip-info" || q != "ip=1.1.1.1" {
		t.Fatalf("%s ?%s", p, q)
	}
}

func TestProxyDescriptorCreate(t *testing.T) {
	_, _, b, _ := capture(t, `{"success":true,"payload":{"host":"gate.proxyhat.com","port":8080,"username":"u","password":"p","url":"http://u:p@gate.proxyhat.com:8080"}}`, func(c *Client) {
		d, err := c.ProxyDescriptors.Create(context.Background(), &CreateProxyDescriptorParams{
			SubUserUUID: "u1", Protocol: "http", Location: &DescriptorLocation{Country: "us"},
		})
		if err != nil || d.Port != 8080 {
			t.Fatalf("%+v %v", d, err)
		}
	})
	if b["sub_user_uuid"] != "u1" {
		t.Fatalf("%v", b)
	}
}

func TestPlanNamesEscaped(t *testing.T) {
	for _, kind := range []string{"regular", "subscription"} {
		want := "/plans/" + kind + "/a%2Fb%3Fx=1"
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.RequestURI != want {
				t.Errorf("got %q, want %q", r.RequestURI, want)
			}
			w.Write([]byte(`{"payload":{}}`))
		})
		var err error
		if kind == "regular" {
			_, err = c.Plans.GetRegular(context.Background(), "a/b?x=1")
		} else {
			_, err = c.Plans.GetSubscription(context.Background(), "a/b?x=1")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestResellerOrderNilParams(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("missing idempotency key")
		}
		w.Write([]byte(`{"success":true,"payload":{"id":"o1"}}`))
	})
	o, err := c.Reseller.Orders.Create(context.Background(), nil)
	if err != nil || o.ID != "o1" || o.Replayed {
		t.Fatalf("order=%+v err=%v", o, err)
	}
}

func TestResellerOrderDefaultQuantity(t *testing.T) {
	for _, params := range []any{ResellerQuoteParams{PlanID: "p"}, CreateResellerOrderParams{PlanID: "p"}} {
		body, err := json.Marshal(params)
		if err != nil || string(body) != `{"plan_id":"p"}` {
			t.Errorf("%T: body=%s err=%v", params, body, err)
		}
	}
}

func TestResellerOrderReplay(t *testing.T) {
	ctx := context.Background()
	c := fixtureClient(t, `{"success":true,"description":"Reseller order (replayed)","payload":{"id":"original"}}`)
	o, err := c.Reseller.Orders.Create(ctx, &CreateResellerOrderParams{IdempotencyKey: "purchase"})
	if err != nil || !o.Replayed || o.ID != "original" {
		t.Fatalf("order=%+v err=%v", o, err)
	}

	c = fixtureClient(t, `{"success":true,"description":"Reseller renewal (RePlAyEd)","payload":{"id":"renewal"}}`)
	o, err = c.Reseller.Proxies.Renew(ctx, "proxy", &RenewResellerProxyParams{IdempotencyKey: "renew"})
	if err != nil || !o.Replayed || o.ID != "renewal" {
		t.Fatalf("renewal=%+v err=%v", o, err)
	}
}

func TestClearSubUserGroupPreservesTrafficLimit(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if string(body["traffic_limit"]) != "9007199254740993" || string(body["sub_user_group_id"]) != "null" {
			t.Errorf("unexpected update: %s", body)
		}
		w.Write([]byte(`{}`))
	})
	_, err := c.SubUsers.Update(context.Background(), "u1", UpdateSubUserParams{
		ClearSubUserGroup: true, TrafficLimit: Int64(9007199254740993),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestResellerPagination(t *testing.T) {
	ctx := context.Background()
	p := &ResellerListParams{Page: Int(2), PerPage: Int(25)}
	for name, call := range map[string]func(*Client){
		"ledger": func(c *Client) {
			c.Reseller.Ledger(ctx, &ResellerLedgerParams{Page: p.Page, PerPage: p.PerPage})
		},
		"topups": func(c *Client) { c.Reseller.Topups.List(ctx, nil, p) },
		"orders": func(c *Client) {
			c.Reseller.Orders.List(ctx, &ResellerOrdersParams{Page: p.Page, PerPage: p.PerPage})
		},
		"proxies": func(c *Client) {
			c.Reseller.Proxies.List(ctx, &ResellerProxiesParams{Page: p.Page, PerPage: p.PerPage})
		},
		"deliveries": func(c *Client) { c.Reseller.Webhook.Deliveries(ctx, p) },
	} {
		_, _, _, query := capture(t, `{}`, call)
		if query != "page=2&per_page=25" {
			t.Errorf("%s query = %q", name, query)
		}
	}
}
