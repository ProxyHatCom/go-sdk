// Quotes a reseller order and buys it only with CONFIRM=1 and ORDER_KEY.
// Run: PROXYHAT_API_KEY=... go run ./examples/reseller-order
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	proxyhat "github.com/ProxyHatCom/go-sdk"
)

func main() {
	ctx := context.Background()
	client := proxyhat.NewClient(os.Getenv("PROXYHAT_API_KEY"))

	plans, meta, err := client.Reseller.Catalog.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("balance:", meta.BalanceUSD, "plans:", len(plans))
	if len(plans) == 0 {
		return
	}
	plan := plans[0]

	quote, err := client.Reseller.Orders.Quote(ctx, &proxyhat.ResellerQuoteParams{PlanID: plan.ID, Quantity: 1})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("quote:", quote)

	if os.Getenv("CONFIRM") != "1" {
		fmt.Println("set CONFIRM=1 and a unique ORDER_KEY to buy")
		return
	}
	order, err := buy(ctx, client, plan.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("order", order.ID, order.Status)
}

func buy(ctx context.Context, client *proxyhat.Client, planID string) (*proxyhat.ResellerOrder, error) {
	// A lost response can hide a successful purchase. Reuse this key on reruns.
	key := strings.TrimSpace(os.Getenv("ORDER_KEY"))
	if key == "" {
		return nil, fmt.Errorf("set ORDER_KEY before buying and reuse it for retries of this order")
	}
	return client.Reseller.Orders.Create(ctx, &proxyhat.CreateResellerOrderParams{
		PlanID: planID, Quantity: 1, IdempotencyKey: key,
	})
}
