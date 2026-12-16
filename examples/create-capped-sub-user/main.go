// Creates a sub-user capped at 5 GB. Run: PROXYHAT_API_KEY=... go run ./examples/create-capped-sub-user
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	proxyhat "github.com/ProxyHatCom/go-sdk"
)

func main() {
	client := proxyhat.NewClient(os.Getenv("PROXYHAT_API_KEY"))

	su, err := client.SubUsers.Create(context.Background(), proxyhat.CreateSubUserParams{
		// 9-40 characters, letters and digits only.
		ProxyPassword: "ChangeMe12345",
		// Bytes, not gigabytes. GB(5) = 5_000_000_000.
		TrafficLimit: proxyhat.Int64(proxyhat.GB(5)),
		Name:         proxyhat.String("example"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("created", su.UUID, "limit", su.TrafficLimit, "bytes")
}
