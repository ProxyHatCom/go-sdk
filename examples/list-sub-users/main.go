// Lists sub-users with their traffic usage. Run: PROXYHAT_API_KEY=... go run ./examples/list-sub-users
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

	users, err := client.SubUsers.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, u := range users {
		// Traffic is in bytes; 1 GB = 10^9 bytes. A limit of 0 means cut off.
		fmt.Printf("%s  used=%.2f GB  limit=%.2f GB\n", u.UUID,
			float64(u.UsedTraffic)/float64(proxyhat.BytesPerGB),
			float64(u.TrafficLimit)/float64(proxyhat.BytesPerGB))
	}
}
