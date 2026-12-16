package proxyhat

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestConnectionURLBasics(t *testing.T) {
	u, err := ConnectionURL(ConnectionOptions{Username: "bob", Password: "pw", Country: "US"})
	if err != nil {
		t.Fatal(err)
	}
	if u != "http://bob-country-us:pw@gate.proxyhat.com:8080" {
		t.Fatalf("got %s", u)
	}
	u, _ = ConnectionURL(ConnectionOptions{Username: "bob", Password: "pw", Protocol: ProtocolSOCKS5})
	if u != "socks5h://bob-country-any:pw@gate.proxyhat.com:1080" {
		t.Fatalf("got %s", u)
	}
}

func TestConnectionUsernameTokens(t *testing.T) {
	got, err := ConnectionUsername(ConnectionOptions{
		Username: "bob", Country: "us", Region: "California", City: "LosAngeles",
		ISP: "Comcast", Mobile: true, IPv4Only: true, Filter: FilterMedium,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "bob-country-us-region-california-city-losangeles-isp-comcast-type-mobile-ipv4-true-filter-medium"
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	got, _ = ConnectionUsername(ConnectionOptions{Username: "bob", Country: "us", Filter: FilterNone})
	if got != "bob-country-us" {
		t.Fatalf("filter none must add no token: %s", got)
	}
}

func TestConnectionSticky(t *testing.T) {
	got, err := ConnectionUsername(ConnectionOptions{
		Username: "bob", Country: "de", Session: SessionSticky, SessionID: "abc12345", TTLSeconds: 3661,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "bob-country-de-sid-abc12345-ttl-1h1m" {
		t.Fatalf("got %s", got)
	}
	got, _ = ConnectionUsername(ConnectionOptions{Username: "bob", Session: SessionSticky})
	if !regexp.MustCompile(`^bob-country-any-sid-[0-9a-f]{16}-ttl-30m$`).MatchString(got) {
		t.Fatalf("default sticky: %s", got)
	}
	got, _ = ConnectionUsername(ConnectionOptions{Username: "bob", Session: SessionSticky, SessionID: "aabbccdd", TTLSeconds: 5})
	if !strings.HasSuffix(got, "-ttl-1m") {
		t.Fatalf("ttl must clamp to 60s: %s", got)
	}
	got, _ = ConnectionUsername(ConnectionOptions{Username: "bob", Session: SessionNoRotate, SessionID: "aabbccdd"})
	if got != "bob-country-any-sid-aabbccdd-norotate-true" {
		t.Fatalf("norotate: %s", got)
	}
}

func TestConnectionCityWithoutRegion(t *testing.T) {
	_, err := ConnectionURL(ConnectionOptions{Username: "bob", Password: "pw", Country: "us", City: "miami"})
	if !errors.Is(err, ErrCityWithoutRegion) {
		t.Fatalf("expected ErrCityWithoutRegion, got %v", err)
	}
}

func TestConnectionURLEscapesPassword(t *testing.T) {
	s, err := ConnectionURL(ConnectionOptions{Username: "bob", Password: "p@ss/w:rd"})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if pw, _ := u.User.Password(); pw != "p@ss/w:rd" || u.Host != "gate.proxyhat.com:8080" {
		t.Fatalf("bad url %s", s)
	}
}

func TestConnectionErrors(t *testing.T) {
	if _, err := ConnectionURL(ConnectionOptions{}); err == nil {
		t.Fatal("empty username must fail")
	}
	if _, err := ConnectionURL(ConnectionOptions{Username: "a", Protocol: "ftp"}); err == nil {
		t.Fatal("bad protocol must fail")
	}
}

func TestHumanizeTTL(t *testing.T) {
	for seconds, want := range map[int]string{3601: "1h", 3660: "1h1m", 90: "1m30s"} {
		if got := humanizeTTL(seconds); got != want {
			t.Errorf("humanizeTTL(%d) = %q, want %q", seconds, got, want)
		}
	}
}
