package proxyhat

// Auth types

type RegisterResponse struct {
	Message     string `json:"message"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Requires2FA bool   `json:"requires_2fa"`
}

type TrafficInfo struct {
	Subscription          *string `json:"subscription"`
	SubscriptionStartsAt  *string `json:"subscription_starts_at"`
	SubscriptionExpiresAt *string `json:"subscription_expires_at"`
	RegularBytes          int64   `json:"regular_bytes"`
	RegularHuman          string  `json:"regular_human"`
	SubscriptionBytes     int64   `json:"subscription_bytes"`
	SubscriptionHuman     string  `json:"subscription_human"`
	TotalBytes            int64   `json:"total_bytes"`
	TotalHuman            string  `json:"total_human"`
}

type User struct {
	UUID    string      `json:"uuid"`
	Name    string      `json:"name"`
	Email   string      `json:"email"`
	Traffic TrafficInfo `json:"traffic"`
}

// Sub-user types

// SubUser is a proxy sub-user. All traffic fields are BYTES (1 GB = 10^9).
type SubUser struct {
	UUID             string  `json:"uuid"`
	ProxyUsername    string  `json:"proxy_username"`
	IsDefaultUser    bool    `json:"is_default_user"`
	IsTrafficLimited bool    `json:"is_traffic_limited"`
	UsedTraffic      int64   `json:"used_traffic"`
	TrafficLimit     int64   `json:"traffic_limit"`
	StatsUsedTraffic int64   `json:"stats_used_traffic"`
	LifecycleStatus  string  `json:"lifecycle_status"`
	Name             *string `json:"name"`
	Notes            *string `json:"notes"`
	SubUserGroupID   *string `json:"sub_user_group_id"`
	CreatedAt        string  `json:"created_at"`
}

type BulkDeleteResponse struct {
	Requested int `json:"requested"`
	Deleted   int `json:"deleted"`
	Skipped   int `json:"skipped"`
	NotFound  int `json:"not_found"`
	Failed    int `json:"failed"`
}

// Sub-user group types

type SubUserGroup struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Description   *string `json:"description"`
	SubUsersCount int     `json:"sub_users_count"`
	CreatedAt     string  `json:"created_at"`
	SubUsers      []any   `json:"sub_users"`
}

// Location types

type Country struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Availability   string `json:"availability"`
	ConnectionType string `json:"connection_type"`
}

type Region struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	CountryCode    string  `json:"country_code"`
	Availability   *string `json:"availability"`
	ConnectionType *string `json:"connection_type"`
}

type City struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	CountryCode    string  `json:"country_code"`
	RegionCode     *string `json:"region_code"`
	Availability   *string `json:"availability"`
	ConnectionType *string `json:"connection_type"`
}

type ISP struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	CountryCode    string  `json:"country_code"`
	Availability   *string `json:"availability"`
	ConnectionType *string `json:"connection_type"`
}

type Zipcode struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	CountryCode    string  `json:"country_code"`
	CityCode       *string `json:"city_code"`
	Availability   *string `json:"availability"`
	ConnectionType *string `json:"connection_type"`
}

// Analytics types

// TimeSeriesResponse is a series of values per label. For traffic the values
// are bytes, for requests they are counts.
type TimeSeriesResponse struct {
	Labels []string `json:"labels"`
	Data   []int64  `json:"data"`
}

// TotalResponse holds the total for the period and for the previous one.
type TotalResponse struct {
	Total    int64 `json:"total"`
	Previous int64 `json:"previous"`
}

type DomainBreakdownItem struct {
	Domain    string `json:"domain"`
	Bandwidth int64  `json:"bandwidth"`
	Requests  int64  `json:"requests"`
}

type DomainBreakdownResponse struct {
	Items []DomainBreakdownItem `json:"items"`
}

// Profile types

// Preferences is the flat response of GET/PUT /profile/preferences.
type Preferences struct {
	Message            string           `json:"message,omitempty"`
	Preferences        map[string]any   `json:"preferences"`
	SupportedLanguages []map[string]any `json:"supported_languages,omitempty"`
	CommonTimezones    []map[string]any `json:"common_timezones,omitempty"`
}

// APIKey is an API token. PlainTextToken is returned only on create/regenerate.
type APIKey struct {
	ID             int64    `json:"id"`
	Name           *string  `json:"name"`
	PlainTextToken *string  `json:"plain_text_token"`
	CreatedAt      *string  `json:"created_at"`
	LastUsedAt     *string  `json:"last_used_at"`
	ExpiresAt      *string  `json:"expires_at"`
	Abilities      []string `json:"abilities"`
}

// Coupon types

type Coupon struct {
	ID          string   `json:"id"`
	Code        string   `json:"code"`
	Type        string   `json:"type"`
	Data        any      `json:"data"`
	Discount    *float64 `json:"discount"`
	FinalAmount *float64 `json:"final_amount"`
}

type CouponResponse struct {
	Success bool    `json:"success"`
	Coupon  *Coupon `json:"coupon"`
}
