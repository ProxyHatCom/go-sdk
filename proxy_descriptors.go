package proxyhat

import (
	"context"
	"errors"
	"fmt"
)

// ProxyDescriptorsService builds ready-to-use proxy credentials on the server.
type ProxyDescriptorsService struct {
	client *Client
}

// DescriptorLocation selects the exit location. Codes are sent verbatim.
type DescriptorLocation struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	City    string `json:"city,omitempty"`
	ISP     string `json:"isp,omitempty"`
}

// DescriptorSession configures rotation. Mode is "rotating", "sticky" or
// "norotate". TTL is a string such as "30m" or "12h"; TTLSeconds (60..86400)
// is an alternative. ID is an optional 8-32 character hex session id.
type DescriptorSession struct {
	Mode       string `json:"mode,omitempty"`
	TTL        string `json:"ttl,omitempty"`
	TTLSeconds int    `json:"ttl_seconds,omitempty"`
	ID         string `json:"id,omitempty"`
}

// CreateProxyDescriptorParams are the parameters of ProxyDescriptors.Create.
type CreateProxyDescriptorParams struct {
	SubUserUUID string `json:"sub_user_uuid"`
	// Protocol is required: "http" or "socks5".
	Protocol string              `json:"protocol"`
	Location *DescriptorLocation `json:"location,omitempty"`
	// ConnectionType is "residential" or "mobile".
	ConnectionType string             `json:"connection_type,omitempty"`
	IPv4Only       *bool              `json:"ipv4_only,omitempty"`
	Session        *DescriptorSession `json:"session,omitempty"`
	// Filter is one of filter-high, filter-high-speed-fast, filter-medium,
	// filter-medium-speed-fast, none. The server defaults to filter-medium.
	Filter string `json:"filter,omitempty"`
}

// ProxyDescriptor is a ready proxy endpoint with credentials.
type ProxyDescriptor struct {
	ProviderID          string `json:"provider_id"`
	SubUserUUID         string `json:"sub_user_uuid"`
	Protocol            string `json:"protocol"`
	Filter              string `json:"filter"`
	Host                string `json:"host"`
	Port                int    `json:"port"`
	Username            string `json:"username"`
	Password            string `json:"password"`
	URL                 string `json:"url"`
	HostSocks5          string `json:"host_socks5"`
	HostHTTP            string `json:"host_http"`
	TTLEffectiveSeconds *int   `json:"ttl_effective_seconds"`
}

// Create asks the API to build a proxy descriptor for a sub-user.
func (s *ProxyDescriptorsService) Create(ctx context.Context, params *CreateProxyDescriptorParams) (*ProxyDescriptor, error) {
	if params == nil || params.SubUserUUID == "" {
		return nil, errors.New("proxyhat: SubUserUUID is required")
	}
	if params.Protocol != ProtocolHTTP && params.Protocol != ProtocolSOCKS5 {
		return nil, fmt.Errorf("proxyhat: Protocol is required: %q or %q", ProtocolHTTP, ProtocolSOCKS5)
	}
	var result ProxyDescriptor
	if err := s.client.doRequest(ctx, "POST", "proxy-descriptors", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
