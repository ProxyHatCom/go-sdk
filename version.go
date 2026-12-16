package proxyhat

// Version is the SDK version. It is the single source for the User-Agent header.
const Version = "0.3.0"

// userAgent returns the User-Agent sent on every request.
func userAgent() string { return "proxyhat-go/" + Version }
