package client

import (
	"context"
	"net/http"
	"net/url"
)

// IdentityProvider is the Terraform-managed subset of citadel.v1.IdentityProvider.
// ClientSecret is write-only and never returned; it is sent only in the write
// request wrapper.
type IdentityProvider struct {
	KRN                     string            `json:"krn,omitempty"`
	RealmKRN                string            `json:"realm_krn,omitempty"`
	Name                    string            `json:"name,omitempty"`
	DisplayName             string            `json:"display_name,omitempty"`
	Description             string            `json:"description,omitempty"`
	Protocol                string            `json:"protocol,omitempty"`
	Enabled                 bool              `json:"enabled,omitempty"`
	Issuer                  string            `json:"issuer,omitempty"`
	ClientID                string            `json:"client_id,omitempty"`
	Scopes                  []string          `json:"scopes,omitempty"`
	AutoProvision           bool              `json:"auto_provision,omitempty"`
	ClientSecretPath        string            `json:"client_secret_path,omitempty"`
	Metadata                map[string]string `json:"metadata,omitempty"`
	IconURL                 string            `json:"icon_url,omitempty"`
	IconDisplayURL          string            `json:"icon_display_url,omitempty"`
	ClaimMapping            map[string]string `json:"claim_mapping,omitempty"`
	IdpMetadata             string            `json:"idp_metadata,omitempty"`
	IdpMetadataURL          string            `json:"idp_metadata_url,omitempty"`
	NameIDFormat            string            `json:"name_id_format,omitempty"`
	WantAuthnRequestsSigned bool              `json:"want_authn_requests_signed,omitempty"`
	WantAssertionsSigned    bool              `json:"want_assertions_signed,omitempty"`
	SignatureMethod         string            `json:"signature_method,omitempty"`
	IdpSSOURL               string            `json:"idp_sso_url,omitempty"`
	SPEntityID              string            `json:"sp_entity_id,omitempty"`
	SPMetadataURL           string            `json:"sp_metadata_url,omitempty"`
	SPACSURL                string            `json:"sp_acs_url,omitempty"`
}

type identityProviderEnvelope struct {
	IdentityProvider IdentityProvider `json:"identity_provider"`
}

type identityProviderWriteRequest struct {
	KRN              string           `json:"krn,omitempty"`
	IdentityProvider IdentityProvider `json:"identity_provider"`
	ClientSecret     *string          `json:"client_secret,omitempty"`
}

func (c *Client) CreateIdentityProvider(ctx context.Context, provider IdentityProvider, clientSecret *string) (*IdentityProvider, error) {
	var resp identityProviderEnvelope
	body := identityProviderWriteRequest{IdentityProvider: provider, ClientSecret: clientSecret}
	if err := c.do(ctx, http.MethodPost, "/v1/identity-providers", body, &resp); err != nil {
		return nil, err
	}
	return &resp.IdentityProvider, nil
}

func (c *Client) GetIdentityProvider(ctx context.Context, krn string) (*IdentityProvider, error) {
	var resp identityProviderEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/identity-providers/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.IdentityProvider, nil
}

func (c *Client) UpdateIdentityProvider(ctx context.Context, krn string, provider IdentityProvider, clientSecret *string) (*IdentityProvider, error) {
	var resp identityProviderEnvelope
	body := identityProviderWriteRequest{KRN: krn, IdentityProvider: provider, ClientSecret: clientSecret}
	if err := c.do(ctx, http.MethodPut, "/v1/identity-providers/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.IdentityProvider, nil
}

func (c *Client) DeleteIdentityProvider(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/identity-providers/"+url.PathEscape(krn), nil, nil)
}
