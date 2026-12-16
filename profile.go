package proxyhat

import (
	"context"
	"net/url"
)

// ProfileService handles profile endpoints.
type ProfileService struct {
	client *Client
}

// GetPreferences returns user preferences.
func (s *ProfileService) GetPreferences(ctx context.Context) (*Preferences, error) {
	var result Preferences
	err := s.client.doRequest(ctx, "GET", "profile/preferences", nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePreferences updates user preferences.
func (s *ProfileService) UpdatePreferences(ctx context.Context, preferences map[string]any) (*Preferences, error) {
	var result Preferences
	err := s.client.doRequest(ctx, "PUT", "profile/preferences", preferences, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ListAPIKeys returns all API keys.
func (s *ProfileService) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	var result []APIKey
	err := s.client.doRequest(ctx, "GET", "profile/api-keys", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAPIKey creates a new API key. abilities limits what the key may do
// (for example "sub-users:read"); with none the key gets "*" (full access).
func (s *ProfileService) CreateAPIKey(ctx context.Context, name *string, abilities ...string) (*APIKey, error) {
	var body any
	m := map[string]any{}
	if name != nil {
		m["name"] = *name
	}
	if len(abilities) > 0 {
		m["abilities"] = abilities
	}
	if len(m) > 0 {
		body = m
	}
	var result APIKey
	err := s.client.doRequest(ctx, "POST", "profile/api-keys", body, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteAPIKey deletes an API key by ID.
func (s *ProfileService) DeleteAPIKey(ctx context.Context, id string) error {
	return s.client.doRequest(ctx, "DELETE", "profile/api-keys/"+url.PathEscape(id), nil, nil)
}

// RegenerateAPIKey regenerates an API key.
func (s *ProfileService) RegenerateAPIKey(ctx context.Context, id string) (*APIKey, error) {
	var result APIKey
	err := s.client.doRequest(ctx, "POST", "profile/api-keys/"+url.PathEscape(id)+"/regenerate", nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
