package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ datasource.DataSource              = (*realmDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*realmDataSource)(nil)
)

type realmDataSource struct {
	client *apiclient.Client
}

func newRealmDataSource() datasource.DataSource { return &realmDataSource{} }

func (d *realmDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_realm"
}

func (d *realmDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up an existing realm by KRN or unique name.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("Realm KRN; mutually exclusive with name."),
			"name":        dsStringInput("Realm name; mutually exclusive with krn."),
			"title":       dsStringComputed("Realm title."),
			"description": dsStringComputed("Realm description."),
			"labels":      dsListStringComputed("Realm labels."),
			"metadata":    dsMapStringComputed("Realm metadata."),
			"partition":   dsStringComputed("Realm partition."),
			"region":      dsStringComputed("Realm region."),
			"parent_krn":  dsStringComputed("Parent realm KRN."),
		},
	}
}

func (d *realmDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *realmDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config realmResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	name := valueString(config.Name)
	if (krn == "") == (name == "") {
		resp.Diagnostics.AddError("Invalid realm lookup", "Set exactly one of krn or name.")
		return
	}
	var (
		remote *apiclient.Realm
		err    error
	)
	if krn != "" {
		remote, err = d.client.GetRealm(ctx, krn)
	} else {
		remote, err = d.client.ResolveRealm(ctx, name)
	}
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth realm failed", dsReadError(err))
		return
	}
	state, err := realmModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth realm failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*userDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*userDataSource)(nil)
)

type userDataSource struct {
	client *apiclient.Client
}

func newUserDataSource() datasource.DataSource { return &userDataSource{} }

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a user by KRN or by realm_krn and username.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("User KRN; mutually exclusive with realm_krn/username."),
			"realm_krn":   dsStringInput("Realm KRN; use with username when krn is unset."),
			"username":    dsStringInput("Username; use with realm_krn when krn is unset."),
			"title":       dsStringComputed("User title."),
			"description": dsStringComputed("User description."),
			"labels":      dsListStringComputed("User labels."),
			"metadata":    dsMapStringComputed("User metadata."),
		},
	}
}

func (d *userDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config userResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	username := valueString(config.Username)
	if krn != "" {
		if realmKRN != "" || username != "" {
			resp.Diagnostics.AddError("Invalid user lookup", "Set either krn or realm_krn and username, not both.")
			return
		}
	} else {
		if realmKRN == "" || username == "" {
			resp.Diagnostics.AddError("Invalid user lookup", "Set krn, or set both realm_krn and username.")
			return
		}
		krn = realmKRN + "/users/" + username
	}
	remote, err := d.client.GetUser(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth user failed", dsReadError(err))
		return
	}
	state, err := userModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth user failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*clientDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*clientDataSource)(nil)
)

type clientDataSource struct {
	client *apiclient.Client
}

func newClientDataSource() datasource.DataSource { return &clientDataSource{} }

func (d *clientDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_client"
}

func (d *clientDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up an OIDC client by KRN or by realm_krn and client_id.",
		Attributes: map[string]dsschema.Attribute{
			"krn":                                 dsStringInput("Client KRN; mutually exclusive with realm_krn/client_id."),
			"realm_krn":                           dsStringInput("Realm KRN; use with client_id when krn is unset."),
			"client_id":                           dsStringInput("OAuth client_id; use with realm_krn when krn is unset."),
			"name":                                dsStringComputed("Client display name."),
			"title":                               dsStringComputed("Client title."),
			"description":                         dsStringComputed("Client description."),
			"labels":                              dsListStringComputed("Client labels."),
			"metadata":                            dsMapStringComputed("Client metadata."),
			"redirect_uris":                       dsListStringComputed("Redirect URIs."),
			"grant_types":                         dsListStringComputed("Allowed grant types."),
			"response_types":                      dsListStringComputed("Allowed response types."),
			"token_endpoint_auth_method":          dsStringComputed("Token endpoint auth method."),
			"pkce_required":                       dsBoolComputed("Whether PKCE is required."),
			"restrict_login":                      dsBoolComputed("Whether login is restricted to granted subjects."),
			"allowed_scopes":                      dsListStringComputed("Allowed scopes."),
			"consent_required":                    dsBoolComputed("Whether consent is required."),
			"post_logout_redirect_uris":           dsListStringComputed("Post-logout redirect URIs."),
			"allowed_ip_ranges":                   dsListStringComputed("Allowed IP ranges."),
			"allowed_cert_thumbprints":            dsListStringComputed("Allowed certificate thumbprints."),
			"cert_auth_ca_pem":                    dsStringComputed("Certificate auth CA bundle."),
			"cert_auth_subject_dn":                dsStringComputed("Certificate auth subject DN."),
			"access_token_ttl_seconds":            dsInt64Computed("Access token TTL override."),
			"refresh_token_ttl_seconds":           dsInt64Computed("Refresh token TTL override."),
			"id_token_ttl_seconds":                dsInt64Computed("ID token TTL override."),
			"client_assertion_jwks":               dsStringComputed("Client assertion JWKS."),
			"allowed_resources":                   dsListStringComputed("Allowed resource indicators."),
			"backchannel_logout_uri":              dsStringComputed("Back-channel logout URI."),
			"backchannel_logout_session_required": dsBoolComputed("Whether back-channel logout includes sid."),
			"assigned_scopes":                     dsListStringComputed("Assigned realm scope names."),
			"client_secret_set":                   dsBoolComputed("Whether the client has an active secret."),
		},
	}
}

func (d *clientDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *clientDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config clientResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	clientID := valueString(config.ClientID)
	if krn != "" {
		if realmKRN != "" || clientID != "" {
			resp.Diagnostics.AddError("Invalid client lookup", "Set either krn or realm_krn and client_id, not both.")
			return
		}
	} else {
		if realmKRN == "" || clientID == "" {
			resp.Diagnostics.AddError("Invalid client lookup", "Set krn, or set both realm_krn and client_id.")
			return
		}
		krn = realmKRN + "/clients/" + clientID
	}
	remote, err := d.client.GetClient(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth client failed", dsReadError(err))
		return
	}
	state, err := clientModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth client failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*scopeDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*scopeDataSource)(nil)
)

type scopeDataSource struct {
	client *apiclient.Client
}

func newScopeDataSource() datasource.DataSource { return &scopeDataSource{} }

func (d *scopeDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scope"
}

func (d *scopeDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a realm OAuth scope by KRN or by realm_krn and name.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("Scope KRN; mutually exclusive with realm_krn/name."),
			"realm_krn":   dsStringInput("Realm KRN; use with name when krn is unset."),
			"name":        dsStringInput("Scope name; use with realm_krn when krn is unset."),
			"description": dsStringComputed("Scope description."),
		},
	}
}

func (d *scopeDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *scopeDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config scopeResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	name := valueString(config.Name)
	if krn != "" {
		if realmKRN != "" || name != "" {
			resp.Diagnostics.AddError("Invalid scope lookup", "Set either krn or realm_krn and name, not both.")
			return
		}
	} else {
		if realmKRN == "" || name == "" {
			resp.Diagnostics.AddError("Invalid scope lookup", "Set krn, or set both realm_krn and name.")
			return
		}
		krn = realmKRN + "/scopes/" + name
	}
	remote, err := d.client.GetScope(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth scope failed", dsReadError(err))
		return
	}
	state := scopeModelFromAPI(remote, &config)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*credentialDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*credentialDataSource)(nil)
)

type credentialDataSource struct {
	client *apiclient.Client
}

func newCredentialDataSource() datasource.DataSource { return &credentialDataSource{} }

func (d *credentialDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_credential"
}

func (d *credentialDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a user credential by KRN. Password values are never returned.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringRequired("Credential KRN."),
			"user_krn":    dsStringComputed("Owner user KRN."),
			"type":        dsStringComputed("Credential type."),
			"value":       dsStringSensitiveComputed("Read-only credential value for non-password types; empty for passwords."),
			"title":       dsStringComputed("Credential title."),
			"description": dsStringComputed("Credential description."),
		},
	}
}

func (d *credentialDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *credentialDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config credentialResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing credential KRN", "krn is required.")
		return
	}
	remote, err := d.client.GetCredential(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth credential failed", dsReadError(err))
		return
	}
	state := credentialResourceModel{
		KRN:         stringValueOrNull(remote.KRN),
		UserKRN:     stringValueOrNull(remote.UserKRN),
		Type:        stringValueOrNull(credentialTypeFromAPI(remote.Type)),
		Value:       stringValueOrNull(remote.Value),
		Title:       stringValueOrNull(remote.Title),
		Description: stringValueOrNull(remote.Description),
	}
	if state.KRN.IsNull() {
		state.KRN = types.StringValue(krn)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*signingKeyDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*signingKeyDataSource)(nil)
)

type signingKeyDataSource struct {
	client *apiclient.Client
}

func newSigningKeyDataSource() datasource.DataSource { return &signingKeyDataSource{} }

func (d *signingKeyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_signing_key"
}

func (d *signingKeyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a signing key by kid.",
		Attributes: map[string]dsschema.Attribute{
			"kid":        dsStringRequired("Signing key ID."),
			"algorithm":  dsStringComputed("Signing algorithm."),
			"use":        dsStringComputed("Key use."),
			"not_before": dsStringComputed("Not-before timestamp."),
			"expires_at": dsStringComputed("Expiry timestamp."),
			"public_key": dsStringComputed("PEM-encoded public key."),
		},
	}
}

func (d *signingKeyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *signingKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config jwkResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	kid := valueString(config.KID)
	if kid == "" {
		resp.Diagnostics.AddError("Missing signing key kid", "kid is required.")
		return
	}
	remote, err := d.client.GetJwkKey(ctx, kid)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth signing key failed", dsReadError(err))
		return
	}
	state := jwkModelFromAPI(remote, &config)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*groupDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*groupDataSource)(nil)
)

type groupDataSource struct {
	client *apiclient.Client
}

func newGroupDataSource() datasource.DataSource { return &groupDataSource{} }

func (d *groupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group"
}

func (d *groupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a realm user group by KRN or by realm_krn and path.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("Group KRN; mutually exclusive with realm_krn/path."),
			"realm_krn":   dsStringInput("Realm KRN; use with path when krn is unset."),
			"path":        dsStringInput("Slash-separated group path; use with realm_krn when krn is unset."),
			"name":        dsStringComputed("Group name."),
			"parent_krn":  dsStringComputed("Parent group KRN."),
			"title":       dsStringComputed("Group title."),
			"description": dsStringComputed("Group description."),
			"labels":      dsListStringComputed("Group labels."),
			"metadata":    dsMapStringComputed("Group metadata."),
		},
	}
}

func (d *groupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *groupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config groupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	groupPath := valueString(config.Path)
	if krn != "" {
		if realmKRN != "" || groupPath != "" {
			resp.Diagnostics.AddError("Invalid group lookup", "Set either krn or realm_krn and path, not both.")
			return
		}
	} else {
		if realmKRN == "" || groupPath == "" {
			resp.Diagnostics.AddError("Invalid group lookup", "Set krn, or set both realm_krn and path.")
			return
		}
		krn = realmKRN + "/groups/" + groupPath
	}
	remote, err := d.client.GetRealmUserGroup(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth group failed", dsReadError(err))
		return
	}
	state, err := groupModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth group failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
