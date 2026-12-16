package proxyhat

import (
	"context"
	"net/url"
)

// SubUserGroupsService handles sub-user group endpoints.
type SubUserGroupsService struct {
	client *Client
}

type CreateSubUserGroupParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type UpdateSubUserGroupParams struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// List returns all sub-user groups.
func (s *SubUserGroupsService) List(ctx context.Context) ([]SubUserGroup, error) {
	var result []SubUserGroup
	err := s.client.doRequest(ctx, "GET", "sub-user-groups", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Create creates a new sub-user group.
func (s *SubUserGroupsService) Create(ctx context.Context, params CreateSubUserGroupParams) (*SubUserGroup, error) {
	var result SubUserGroup
	err := s.client.doRequest(ctx, "POST", "sub-user-groups", params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get returns a sub-user group by ID. The API has no show route, so this lists
// and filters client-side; it returns a 404 *Error when the ID is unknown.
func (s *SubUserGroupsService) Get(ctx context.Context, id string) (*SubUserGroup, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, &Error{Message: "sub-user group not found", StatusCode: 404}
}

// Update modifies a sub-user group.
func (s *SubUserGroupsService) Update(ctx context.Context, id string, params UpdateSubUserGroupParams) (*SubUserGroup, error) {
	var result SubUserGroup
	err := s.client.doRequest(ctx, "PUT", "sub-user-groups/"+url.PathEscape(id), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete removes a sub-user group.
func (s *SubUserGroupsService) Delete(ctx context.Context, id string) error {
	return s.client.doRequest(ctx, "DELETE", "sub-user-groups/"+url.PathEscape(id), nil, nil)
}
