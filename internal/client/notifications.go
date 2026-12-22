package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// EmailAccount is a realm-scoped outbound SMTP account. Password is write-only
// and never returned by the API.
type EmailAccount struct {
	Name           string `json:"name,omitempty"`
	Host           string `json:"host,omitempty"`
	Port           int64  `json:"port,omitempty"`
	Username       string `json:"username,omitempty"`
	FromEmail      string `json:"from_email,omitempty"`
	FromName       string `json:"from_name,omitempty"`
	TLSMode        string `json:"tls_mode,omitempty"`
	SkipCertVerify bool   `json:"skip_cert_verify,omitempty"`
	Enabled        bool   `json:"enabled,omitempty"`
}

// UnmarshalJSON accepts protojson's string encoding for the int64 port field
// as well as an ordinary JSON number.
func (a *EmailAccount) UnmarshalJSON(data []byte) error {
	type alias EmailAccount
	aux := struct {
		*alias
		Port flexInt64 `json:"port"`
	}{alias: (*alias)(a)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	a.Port = int64(aux.Port)
	return nil
}

type EmailAccountWrite struct {
	RealmKRN       string  `json:"realm_krn"`
	Name           string  `json:"name,omitempty"`
	Host           *string `json:"host,omitempty"`
	Port           *int64  `json:"port,omitempty"`
	Username       *string `json:"username,omitempty"`
	Password       *string `json:"password,omitempty"`
	FromEmail      *string `json:"from_email,omitempty"`
	FromName       *string `json:"from_name,omitempty"`
	TLSMode        *string `json:"tls_mode,omitempty"`
	SkipCertVerify *bool   `json:"skip_cert_verify,omitempty"`
	Enabled        *bool   `json:"enabled,omitempty"`
}

type emailAccountEnvelope struct {
	Account EmailAccount `json:"account"`
}

type listEmailAccountsResponse struct {
	Accounts       []EmailAccount `json:"accounts"`
	DefaultAccount string         `json:"default_account"`
}

func (c *Client) ListEmailAccounts(ctx context.Context, realmKRN string) ([]EmailAccount, error) {
	var resp listEmailAccountsResponse
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/email-accounts"
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Accounts, nil
}

func (c *Client) CreateEmailAccount(ctx context.Context, req EmailAccountWrite) (*EmailAccount, error) {
	var resp emailAccountEnvelope
	path := "/v1/entities/" + url.PathEscape(req.RealmKRN) + "/email-accounts"
	if err := c.do(ctx, http.MethodPost, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Account, nil
}

func (c *Client) UpdateEmailAccount(ctx context.Context, realmKRN, name string, req EmailAccountWrite) (*EmailAccount, error) {
	var resp emailAccountEnvelope
	req.RealmKRN = realmKRN
	req.Name = name
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/email-accounts/" + url.PathEscape(name)
	if err := c.do(ctx, http.MethodPut, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Account, nil
}

func (c *Client) DeleteEmailAccount(ctx context.Context, realmKRN, name string) error {
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/email-accounts/" + url.PathEscape(name)
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// TemplateDefinition is a notification template version and its source.
type TemplateDefinition struct {
	Name        string          `json:"name,omitempty"`
	Channel     string          `json:"channel,omitempty"`
	Language    string          `json:"language,omitempty"`
	Version     int64           `json:"version,omitempty"`
	Active      bool            `json:"active,omitempty"`
	Description string          `json:"description,omitempty"`
	Tags        []string        `json:"tags,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
	PreviewData json.RawMessage `json:"preview_data,omitempty"`
	RealmScoped bool            `json:"realm_scoped,omitempty"`
	Subject     string          `json:"subject,omitempty"`
	BodyHTML    string          `json:"body_html,omitempty"`
	BodyText    string          `json:"body_text,omitempty"`
}

// UnmarshalJSON accepts protojson's string encoding for the int64 version
// field as well as an ordinary JSON number.
func (t *TemplateDefinition) UnmarshalJSON(data []byte) error {
	type alias TemplateDefinition
	aux := struct {
		*alias
		Version flexInt64 `json:"version"`
	}{alias: (*alias)(t)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	t.Version = int64(aux.Version)
	return nil
}

type templateSummary struct {
	TemplateDefinition
}

type uploadTemplateRequest struct {
	RealmKRN    string          `json:"realm_krn,omitempty"`
	Name        string          `json:"name"`
	Channel     string          `json:"channel,omitempty"`
	Language    string          `json:"language"`
	Version     *int64          `json:"version,omitempty"`
	Description string          `json:"description,omitempty"`
	Tags        []string        `json:"tags,omitempty"`
	Active      *bool           `json:"active,omitempty"`
	Subject     string          `json:"subject,omitempty"`
	BodyHTML    string          `json:"body_html,omitempty"`
	BodyText    string          `json:"body_text,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
	PreviewData json.RawMessage `json:"preview_data,omitempty"`
}

type uploadTemplateResponse struct {
	Template templateSummary `json:"template"`
	Message  string          `json:"message"`
}

type templateEnvelope struct {
	Template TemplateDefinition `json:"template"`
}

func (c *Client) uploadTemplateRequest(ctx context.Context, realmKRN string, body uploadTemplateRequest) (*TemplateDefinition, error) {
	body.RealmKRN = realmKRN
	var resp uploadTemplateResponse
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/templates"
	if err := c.do(ctx, http.MethodPost, path, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Template.TemplateDefinition, nil
}

// UploadTemplateForRealm uploads a template within a realm.
func (c *Client) UploadTemplateForRealm(ctx context.Context, realmKRN string, req TemplateDefinition, includeActive bool) (*TemplateDefinition, error) {
	body := uploadTemplateRequest{
		RealmKRN:    realmKRN,
		Name:        req.Name,
		Channel:     req.Channel,
		Language:    req.Language,
		Description: req.Description,
		Tags:        req.Tags,
		Subject:     req.Subject,
		BodyHTML:    req.BodyHTML,
		BodyText:    req.BodyText,
		Schema:      req.Schema,
		PreviewData: req.PreviewData,
	}
	if req.Version > 0 {
		v := req.Version
		body.Version = &v
	}
	if includeActive {
		a := req.Active
		body.Active = &a
	}
	return c.uploadTemplateRequest(ctx, realmKRN, body)
}

func (c *Client) GetTemplate(ctx context.Context, realmKRN, name, channel, language string) (*TemplateDefinition, error) {
	var resp templateEnvelope
	query := url.Values{}
	if channel != "" {
		query.Set("channel", channel)
	}
	if language != "" {
		query.Set("language", language)
	}
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/templates/" + url.PathEscape(name)
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Template, nil
}

func (c *Client) DeleteTemplate(ctx context.Context, realmKRN, name, channel, language string) error {
	query := url.Values{}
	if channel != "" {
		query.Set("channel", channel)
	}
	if language != "" {
		query.Set("language", language)
	}
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/templates/" + url.PathEscape(name)
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// WebhookConfig is a realm's outbound webhook target.
type WebhookConfig struct {
	URL     string            `json:"url,omitempty"`
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Query   map[string]string `json:"query,omitempty"`
	Enabled bool              `json:"enabled,omitempty"`
}

type webhookEnvelope struct {
	Config WebhookConfig `json:"config"`
}

type setWebhookRequest struct {
	RealmKRN string        `json:"realm_krn"`
	Config   WebhookConfig `json:"config"`
}

func (c *Client) GetWebhookConfig(ctx context.Context, realmKRN string) (*WebhookConfig, error) {
	var resp webhookEnvelope
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/webhook"
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Config, nil
}

func (c *Client) SetWebhookConfig(ctx context.Context, realmKRN string, config WebhookConfig) error {
	path := "/v1/entities/" + url.PathEscape(realmKRN) + "/webhook"
	return c.do(ctx, http.MethodPut, path, setWebhookRequest{RealmKRN: realmKRN, Config: config}, nil)
}

// EntitySetting is one key/value setting on a realm.
type EntitySetting struct {
	EntityKRN string `json:"entity_krn,omitempty"`
	Key       string `json:"key,omitempty"`
	Value     string `json:"value,omitempty"`
}

type listEntitySettingsResponse struct {
	Settings []EntitySetting `json:"settings"`
}

type upsertEntitySettingsRequest struct {
	EntityKRN string            `json:"entity_krn"`
	Settings  map[string]string `json:"settings"`
}

func (c *Client) ListEntitySettings(ctx context.Context, entityKRN string) ([]EntitySetting, error) {
	var resp listEntitySettingsResponse
	path := "/v1/entities/" + url.PathEscape(entityKRN) + "/settings"
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Settings, nil
}

func (c *Client) UpsertEntitySettings(ctx context.Context, entityKRN string, settings map[string]string) error {
	path := "/v1/entities/" + url.PathEscape(entityKRN) + "/settings"
	return c.do(ctx, http.MethodPut, path, upsertEntitySettingsRequest{EntityKRN: entityKRN, Settings: settings}, nil)
}

func (c *Client) DeleteEntitySetting(ctx context.Context, entityKRN, key string) error {
	path := "/v1/entities/" + url.PathEscape(entityKRN) + "/settings/" + url.PathEscape(key)
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}
