package proxyhat

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Gateway endpoints.
const (
	GatewayHost       = "gate.proxyhat.com"
	GatewayPortHTTP   = 8080
	GatewayPortSOCKS5 = 1080
)

// Proxy protocols for ConnectionOptions.Protocol.
const (
	ProtocolHTTP   = "http"
	ProtocolSOCKS5 = "socks5"
)

// Session modes for ConnectionOptions.Session.
const (
	SessionRotating = "rotating"
	SessionSticky   = "sticky"
	SessionNoRotate = "norotate"
)

// Quality filters for ConnectionOptions.Filter.
const (
	FilterHigh            = "filter-high"
	FilterHighSpeedFast   = "filter-high-speed-fast"
	FilterMedium          = "filter-medium"
	FilterMediumSpeedFast = "filter-medium-speed-fast"
	FilterNone            = "none"
)

// ConnectionOptions describes a proxy connection built locally by ConnectionURL.
type ConnectionOptions struct {
	// Username and Password are the sub-user proxy credentials (required).
	Username string
	Password string
	// Protocol is ProtocolHTTP (default) or ProtocolSOCKS5.
	Protocol string
	// Country is an ISO code, e.g. "us". Empty means any ("country-any").
	Country string
	// Region and City narrow the location. City requires Region.
	Region string
	City   string
	// ISP restricts the exit to one ISP.
	ISP string
	// Mobile selects mobile exits (-type-mobile).
	Mobile bool
	// IPv4Only adds -ipv4-true.
	IPv4Only bool
	// Session is SessionRotating (default), SessionSticky or SessionNoRotate.
	Session string
	// SessionID is the sticky/norotate session id; generated (16 hex) when empty.
	SessionID string
	// TTLSeconds is the sticky lifetime, clamped to 60..86400. Default 1800 (30m).
	TTLSeconds int
	// Filter is one of the Filter* constants. Empty adds no filter token, which
	// means NO quality filtering. Note that the server-side proxy-descriptors
	// endpoint defaults to filter-medium instead; pass FilterMedium here to
	// get the same pool.
	Filter string
}

var (
	// Same rules as the server (ProxyDescriptorController): a location code
	// must not contain whitespace or '-', which would split the username.
	locationCode     = regexp.MustCompile(`^[^\s-]+$`)
	sessionIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8,32}$`)
)

// ErrCityWithoutRegion is returned when City is set without Region.
var ErrCityWithoutRegion = errors.New("proxyhat: city requires region")

func humanizeTTL(seconds int) string {
	if seconds <= 0 {
		seconds = 1800
	}
	if seconds < 60 {
		seconds = 60
	}
	if seconds > 86400 {
		seconds = 86400
	}
	h, m, s := seconds/3600, (seconds%3600)/60, seconds%60
	var b strings.Builder
	if h > 0 {
		fmt.Fprintf(&b, "%dh", h)
	}
	if m > 0 {
		fmt.Fprintf(&b, "%dm", m)
	}
	if h == 0 && s > 0 {
		fmt.Fprintf(&b, "%ds", s)
	}
	return b.String()
}

func randomSessionID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic("proxyhat: crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// ConnectionUsername builds the gateway username with its option tokens.
func ConnectionUsername(o ConnectionOptions) (string, error) {
	if o.Username == "" {
		return "", errors.New("proxyhat: username is required")
	}
	if o.City != "" && o.Region == "" {
		return "", ErrCityWithoutRegion
	}
	for _, f := range []struct{ name, v string }{
		{"country", o.Country}, {"region", o.Region}, {"city", o.City}, {"isp", o.ISP},
	} {
		if f.v != "" && !locationCode.MatchString(f.v) {
			return "", fmt.Errorf("proxyhat: invalid %s code %q: must be non-empty without whitespace or '-'", f.name, f.v)
		}
	}
	if o.SessionID != "" && !sessionIDPattern.MatchString(o.SessionID) {
		return "", fmt.Errorf("proxyhat: invalid session id %q: must be 8-32 hex characters", o.SessionID)
	}
	country := strings.ToLower(o.Country)
	if country == "" {
		country = "any"
	}
	parts := []string{o.Username, "country", country}
	if o.Region != "" {
		parts = append(parts, "region", strings.ToLower(o.Region))
	}
	if o.City != "" {
		parts = append(parts, "city", strings.ToLower(o.City))
	}
	if o.ISP != "" {
		parts = append(parts, "isp", strings.ToLower(o.ISP))
	}
	if o.Mobile {
		parts = append(parts, "type", "mobile")
	}
	if o.IPv4Only {
		parts = append(parts, "ipv4", "true")
	}
	switch o.Session {
	case "", SessionRotating:
	case SessionSticky, SessionNoRotate:
		sid := strings.ToLower(o.SessionID)
		if sid == "" {
			sid = randomSessionID()
		}
		parts = append(parts, "sid", sid)
		if o.Session == SessionSticky {
			parts = append(parts, "ttl", humanizeTTL(o.TTLSeconds))
		}
	default:
		return "", fmt.Errorf("proxyhat: unknown session mode %q", o.Session)
	}
	if o.Filter != "" && o.Filter != FilterNone {
		parts = append(parts, o.Filter)
	}
	if o.Session == SessionNoRotate {
		parts = append(parts, "norotate", "true")
	}
	return strings.Join(parts, "-"), nil
}

// ConnectionURL builds a proxy URL such as
// http://user-country-us:pass@gate.proxyhat.com:8080. SOCKS5 uses the
// socks5h:// scheme so DNS is resolved by the gateway.
func ConnectionURL(o ConnectionOptions) (string, error) {
	user, err := ConnectionUsername(o)
	if err != nil {
		return "", err
	}
	scheme, port := "http", GatewayPortHTTP
	switch o.Protocol {
	case "", ProtocolHTTP:
	case ProtocolSOCKS5:
		scheme, port = "socks5h", GatewayPortSOCKS5
	default:
		return "", fmt.Errorf("proxyhat: unknown protocol %q", o.Protocol)
	}
	u := url.URL{
		Scheme: scheme,
		User:   url.UserPassword(user, o.Password),
		Host:   fmt.Sprintf("%s:%d", GatewayHost, port),
	}
	return u.String(), nil
}
