package proxyhat

// String returns a pointer to the given string value.
func String(v string) *string { return &v }

// Int returns a pointer to the given int value.
func Int(v int) *int { return &v }

// Int64 returns a pointer to the given int64 value.
func Int64(v int64) *int64 { return &v }

// Bool returns a pointer to the given bool value.
func Bool(v bool) *bool { return &v }

// Float64 returns a pointer to the given float64 value.
func Float64(v float64) *float64 { return &v }

// BytesPerGB is the number of bytes in one gigabyte. ProxyHat uses decimal
// gigabytes: 1 GB = 10^9 bytes (not 1024^3).
const BytesPerGB int64 = 1_000_000_000

// GB converts gigabytes to the integer bytes the API expects:
// GB(5) == 5_000_000_000. Fractions are not supported; use bytes directly.
func GB(n int64) int64 { return n * BytesPerGB }
