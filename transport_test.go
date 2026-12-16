package proxyhat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newTestClient(t *testing.T, h http.HandlerFunc, opts ...Option) (*Client, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := NewClient("tok", append([]Option{WithBaseURL(srv.URL)}, opts...)...)
	var sleeps []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { sleeps = append(sleeps, d); return nil }
	return c, &sleeps
}

func TestHeadersAndUserAgent(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("auth header: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("User-Agent") != "proxyhat-go/"+Version {
			t.Errorf("user agent: %q", r.Header.Get("User-Agent"))
		}
		w.Write([]byte(`{"success":true,"payload":[]}`))
	})
	if _, err := c.SubUsers.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	if Version != "0.3.0" {
		t.Fatalf("version %s", Version)
	}
}

func TestRetryPostIs429Only(t *testing.T) {
	var n int32
	c, sleeps := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(429)
			w.Write([]byte(`{"message":"slow down"}`))
			return
		}
		w.Write([]byte(`{"success":true,"payload":{}}`))
	})
	if _, err := c.Subscription.Cancel(context.Background()); err != nil {
		t.Fatalf("429 on POST must be retried: %v", err)
	}
	if n != 2 {
		t.Fatalf("attempts = %d", n)
	}
	if len(*sleeps) != 1 || (*sleeps)[0] != 3*time.Second {
		t.Fatalf("Retry-After not honoured: %v", *sleeps)
	}
}

func TestPostServerErrorNotRetried(t *testing.T) {
	for _, code := range []int{500, 502, 503, 504} {
		var n int32
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&n, 1)
			w.WriteHeader(code)
		})
		_, err := c.Subscription.Cancel(context.Background())
		if err == nil || n != 1 {
			t.Fatalf("code %d: POST attempts = %d err=%v", code, n, err)
		}
	}
}

func TestGetServerErrorRetried(t *testing.T) {
	var n int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) < 3 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"success":true,"payload":[]}`))
	})
	if _, err := c.SubUsers.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("attempts = %d, want 3 (default 2 retries)", n)
	}
}

func TestRetriesExhaustedAndDisabled(t *testing.T) {
	var n int32
	h := func(w http.ResponseWriter, r *http.Request) { atomic.AddInt32(&n, 1); w.WriteHeader(502) }
	c, _ := newTestClient(t, h)
	if _, err := c.SubUsers.List(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if n != 3 {
		t.Fatalf("attempts = %d", n)
	}
	n = 0
	c0, _ := newTestClient(t, h, WithMaxRetries(0))
	c0.SubUsers.List(context.Background())
	if n != 1 {
		t.Fatalf("WithMaxRetries(0): attempts = %d", n)
	}
}

func TestRetryReplaysBody(t *testing.T) {
	var n int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil || m["uuid"] != "u1" {
			t.Errorf("attempt body: %q", b)
		}
		if atomic.AddInt32(&n, 1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"success":true,"payload":{"uuid":"u1"}}`))
	})
	if _, err := c.SubUsers.Update(context.Background(), "u1", UpdateSubUserParams{}); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("attempts = %d", n)
	}
}

func TestErrorCodeAnd2FA(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/payments" {
			w.WriteHeader(422)
			w.Write([]byte(`{"success":false,"code":"ISP_DISCONTINUED","message":"gone"}`))
			return
		}
		w.WriteHeader(403)
		w.Write([]byte(`{"message":"2fa","requires_2fa":true}`))
	})
	_, err := c.Payments.Create(context.Background(), CreatePaymentParams{Gate: GateCard})
	if ErrorCode(err) != "ISP_DISCONTINUED" || !IsValidationError(err) {
		t.Fatalf("code: %v", err)
	}
	err = c.SubUsers.Delete(context.Background(), "u1", nil)
	if !IsTwoFactorRequired(err) {
		t.Fatalf("2fa: %v", err)
	}
	var e *Error
	if !asError(err, &e) || !e.Requires2FA {
		t.Fatalf("Requires2FA not set: %v", err)
	}
}

func TestRateLimitErrorAfterRetries(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(429)
	}, WithMaxRetries(1))
	_, err := c.SubUsers.List(context.Background())
	rl, ok := AsRateLimitError(err)
	if !ok || rl.RetryAfter != 7 {
		t.Fatalf("rate limit: %v", err)
	}
}

func TestResellerErrorCode(t *testing.T) {
	for _, tt := range []struct{ body, want string }{
		{`{"success":false,"errors":{"balance":"insufficient_balance"},"description":"Insufficient balance"}`, "insufficient_balance"},
		{`{"errors":{"amount_usd":"below_minimum"}}`, "below_minimum"},
		{`{"errors":{"plan":"isp_discontinued"}}`, "isp_discontinued"},
		{`{"errors":{"plan":"isp_discontinued","restriction":{"type":"ISP_PURCHASE_BLOCKED"}}}`, "ISP_PURCHASE_BLOCKED"},
		{`{"errors":{"amount_usd":["The amount is required."]}}`, ""},
		{`{"errors":{"z":"last","a":"Human message","b":"first"}}`, "first"},
		{`{"code":"ISP_DISCONTINUED","errors":{"plan":"isp_discontinued"}}`, "ISP_DISCONTINUED"},
	} {
		err := checkResponse(&http.Response{StatusCode: http.StatusUnprocessableEntity}, []byte(tt.body))
		if got := ErrorCode(err); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.body, got, tt.want)
		}
	}
}

func TestOneTimeCodeNeverRetried(t *testing.T) {
	for _, status := range []int{429, 502} {
		var n int32
		c, sleeps := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&n, 1)
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(status)
			w.Write([]byte(`{"message":"try later"}`))
		})
		if err := c.SubUsers.Delete(context.Background(), "u1", String("123456")); err == nil {
			t.Fatalf("status %d: expected an error", status)
		}
		if n != 1 || len(*sleeps) != 0 {
			t.Fatalf("status %d: a twofa_code request was replayed: attempts=%d sleeps=%v", status, n, *sleeps)
		}
	}
}

func TestRetryTruncatedResponse(t *testing.T) {
	for _, tt := range []struct {
		method string
		status int
		body   any
		retry  bool
	}{
		{"GET", 429, nil, true},
		{"POST", 429, nil, true},
		{"GET", 503, nil, true},
		{"POST", 503, nil, false},
		{"DELETE", 429, map[string]string{"twofa_code": "123456"}, false},
	} {
		var calls atomic.Int32
		c, sleeps := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Retry-After", "7")
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(tt.status)
				w.Write([]byte("{"))
				return
			}
			w.Write([]byte(`{}`))
		})
		err := c.doRequest(context.Background(), tt.method, "test", tt.body, nil)
		if tt.retry {
			if err != nil || calls.Load() != 2 || len(*sleeps) != 1 || (*sleeps)[0] != 7*time.Second {
				t.Errorf("%s %d: err=%v calls=%d sleeps=%v", tt.method, tt.status, err, calls.Load(), *sleeps)
			}
		} else if err == nil || calls.Load() != 1 || len(*sleeps) != 0 {
			t.Errorf("%s %d: expected failure without retry", tt.method, tt.status)
		}
	}
}
