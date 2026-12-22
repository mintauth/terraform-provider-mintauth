package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Tenant is a realm-scoped multi-tenancy unit. Claims are preserved as raw
// JSON so updates do not erase claims managed elsewhere.
type Tenant struct {
	KRN         string            `json:"krn,omitempty"`
	RealmKRN    string            `json:"realm_krn,omitempty"`
	Name        string            `json:"name,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Claims      json.RawMessage   `json:"claims,omitempty"`
}

type tenantEnvelope struct {
	Tenant Tenant `json:"tenant"`
}

type createTenantRequest struct {
	Tenant Tenant `json:"tenant"`
}

type updateTenantRequest struct {
	KRN    string `json:"krn"`
	Tenant Tenant `json:"tenant"`
}

func (c *Client) CreateTenant(ctx context.Context, tenant Tenant) (*Tenant, error) {
	var resp tenantEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/tenants", createTenantRequest{Tenant: tenant}, &resp); err != nil {
		return nil, err
	}
	return &resp.Tenant, nil
}

func (c *Client) GetTenant(ctx context.Context, krn string) (*Tenant, error) {
	var resp tenantEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/tenants/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Tenant, nil
}

func (c *Client) UpdateTenant(ctx context.Context, krn string, tenant Tenant) (*Tenant, error) {
	var resp tenantEnvelope
	body := updateTenantRequest{KRN: krn, Tenant: tenant}
	if err := c.do(ctx, http.MethodPut, "/v1/tenants/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.Tenant, nil
}

func (c *Client) DeleteTenant(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/tenants/"+url.PathEscape(krn), nil, nil)
}

// TenantMember is a user membership in a tenant.
type TenantMember struct {
	TenantKRN      string            `json:"tenant_krn,omitempty"`
	UserKRN        string            `json:"user_krn,omitempty"`
	MembershipType string            `json:"membership_type,omitempty"`
	Labels         []string          `json:"labels,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

type TenantMemberInput struct {
	UserKRN        string            `json:"user_krn"`
	MembershipType string            `json:"membership_type"`
	Labels         []string          `json:"labels,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

type tenantMembersRequest struct {
	TenantKRN string              `json:"tenant_krn"`
	Members   []TenantMemberInput `json:"members"`
}

type addTenantMembersResponse struct {
	Members []TenantMember `json:"members"`
}

type listTenantMembersResponse struct {
	Meta    listMeta       `json:"meta"`
	Members []TenantMember `json:"members"`
}

func (c *Client) AddTenantMembers(ctx context.Context, tenantKRN string, members []TenantMemberInput) ([]TenantMember, error) {
	var resp addTenantMembersResponse
	body := tenantMembersRequest{TenantKRN: tenantKRN, Members: members}
	if err := c.do(ctx, http.MethodPost, "/v1/tenants/"+url.PathEscape(tenantKRN)+"/members", body, &resp); err != nil {
		return nil, err
	}
	return resp.Members, nil
}

func (c *Client) RemoveTenantMembers(ctx context.Context, tenantKRN string, members []TenantMemberInput) error {
	body := tenantMembersRequest{TenantKRN: tenantKRN, Members: members}
	return c.do(ctx, http.MethodPost, "/v1/tenants/"+url.PathEscape(tenantKRN)+"/members:remove", body, nil)
}

func (c *Client) ListTenantMembers(ctx context.Context, tenantKRN string) ([]TenantMember, error) {
	var all []TenantMember
	pageToken := ""
	for {
		query := url.Values{}
		query.Set("page_size", strconv.Itoa(100))
		if pageToken != "" {
			query.Set("page_token", pageToken)
		}
		path := "/v1/tenants/" + url.PathEscape(tenantKRN) + "/members?" + query.Encode()
		var resp listTenantMembersResponse
		if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, err
		}
		all = append(all, resp.Members...)
		if resp.Meta.NextPageToken == "" {
			return all, nil
		}
		pageToken = resp.Meta.NextPageToken
	}
}

// TenantUserGroup is a hierarchical group of users within a tenant.
type TenantUserGroup struct {
	KRN         string            `json:"krn,omitempty"`
	TenantKRN   string            `json:"tenant_krn,omitempty"`
	Name        string            `json:"name,omitempty"`
	Path        string            `json:"path,omitempty"`
	ParentKRN   string            `json:"parent_krn,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type tenantUserGroupEnvelope struct {
	Group TenantUserGroup `json:"group"`
}

type createTenantUserGroupRequest struct {
	Group TenantUserGroup `json:"group"`
}

type updateTenantUserGroupRequest struct {
	KRN   string          `json:"krn"`
	Group TenantUserGroup `json:"group"`
}

func (c *Client) CreateTenantUserGroup(ctx context.Context, group TenantUserGroup) (*TenantUserGroup, error) {
	var resp tenantUserGroupEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/tenant-user-groups", createTenantUserGroupRequest{Group: group}, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) GetTenantUserGroup(ctx context.Context, krn string) (*TenantUserGroup, error) {
	var resp tenantUserGroupEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/tenant-user-groups/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) UpdateTenantUserGroup(ctx context.Context, krn string, group TenantUserGroup) (*TenantUserGroup, error) {
	var resp tenantUserGroupEnvelope
	body := updateTenantUserGroupRequest{KRN: krn, Group: group}
	if err := c.do(ctx, http.MethodPut, "/v1/tenant-user-groups/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) DeleteTenantUserGroup(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/tenant-user-groups/"+url.PathEscape(krn), nil, nil)
}

// TenantUserGroupMember is a user membership in a tenant user group.
type TenantUserGroupMember struct {
	TenantUserGroupKRN string            `json:"tenant_user_group_krn,omitempty"`
	UserKRN            string            `json:"user_krn,omitempty"`
	MembershipType     string            `json:"membership_type,omitempty"`
	Labels             []string          `json:"labels,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
}

type TenantUserGroupMemberInput struct {
	UserKRN        string            `json:"user_krn"`
	MembershipType string            `json:"membership_type"`
	Labels         []string          `json:"labels,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

type tenantUserGroupMembersRequest struct {
	TenantUserGroupKRN string                       `json:"tenant_user_group_krn"`
	Members            []TenantUserGroupMemberInput `json:"members"`
}

type addTenantUserGroupMembersResponse struct {
	Members []TenantUserGroupMember `json:"members"`
}

type listTenantUserGroupMembersResponse struct {
	Meta    listMeta                `json:"meta"`
	Members []TenantUserGroupMember `json:"members"`
}

func (c *Client) AddTenantUserGroupMembers(ctx context.Context, groupKRN string, members []TenantUserGroupMemberInput) ([]TenantUserGroupMember, error) {
	var resp addTenantUserGroupMembersResponse
	body := tenantUserGroupMembersRequest{TenantUserGroupKRN: groupKRN, Members: members}
	if err := c.do(ctx, http.MethodPost, "/v1/tenant-user-groups/"+url.PathEscape(groupKRN)+"/members", body, &resp); err != nil {
		return nil, err
	}
	return resp.Members, nil
}

func (c *Client) RemoveTenantUserGroupMembers(ctx context.Context, groupKRN string, members []TenantUserGroupMemberInput) error {
	body := tenantUserGroupMembersRequest{TenantUserGroupKRN: groupKRN, Members: members}
	return c.do(ctx, http.MethodPost, "/v1/tenant-user-groups/"+url.PathEscape(groupKRN)+"/members:remove", body, nil)
}

func (c *Client) ListTenantUserGroupMembers(ctx context.Context, groupKRN string) ([]TenantUserGroupMember, error) {
	var all []TenantUserGroupMember
	pageToken := ""
	for {
		query := url.Values{}
		query.Set("page_size", strconv.Itoa(100))
		if pageToken != "" {
			query.Set("page_token", pageToken)
		}
		path := "/v1/tenant-user-groups/" + url.PathEscape(groupKRN) + "/members?" + query.Encode()
		var resp listTenantUserGroupMembersResponse
		if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, err
		}
		all = append(all, resp.Members...)
		if resp.Meta.NextPageToken == "" {
			return all, nil
		}
		pageToken = resp.Meta.NextPageToken
	}
}
