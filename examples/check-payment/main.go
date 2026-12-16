// Checks the status of a payment. Run: PROXYHAT_API_KEY=... go run ./examples/check-payment <payment-id>
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	proxyhat "github.com/ProxyHatCom/go-sdk"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: check-payment <payment-id>")
	}
	client := proxyhat.NewClient(os.Getenv("PROXYHAT_API_KEY"))

	st, err := client.Payments.Check(context.Background(), os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("status:", st.Status, "gate:", st.Gate)
}
