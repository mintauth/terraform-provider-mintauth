// Package client is the HTTP/JSON client for Citadel's /v1 management API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultHTTPTimeout = 30 * time.Second
	userAgent          = "terraform-provider-mintauth"
)

// Config configures a Citadel management API client.
type Config struct {
	// Endpoint is the Citadel base URL, for example https://api.mintauth.io.
	Endpoint string
	// Realm is the realm where username/password authentication happens.
	Realm string
	// Username and Password authenticate with the OAuth 2.0 password grant.
	Username string
	Password string
	// ClientID is the OAuth client used for the password grant. Citadel
	// provisions the public citadel-admin client with the password grant in
	// every realm; callers normally leave this as citadel-admin.
	ClientID string
	// HTTPClient overrides the default HTTP client (useful for tests and
	// custom CA bundles). The caller should configure TLS appropriately.
	HTTPClient *http.Client
}

// APIError is a non-2xx response from the Citadel management API.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("citadel API returned HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("citadel API returned HTTP %d: %s", e.StatusCode, e.Message)
}

// IsNotFound reports whether err is a not-found API response.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// Client talks to Citadel's management API using an OAuth 2.0 password-grant
// access token. Tokens are cached and renewed before expiry.
type Client struct {
	endpoint   string
	realm      string
	username   string
	password   string
	clientID   string
	httpClient *http.Client

	tokenMu sync.Mutex
	token   string
	expiry  time.Time
}

// New validates cfg and returns a management API client.
func New(cfg Config) (*Client, error) {
	if cfg.Endpoint == "" {
		return nil, errors.New("endpoint is required")
	}
	parsed, err := url.Parse(cfg.Endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid endpoint %q", cfg.Endpoint)
	}
	if parsed.Scheme != "https" && !isLoopbackHost(parsed.Hostname()) {
		return nil, fmt.Errorf("endpoint %q must use https", cfg.Endpoint)
	}
	if cfg.Realm == "" {
		return nil, errors.New("realm is required")
	}
	if cfg.Username == "" {
		return nil, errors.New("username is required")
	}
	if cfg.Password == "" {
		return nil, errors.New("password is required")
	}
	if cfg.ClientID == "" {
		return nil, errors.New("client_id is required")
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	return &Client{
		endpoint:   strings.TrimRight(cfg.Endpoint, "/"),
		realm:      cfg.Realm,
		username:   cfg.Username,
		password:   cfg.Password,
		clientID:   cfg.ClientID,
		httpClient: httpClient,
	}, nil
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

type tokenResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   flexInt64 `json:"expires_in"`
}

// accessToken returns a cached management token or fetches a fresh one.
func (c *Client) accessToken(ctx context.Context, refresh bool) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	if !refresh && c.token != "" && time.Now().Before(c.expiry.Add(-30*time.Second)) {
		return c.token, nil
	}

	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("username", c.username)
	form.Set("password", c.password)
	form.Set("client_id", c.clientID)
	form.Set("scope", "openid")
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token",
		c.endpoint, url.PathEscape(c.realm))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request Citadel token: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read Citadel token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", parseAPIError(resp.StatusCode, body)
	}
	var tr tokenResponse
	if err = json.Unmarshal(body, &tr); err != nil {
		return "", fmt.Errorf("decode Citadel token response: %w", err)
	}
	if tr.AccessToken == "" {
		return "", errors.New("Citadel token response did not include an access token")
	}
	expiresIn := int64(tr.ExpiresIn)
	if expiresIn <= 0 {
		expiresIn = 60
	}
	c.token = tr.AccessToken
	c.expiry = time.Now().Add(time.Duration(expiresIn) * time.Second)
	return c.token, nil
}

func (c *Client) invalidateToken() {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	c.token = ""
	c.expiry = time.Time{}
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
	}

	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.accessToken(ctx, attempt > 0)
		if err != nil {
			return err
		}
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, reader)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("citadel API request: %w", err)
		}
		respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read citadel API response: %w", readErr)
		}
		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			c.invalidateToken()
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return parseAPIError(resp.StatusCode, respBody)
		}
		if out != nil && len(respBody) > 0 {
			if err = json.Unmarshal(respBody, out); err != nil {
				return fmt.Errorf("decode citadel API response: %w", err)
			}
		}
		return nil
	}
	return errors.New("citadel API request failed after token refresh")
}

func parseAPIError(status int, body []byte) error {
	apiErr := &APIError{StatusCode: status}
	var payload struct {
		Code             any    `json:"code"`
		Message          string `json:"message"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if json.Unmarshal(body, &payload) == nil {
		apiErr.Message = payload.Message
		switch code := payload.Code.(type) {
		case string:
			apiErr.Code = code
		case float64:
			apiErr.Code = fmt.Sprintf("%.0f", code)
		}
		if apiErr.Code == "" {
			apiErr.Code = payload.Error
		}
		if apiErr.Message == "" {
			apiErr.Message = payload.ErrorDescription
		}
		if apiErr.Message == "" && payload.Error != "" {
			apiErr.Message = payload.Error
		}
	}
	if apiErr.Message == "" {
		apiErr.Message = strings.TrimSpace(string(body))
	}
	return apiErr
}

// Realm is the subset of citadel.v1.Realm managed by Terraform.
type Realm struct {
	KRN         string            `json:"krn,omitempty"`
	Name        string            `json:"name,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Partition   string            `json:"partition,omitempty"`
	Region      string            `json:"region,omitempty"`
	ParentKRN   string            `json:"parent_krn,omitempty"`
}

type realmEnvelope struct {
	Realm Realm `json:"realm"`
}

type realmRequest struct {
	KRN   string `json:"krn,omitempty"`
	Realm Realm  `json:"realm"`
}

func (c *Client) CreateRealm(ctx context.Context, realm Realm) (*Realm, error) {
	var resp realmEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/realms", realmEnvelope{Realm: realm}, &resp); err != nil {
		return nil, err
	}
	return &resp.Realm, nil
}

func (c *Client) GetRealm(ctx context.Context, krn string) (*Realm, error) {
	var resp realmEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/realms/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Realm, nil
}

func (c *Client) UpdateRealm(ctx context.Context, krn string, realm Realm) (*Realm, error) {
	var resp realmEnvelope
	if err := c.do(ctx, http.MethodPut, "/v1/realms/"+url.PathEscape(krn), realmRequest{KRN: krn, Realm: realm}, &resp); err != nil {
		return nil, err
	}
	return &resp.Realm, nil
}

func (c *Client) DeleteRealm(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/realms/"+url.PathEscape(krn), nil, nil)
}

// Scope is a realm scope catalog entry.
type Scope struct {
	KRN         string `json:"krn,omitempty"`
	RealmKRN    string `json:"realm_krn,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type scopeEnvelope struct {
	Scope Scope `json:"scope"`
}

type createScopeRequest struct {
	RealmKRN string `json:"realm_krn"`
	Scope    Scope  `json:"scope"`
}

type updateScopeRequest struct {
	KRN   string `json:"krn"`
	Scope Scope  `json:"scope"`
}

func (c *Client) CreateScope(ctx context.Context, realmKRN string, scope Scope) (*Scope, error) {
	scope.RealmKRN = realmKRN
	var resp scopeEnvelope
	body := createScopeRequest{RealmKRN: realmKRN, Scope: scope}
	if err := c.do(ctx, http.MethodPost, "/v1/scopes", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Scope, nil
}

func (c *Client) GetScope(ctx context.Context, krn string) (*Scope, error) {
	var resp scopeEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/scopes/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Scope, nil
}

func (c *Client) UpdateScope(ctx context.Context, krn string, scope Scope) (*Scope, error) {
	var resp scopeEnvelope
	if err := c.do(ctx, http.MethodPut, "/v1/scopes/"+url.PathEscape(krn), updateScopeRequest{KRN: krn, Scope: scope}, &resp); err != nil {
		return nil, err
	}
	return &resp.Scope, nil
}

func (c *Client) DeleteScope(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/scopes/"+url.PathEscape(krn), nil, nil)
}

// ClientModel is the subset of citadel.v1.Client managed by Terraform. Enum
// fields use the API's protojson enum names; the provider translates them to
// and from the friendly OAuth names users configure.
type ClientModel struct {
	KRN                              string            `json:"krn,omitempty"`
	RealmKRN                         string            `json:"realm_krn,omitempty"`
	Name                             string            `json:"name,omitempty"`
	Title                            string            `json:"title,omitempty"`
	Description                      string            `json:"description,omitempty"`
	Labels                           []string          `json:"labels,omitempty"`
	Metadata                         map[string]string `json:"metadata,omitempty"`
	ClientID                         string            `json:"client_id,omitempty"`
	RedirectURIs                     []string          `json:"redirect_uris,omitempty"`
	GrantTypes                       []string          `json:"grant_types,omitempty"`
	ResponseTypes                    []string          `json:"response_types,omitempty"`
	TokenEndpointAuthMethod          string            `json:"token_endpoint_auth_method,omitempty"`
	PKCERequired                     bool              `json:"pkce_required,omitempty"`
	ClientSecretSet                  bool              `json:"client_secret_set,omitempty"`
	RestrictLogin                    bool              `json:"restrict_login,omitempty"`
	AllowedScopes                    []string          `json:"allowed_scopes,omitempty"`
	ConsentRequired                  *bool             `json:"consent_required,omitempty"`
	PostLogoutRedirectURIs           []string          `json:"post_logout_redirect_uris,omitempty"`
	AllowedIPRanges                  []string          `json:"allowed_ip_ranges,omitempty"`
	AllowedCertThumbprints           []string          `json:"allowed_cert_thumbprints,omitempty"`
	CertAuthCAPEM                    string            `json:"cert_auth_ca_pem,omitempty"`
	CertAuthSubjectDN                string            `json:"cert_auth_subject_dn,omitempty"`
	AccessTokenTTLSeconds            *int64            `json:"access_token_ttl_seconds,omitempty"`
	RefreshTokenTTLSeconds           *int64            `json:"refresh_token_ttl_seconds,omitempty"`
	IDTokenTTLSeconds                *int64            `json:"id_token_ttl_seconds,omitempty"`
	ClientAssertionJWKS              string            `json:"client_assertion_jwks,omitempty"`
	AllowedResources                 []string          `json:"allowed_resources,omitempty"`
	ClaimMappers                     json.RawMessage   `json:"claim_mappers,omitempty"`
	AssignedScopes                   []string          `json:"assigned_scopes,omitempty"`
	BackchannelLogoutURI             string            `json:"backchannel_logout_uri,omitempty"`
	BackchannelLogoutSessionRequired bool              `json:"backchannel_logout_session_required,omitempty"`
}

// UnmarshalJSON accepts protojson's string encoding for int64 TTL fields as
// well as ordinary JSON numbers.
func (c *ClientModel) UnmarshalJSON(data []byte) error {
	type alias ClientModel
	aux := struct {
		*alias
		AccessTokenTTLSeconds  *flexInt64 `json:"access_token_ttl_seconds"`
		RefreshTokenTTLSeconds *flexInt64 `json:"refresh_token_ttl_seconds"`
		IDTokenTTLSeconds      *flexInt64 `json:"id_token_ttl_seconds"`
	}{alias: (*alias)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	c.AccessTokenTTLSeconds = flexInt64ToPtr(aux.AccessTokenTTLSeconds)
	c.RefreshTokenTTLSeconds = flexInt64ToPtr(aux.RefreshTokenTTLSeconds)
	c.IDTokenTTLSeconds = flexInt64ToPtr(aux.IDTokenTTLSeconds)
	return nil
}

type clientEnvelope struct {
	Client ClientModel `json:"client"`
}

type createClientRequest struct {
	Client ClientModel `json:"client"`
}

type updateClientRequest struct {
	KRN    string      `json:"krn"`
	Client ClientModel `json:"client"`
}

type setClientScopesRequest struct {
	ClientKRN string   `json:"client_krn,omitempty"`
	ScopeKRNs []string `json:"scope_krns"`
}

func (c *Client) CreateClient(ctx context.Context, client ClientModel) (*ClientModel, error) {
	var resp clientEnvelope
	if err := c.do(ctx, http.MethodPost, "/v1/clients", createClientRequest{Client: client}, &resp); err != nil {
		return nil, err
	}
	return &resp.Client, nil
}

func (c *Client) GetClient(ctx context.Context, krn string) (*ClientModel, error) {
	var resp clientEnvelope
	if err := c.do(ctx, http.MethodGet, "/v1/clients/"+url.PathEscape(krn), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Client, nil
}

func (c *Client) UpdateClient(ctx context.Context, krn string, client ClientModel) (*ClientModel, error) {
	var resp clientEnvelope
	body := updateClientRequest{KRN: krn, Client: client}
	if err := c.do(ctx, http.MethodPut, "/v1/clients/"+url.PathEscape(krn), body, &resp); err != nil {
		return nil, err
	}
	return &resp.Client, nil
}

func (c *Client) DeleteClient(ctx context.Context, krn string) error {
	return c.do(ctx, http.MethodDelete, "/v1/clients/"+url.PathEscape(krn), nil, nil)
}

func (c *Client) SetClientScopes(ctx context.Context, clientKRN string, scopeKRNs []string) (*ClientModel, error) {
	var resp clientEnvelope
	body := setClientScopesRequest{ClientKRN: clientKRN, ScopeKRNs: scopeKRNs}
	if err := c.do(ctx, http.MethodPut, "/v1/clients/"+url.PathEscape(clientKRN)+"/scopes", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Client, nil
}
