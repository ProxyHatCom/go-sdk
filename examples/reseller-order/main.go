// Quotes a reseller order and buys it only when CONFIRM=1.
// Run: PROXYHAT_API_KEY=... go run ./examples/reseller-order
package main

import (
	"context"
	"fmt"
	"log"
	"os"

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
		fmt.Println("set CONFIRM=1 to buy")
		return
	}
	// The same IdempotencyKey makes a retry after a network error safe.
	order, err := client.Reseller.Orders.Create(ctx, &proxyhat.CreateResellerOrderParams{
		PlanID: plan.ID, Quantity: 1, IdempotencyKey: os.Getenv("ORDER_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("order", order.ID, order.Status)
}
