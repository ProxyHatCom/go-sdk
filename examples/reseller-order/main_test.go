package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	proxyhat "github.com/ProxyHatCom/go-sdk"
)

func TestBuyRequiresOrderKey(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if key := r.Header.Get("Idempotency-Key"); key != "order-123" {
			t.Errorf("unexpected key %q", key)
		}
		fmt.Fprint(w, `{"success":true,"payload":{"id":"o1"}}`)
	}))
	defer srv.Close()
	client := proxyhat.NewClient("tok", proxyhat.WithBaseURL(srv.URL))
	for _, key := range []string{"", "  "} {
		t.Setenv("ORDER_KEY", key)
		if _, err := buy(context.Background(), client, "plan"); err == nil || calls.Load() != 0 {
			t.Fatal("expected rejection before purchase")
		}
	}
	t.Setenv("ORDER_KEY", "order-123")
	for range 2 {
		if _, err := buy(context.Background(), client, "plan"); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("got %d requests", calls.Load())
	}
}
