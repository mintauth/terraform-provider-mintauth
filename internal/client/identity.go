package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// User is the subset of citadel.v1.User managed by Terraform. Claims are
// preserved as raw JSON so updates do not erase claims managed elsewhere.
type User struct {
	KRN         string            `json:"krn,omitempty"`
	RealmKRN    string            `json:"realm_krn,omitempty"`
	Username    string            `json:"username,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Claims      json.RawMessage   `json:"claims,omitempty"`
}

type userEnvelope struct {
	User User `json:"user"`
}

type createUserRequest struct {
	User User `json:"user"`
}

type updateUserRequest struct {
	KRN  string `json:"krn"`
	User User   `json:"user"`
}

func (c *Client) CreateUser(ctx context.Context, user User) (*User, error) {
	var resp userEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/users", createUserRequest{User: user}, &resp); err != nil {
		return nil, err
	}
	return &resp.User, nil
}

func (c *Client) GetUser(ctx context.Context, krn string) (*User, error) {
	var resp userEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/users/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.User, nil
}

func (c *Client) UpdateUser(ctx context.Context, krn string, user User) (*User, error) {
	var resp userEnvelope
	body := updateUserRequest{KRN: krn, User: user}
	if err := c.do(ctx, http.MethodPut, "/v1/users/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.User, nil
}

func (c *Client) DeleteUser(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/users/"+url.PathEscape(krn), nil, nil)
}

// Credential is a user authenticator. Value is write-only for passwords and
// read-only for other credential types.
type Credential struct {
	KRN         string `json:"krn,omitempty"`
	UserKRN     string `json:"user_krn,omitempty"`
	Type        string `json:"type,omitempty"`
	Value       string `json:"value,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type credentialEnvelope struct {
	Credential Credential `json:"credential"`
}

type setCredentialRequest struct {
	UserKRN     string `json:"user_krn,omitempty"`
	Type        string `json:"type"`
	Value       string `json:"value"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

func (c *Client) SetCredential(ctx context.Context, userKRN string, cred Credential) (*Credential, error) {
	var resp credentialEnvelope
	body := setCredentialRequest{
		UserKRN:     userKRN,
		Type:        cred.Type,
		Value:       cred.Value,
		Title:       cred.Title,
		Description: cred.Description,
	}
	if err := c.do(ctx, http.MethodPost, "/v1/users/"+url.PathEscape(userKRN)+"/credentials", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Credential, nil
}

func (c *Client) GetCredential(ctx context.Context, krn string) (*Credential, error) {
	var resp credentialEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/credentials/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Credential, nil
}

func (c *Client) DeleteCredential(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/credentials/"+url.PathEscape(krn), nil, nil)
}

// JwkKey is a signing key. The private key never leaves Citadel.
type JwkKey struct {
	KID       string `json:"kid,omitempty"`
	Algorithm string `json:"algorithm,omitempty"`
	Use       string `json:"use,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
	NotBefore string `json:"not_before,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type jwkEnvelope struct {
	Key JwkKey `json:"key"`
}

type createJwkRequest struct {
	KID       string `json:"kid,omitempty"`
	Algorithm string `json:"algorithm"`
	Use       string `json:"use"`
	NotBefore string `json:"not_before,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

func (c *Client) CreateJwkKey(ctx context.Context, key JwkKey) (*JwkKey, error) {
	var resp jwkEnvelope
	body := createJwkRequest{
		KID:       key.KID,
		Algorithm: key.Algorithm,
		Use:       key.Use,
		NotBefore: key.NotBefore,
		ExpiresAt: key.ExpiresAt,
	}
	if err := c.do(ctx, http.MethodPost, "/v1/jwks", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Key, nil
}

func (c *Client) GetJwkKey(ctx context.Context, kid string) (*JwkKey, error) {
	var resp jwkEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/jwks/"+url.PathEscape(kid), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Key, nil
}

func (c *Client) DeleteJwkKey(ctx context.Context, kid string) error {
	return c.do(ctx, http.MethodDelete, "/v1/jwks/"+url.PathEscape(kid), nil, nil)
}

// RealmUserGroup is a hierarchical group within a realm.
type RealmUserGroup struct {
	KRN         string            `json:"krn,omitempty"`
	RealmKRN    string            `json:"realm_krn,omitempty"`
	Name        string            `json:"name,omitempty"`
	Path        string            `json:"path,omitempty"`
	ParentKRN   string            `json:"parent_krn,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type realmUserGroupEnvelope struct {
	Group RealmUserGroup `json:"group"`
}

type createRealmUserGroupRequest struct {
	Group RealmUserGroup `json:"group"`
}

type updateRealmUserGroupRequest struct {
	KRN   string         `json:"krn"`
	Group RealmUserGroup `json:"group"`
}

func (c *Client) CreateRealmUserGroup(ctx context.Context, group RealmUserGroup) (*RealmUserGroup, error) {
	var resp realmUserGroupEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/realm-user-groups", createRealmUserGroupRequest{Group: group}, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) GetRealmUserGroup(ctx context.Context, krn string) (*RealmUserGroup, error) {
	var resp realmUserGroupEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/realm-user-groups/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) UpdateRealmUserGroup(ctx context.Context, krn string, group RealmUserGroup) (*RealmUserGroup, error) {
	var resp realmUserGroupEnvelope
	body := updateRealmUserGroupRequest{KRN: krn, Group: group}
	if err := c.do(ctx, http.MethodPut, "/v1/realm-user-groups/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) DeleteRealmUserGroup(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/realm-user-groups/"+url.PathEscape(krn), nil, nil)
}

// RealmUserGroupMember is a user membership in a realm user group.
type RealmUserGroupMember struct {
	RealmUserGroupKRN string            `json:"realm_user_group_krn,omitempty"`
	UserKRN           string            `json:"user_krn,omitempty"`
	MembershipType    string            `json:"membership_type,omitempty"`
	Labels            []string          `json:"labels,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
}

type RealmUserGroupMemberInput struct {
	UserKRN        string            `json:"user_krn"`
	MembershipType string            `json:"membership_type"`
	Labels         []string          `json:"labels,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

type realmUserGroupMembersRequest struct {
	RealmUserGroupKRN string                      `json:"realm_user_group_krn"`
	Members           []RealmUserGroupMemberInput `json:"members"`
}

type addRealmUserGroupMembersResponse struct {
	Members []RealmUserGroupMember `json:"members"`
}

type listMeta struct {
	NextPageToken string `json:"next_page_token"`
	PrevPageToken string `json:"prev_page_token"`
}

type listRealmUserGroupMembersResponse struct {
	Meta    listMeta               `json:"meta"`
	Members []RealmUserGroupMember `json:"members"`
}

func (c *Client) AddRealmUserGroupMembers(ctx context.Context, groupKRN string, members []RealmUserGroupMemberInput) ([]RealmUserGroupMember, error) {
	var resp addRealmUserGroupMembersResponse
	body := realmUserGroupMembersRequest{RealmUserGroupKRN: groupKRN, Members: members}
	if err := c.do(ctx, http.MethodPost, "/v1/realm-user-groups/"+url.PathEscape(groupKRN)+"/members", body, &resp); err != nil {
		return nil, err
	}
	return resp.Members, nil
}

func (c *Client) RemoveRealmUserGroupMembers(ctx context.Context, groupKRN string, members []RealmUserGroupMemberInput) error {
	body := realmUserGroupMembersRequest{RealmUserGroupKRN: groupKRN, Members: members}
	return c.do(ctx, http.MethodPost, "/v1/realm-user-groups/"+url.PathEscape(groupKRN)+"/members:remove", body, nil)
}

func (c *Client) ListRealmUserGroupMembers(ctx context.Context, groupKRN string) ([]RealmUserGroupMember, error) {
	var all []RealmUserGroupMember
	pageToken := ""
	for {
		query := url.Values{}
		query.Set("page_size", strconv.Itoa(100))
		if pageToken != "" {
			query.Set("page_token", pageToken)
		}
		path := "/v1/realm-user-groups/" + url.PathEscape(groupKRN) + "/members?" + query.Encode()
		var resp listRealmUserGroupMembersResponse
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

// EscapePath is used by provider code that builds composite paths.
func EscapePath(segment string) string {
	return url.PathEscape(strings.TrimSpace(segment))
}
