package proxyhat

import (
	"context"
	"encoding/json"
	"net/url"
)

// SubUsersService handles sub-user endpoints.
type SubUsersService struct {
	client *Client
}

// CreateSubUserParams are the fields of POST /sub-users.
//
// TrafficLimit is integer BYTES (use GB(n)). Leave it nil to send nothing;
// a limit of 0 CUTS THE SUB-USER OFF, it does not mean unlimited.
type CreateSubUserParams struct {
	// ProxyPassword is required: 9-40 characters, [a-zA-Z0-9] only.
	ProxyPassword  string  `json:"proxy_password"`
	TrafficLimit   *int64  `json:"traffic_limit,omitempty"`
	Name           *string `json:"name,omitempty"`  // max 40 characters
	Notes          *string `json:"notes,omitempty"` // max 5000 characters
	SubUserGroupID *string `json:"sub_user_group_id,omitempty"`
	TwofaCode      *string `json:"twofa_code,omitempty"`
}

// UpdateSubUserParams are the fields of PUT /sub-users/{uuid}. Only set fields
// are sent. The sub-user uuid is added to the body for you.
type UpdateSubUserParams struct {
	ProxyPassword  *string `json:"proxy_password,omitempty"`
	TrafficLimit   *int64  `json:"traffic_limit,omitempty"` // bytes; 0 cuts the sub-user off
	Name           *string `json:"name,omitempty"`
	Notes          *string `json:"notes,omitempty"`
	SubUserGroupID *string `json:"sub_user_group_id,omitempty"`
	// ClearSubUserGroup removes the sub-user from its group (sends
	// sub_user_group_id: null). It wins over SubUserGroupID.
	ClearSubUserGroup bool    `json:"-"`
	TwofaCode         *string `json:"twofa_code,omitempty"`
}

type updateSubUserBody struct {
	UUID string `json:"uuid"`
	UpdateSubUserParams
}

// List returns all sub-users.
func (s *SubUsersService) List(ctx context.Context) ([]SubUser, error) {
	var result []SubUser
	err := s.client.doRequest(ctx, "GET", "sub-users", nil, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Create creates a new sub-user.
func (s *SubUsersService) Create(ctx context.Context, params CreateSubUserParams) (*SubUser, error) {
	var result SubUser
	err := s.client.doRequest(ctx, "POST", "sub-users", params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get returns a sub-user by uuid.
func (s *SubUsersService) Get(ctx context.Context, id string) (*SubUser, error) {
	var result SubUser
	err := s.client.doRequest(ctx, "GET", "sub-users/"+url.PathEscape(id), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Update modifies a sub-user.
func (s *SubUsersService) Update(ctx context.Context, id string, params UpdateSubUserParams) (*SubUser, error) {
	var result SubUser
	var body any = updateSubUserBody{UUID: id, UpdateSubUserParams: params}
	if params.ClearSubUserGroup {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		m := map[string]json.RawMessage{}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, err
		}
		m["sub_user_group_id"] = nil
		body = m
	}
	err := s.client.doRequest(ctx, "PUT", "sub-users/"+url.PathEscape(id), body, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete removes a sub-user. Pass a non-nil twofaCode when the account has
// two-factor enabled.
func (s *SubUsersService) Delete(ctx context.Context, id string, twofaCode *string) error {
	body := map[string]any{"uuid": id}
	if twofaCode != nil {
		body["twofa_code"] = *twofaCode
	}
	return s.client.doRequest(ctx, "DELETE", "sub-users/"+url.PathEscape(id), body, nil)
}

// ResetUsage resets traffic usage for the given sub-user uuids and returns
// the affected sub-users.
func (s *SubUsersService) ResetUsage(ctx context.Context, ids []string) ([]SubUser, error) {
	var result []SubUser
	body := map[string]any{"ids": ids}
	err := s.client.doRequest(ctx, "POST", "sub-users/reset-usage", body, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// BulkDelete deletes multiple sub-users.
func (s *SubUsersService) BulkDelete(ctx context.Context, ids []string, twofaCode *string) (*BulkDeleteResponse, error) {
	var result BulkDeleteResponse
	body := map[string]any{"ids": ids}
	if twofaCode != nil {
		body["twofa_code"] = *twofaCode
	}
	err := s.client.doRequest(ctx, "POST", "sub-users/bulk-delete", body, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// BulkMoveToGroup moves multiple sub-users to a group. A nil groupID removes
// them from any group.
func (s *SubUsersService) BulkMoveToGroup(ctx context.Context, ids []string, groupID *string) (any, error) {
	var result any
	body := map[string]any{"ids": ids}
	if groupID != nil {
		body["sub_user_group_id"] = *groupID
	}
	err := s.client.doRequest(ctx, "POST", "sub-users/bulk-move-to-group", body, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
