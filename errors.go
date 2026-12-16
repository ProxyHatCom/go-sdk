package proxyhat

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Error represents an API error response.
//
// Code is the machine-readable business error code, if present.
// Requires2FA is true on a 403 that asks for a two-factor code: repeat the call
// with the twofa_code field set.
type Error struct {
	Message     string `json:"message"`
	StatusCode  int    `json:"status_code"`
	Errors      any    `json:"errors,omitempty"`
	Code        string `json:"code,omitempty"`
	Requires2FA bool   `json:"requires_2fa,omitempty"`
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("proxyhat: %d %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("proxyhat: %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// RateLimitError is returned when the API rate limit is exceeded (HTTP 429).
type RateLimitError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status_code"`
	Errors     any    `json:"errors,omitempty"`
	Code       string `json:"code,omitempty"`
	RetryAfter int    `json:"retry_after"`
}

func (e *RateLimitError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("proxyhat: %d %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("proxyhat: %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// IsAuthenticationError returns true if the error is a 401 Unauthorized.
func IsAuthenticationError(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusUnauthorized
	}
	var rle *RateLimitError
	if errors.As(err, &rle) {
		return rle.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsTwoFactorRequired returns true if the API answered 403 asking for a
// twofa_code. Repeat the same call with the code set.
func IsTwoFactorRequired(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Requires2FA
	}
	return false
}

// ErrorCode returns the business error code ("" if the error has none).
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	var rle *RateLimitError
	if errors.As(err, &rle) {
		return rle.Code
	}
	return ""
}

// IsPermissionError returns true if the error is a 403 Forbidden.
func IsPermissionError(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusForbidden
	}
	return false
}

// IsNotFoundError returns true if the error is a 404 Not Found.
func IsNotFoundError(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusNotFound
	}
	return false
}

// IsGoneError returns true if the error is a 410 Gone (revoked or expired connection).
func IsGoneError(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusGone
	}
	return false
}

// IsValidationError returns true if the error is a 422 Unprocessable Entity.
func IsValidationError(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusUnprocessableEntity
	}
	return false
}

// IsRateLimitError returns true if the error is a 429 Too Many Requests.
func IsRateLimitError(err error) bool {
	var rle *RateLimitError
	if errors.As(err, &rle) {
		return true
	}
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusTooManyRequests
	}
	return false
}

// AsRateLimitError extracts a RateLimitError from err if present.
func AsRateLimitError(err error) (*RateLimitError, bool) {
	var rle *RateLimitError
	if errors.As(err, &rle) {
		return rle, true
	}
	return nil, false
}

var machineCode = regexp.MustCompile(`^[A-Za-z_]+$`)

func codeFromErrors(errs any) string {
	fields, _ := errs.(map[string]any)
	restriction, _ := fields["restriction"].(map[string]any)
	if code, ok := restriction["type"].(string); ok {
		return code
	}

	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if code, ok := fields[key].(string); ok && machineCode.MatchString(code) {
			return code
		}
	}
	return ""
}

func checkResponse(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	msg := parseErrorMessage(body)

	var errs any
	var code string
	var requires2FA bool
	var raw map[string]json.RawMessage
	if json.Unmarshal(body, &raw) == nil {
		if e, ok := raw["errors"]; ok {
			var parsed any
			if json.Unmarshal(e, &parsed) == nil {
				errs = parsed
			}
		}
		if c, ok := raw["code"]; ok {
			_ = json.Unmarshal(c, &code)
		}
		if code == "" {
			code = codeFromErrors(errs)
		}
		if r, ok := raw["requires_2fa"]; ok {
			_ = json.Unmarshal(r, &requires2FA)
		}
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		rle := &RateLimitError{
			Message:    msg,
			StatusCode: resp.StatusCode,
			Errors:     errs,
			Code:       code,
			RetryAfter: int(parseRetryAfter(resp.Header.Get("Retry-After")) / time.Second),
		}
		return rle
	}

	return &Error{
		Message:     msg,
		StatusCode:  resp.StatusCode,
		Errors:      errs,
		Code:        code,
		Requires2FA: requires2FA,
	}
}

// parseRetryAfter reads a Retry-After header (seconds or an HTTP date).
// It returns 0 when the header is absent or unreadable.
// maxRetryAfter caps a server-provided Retry-After so a hostile or buggy value
// cannot stall the client for hours.
const maxRetryAfter = 60 * time.Second

func parseRetryAfter(v string) time.Duration {
	d := parseRetryAfterRaw(v)
	if d > maxRetryAfter {
		return maxRetryAfter
	}
	return d
}

func parseRetryAfterRaw(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if n, err := strconv.Atoi(v); err == nil {
		if n < 0 {
			return 0
		}
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func parseErrorMessage(body []byte) string {
	var raw map[string]json.RawMessage
	if json.Unmarshal(body, &raw) != nil {
		return ""
	}

	// Try "description" first, then "message"
	for _, key := range []string{"description", "message"} {
		if v, ok := raw[key]; ok {
			var s string
			if json.Unmarshal(v, &s) == nil {
				return s
			}
		}
	}
	return ""
}
