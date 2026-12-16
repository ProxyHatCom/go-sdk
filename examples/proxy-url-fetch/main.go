// Builds a proxy URL locally and fetches a page through it.
// Run: PROXYHAT_PROXY_USER=... PROXYHAT_PROXY_PASS=... go run ./examples/proxy-url-fetch
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	proxyhat "github.com/ProxyHatCom/go-sdk"
)

func main() {
	// The proxy username/password are the sub-user credentials, not the API token.
	raw, err := proxyhat.ConnectionURL(proxyhat.ConnectionOptions{
		Username: os.Getenv("PROXYHAT_PROXY_USER"),
		Password: os.Getenv("PROXYHAT_PROXY_PASS"),
		Country:  "us",
		Session:  proxyhat.SessionSticky,
		// An empty Filter means no quality filtering.
		Filter: proxyhat.FilterMedium,
	})
	if err != nil {
		log.Fatal(err)
	}
	proxyURL, _ := url.Parse(raw)

	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	resp, err := client.Get("https://api.ipify.org")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	ip, _ := io.ReadAll(resp.Body)
	fmt.Println("exit ip:", string(ip))
}
