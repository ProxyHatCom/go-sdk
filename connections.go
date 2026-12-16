package proxyhat

import (
	"context"
	"net/url"
)

// ConnectionsService manages saved proxy targets.
type ConnectionsService struct {
	client *Client
}

// ProxyConnection is a saved target without proxy credentials.
type ProxyConnection struct {
	ConnectionID string         `json:"connection_id"`
	Name         *string        `json:"name"`
	SubUserUUID  string         `json:"sub_user_uuid"`
	Params       map[string]any `json:"params"`
	Status       string         `json:"status"`
	CreatedAt    *string        `json:"created_at"`
	LastUsedAt   *string        `json:"last_used_at"`
	ExpiresAt    string         `json:"expires_at"`
	RevokedAt    *string        `json:"revoked_at"`
}

// List returns up to 100 connections, most recently used first. Status is
// "active" (default) or "all" to include expired and revoked connections.
func (s *ConnectionsService) List(ctx context.Context, status *string) ([]ProxyConnection, error) {
	v := url.Values{}
	setStr(v, "status", status)
	var out []ProxyConnection
	if err := s.client.doRequestWithParams(ctx, "GET", "connections", v, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one saved connection.
func (s *ConnectionsService) Get(ctx context.Context, id string) (*ProxyConnection, error) {
	var out ProxyConnection
	if err := s.client.doRequest(ctx, "GET", "connections/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Revoke disables the connection ID. Existing proxy URLs keep working.
func (s *ConnectionsService) Revoke(ctx context.Context, id string) (*ProxyConnection, error) {
	var out ProxyConnection
	if err := s.client.doRequest(ctx, "DELETE", "connections/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
