package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ datasource.DataSource              = (*tenantDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*tenantDataSource)(nil)
)

type tenantDataSource struct {
	client *apiclient.Client
}

func newTenantDataSource() datasource.DataSource { return &tenantDataSource{} }

func (d *tenantDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (d *tenantDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a tenant by KRN or by realm_krn and name.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("Tenant KRN; mutually exclusive with realm_krn/name."),
			"realm_krn":   dsStringInput("Realm KRN; use with name when krn is unset."),
			"name":        dsStringInput("Tenant name; use with realm_krn when krn is unset."),
			"title":       dsStringComputed("Tenant title."),
			"description": dsStringComputed("Tenant description."),
			"labels":      dsListStringComputed("Tenant labels."),
			"metadata":    dsMapStringComputed("Tenant metadata."),
		},
	}
}

func (d *tenantDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *tenantDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config tenantResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	name := valueString(config.Name)
	if krn != "" {
		if realmKRN != "" || name != "" {
			resp.Diagnostics.AddError("Invalid tenant lookup", "Set either krn or realm_krn and name, not both.")
			return
		}
	} else {
		if realmKRN == "" || name == "" {
			resp.Diagnostics.AddError("Invalid tenant lookup", "Set krn, or set both realm_krn and name.")
			return
		}
		krn = realmKRN + "/tenants/" + name
	}
	remote, err := d.client.GetTenant(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth tenant failed", dsReadError(err))
		return
	}
	state, err := tenantModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*tenantGroupDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*tenantGroupDataSource)(nil)
)

type tenantGroupDataSource struct {
	client *apiclient.Client
}

func newTenantGroupDataSource() datasource.DataSource { return &tenantGroupDataSource{} }

func (d *tenantGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant_group"
}

func (d *tenantGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a tenant group by KRN or by tenant_krn and path.",
		Attributes: map[string]dsschema.Attribute{
			"krn":         dsStringInput("Tenant group KRN; mutually exclusive with tenant_krn/path."),
			"tenant_krn":  dsStringInput("Tenant KRN; use with path when krn is unset."),
			"path":        dsStringInput("Slash-separated group path; use with tenant_krn when krn is unset."),
			"name":        dsStringComputed("Group name."),
			"parent_krn":  dsStringComputed("Parent group KRN."),
			"title":       dsStringComputed("Group title."),
			"description": dsStringComputed("Group description."),
			"labels":      dsListStringComputed("Group labels."),
			"metadata":    dsMapStringComputed("Group metadata."),
		},
	}
}

func (d *tenantGroupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *tenantGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config tenantGroupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	tenantKRN := valueString(config.TenantKRN)
	groupPath := valueString(config.Path)
	if krn != "" {
		if tenantKRN != "" || groupPath != "" {
			resp.Diagnostics.AddError("Invalid tenant group lookup", "Set either krn or tenant_krn and path, not both.")
			return
		}
	} else {
		if tenantKRN == "" || groupPath == "" {
			resp.Diagnostics.AddError("Invalid tenant group lookup", "Set krn, or set both tenant_krn and path.")
			return
		}
		krn = tenantKRN + "/groups/" + groupPath
	}
	remote, err := d.client.GetTenantUserGroup(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth tenant group failed", dsReadError(err))
		return
	}
	state, err := tenantGroupModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant group failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*identityProviderDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*identityProviderDataSource)(nil)
)

type identityProviderDataSource struct {
	client *apiclient.Client
}

func newIdentityProviderDataSource() datasource.DataSource { return &identityProviderDataSource{} }

type identityProviderDataSourceModel struct {
	KRN                     types.String `tfsdk:"krn"`
	RealmKRN                types.String `tfsdk:"realm_krn"`
	Name                    types.String `tfsdk:"name"`
	DisplayName             types.String `tfsdk:"display_name"`
	Description             types.String `tfsdk:"description"`
	Protocol                types.String `tfsdk:"protocol"`
	Enabled                 types.Bool   `tfsdk:"enabled"`
	Issuer                  types.String `tfsdk:"issuer"`
	ClientID                types.String `tfsdk:"client_id"`
	Scopes                  types.List   `tfsdk:"scopes"`
	AutoProvision           types.Bool   `tfsdk:"auto_provision"`
	ClientSecretPath        types.String `tfsdk:"client_secret_path"`
	Metadata                types.Map    `tfsdk:"metadata"`
	IconURL                 types.String `tfsdk:"icon_url"`
	IconDisplayURL          types.String `tfsdk:"icon_display_url"`
	ClaimMapping            types.Map    `tfsdk:"claim_mapping"`
	IdpMetadata             types.String `tfsdk:"idp_metadata"`
	NameIDFormat            types.String `tfsdk:"name_id_format"`
	WantAuthnRequestsSigned types.Bool   `tfsdk:"want_authn_requests_signed"`
	WantAssertionsSigned    types.Bool   `tfsdk:"want_assertions_signed"`
	SignatureMethod         types.String `tfsdk:"signature_method"`
	IdpSSOURL               types.String `tfsdk:"idp_sso_url"`
	SPEntityID              types.String `tfsdk:"sp_entity_id"`
	SPMetadataURL           types.String `tfsdk:"sp_metadata_url"`
	SPACSURL                types.String `tfsdk:"sp_acs_url"`
}

func (d *identityProviderDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_provider"
}

func (d *identityProviderDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up an identity provider by KRN or by realm_krn and name.",
		Attributes: map[string]dsschema.Attribute{
			"krn":                        dsStringInput("Identity provider KRN; mutually exclusive with realm_krn/name."),
			"realm_krn":                  dsStringInput("Realm KRN; use with name when krn is unset."),
			"name":                       dsStringInput("Provider name; use with realm_krn when krn is unset."),
			"display_name":               dsStringComputed("Login page label."),
			"description":                dsStringComputed("Provider description."),
			"protocol":                   dsStringComputed("Federation protocol."),
			"enabled":                    dsBoolComputed("Whether the provider is enabled."),
			"issuer":                     dsStringComputed("OIDC issuer URL."),
			"client_id":                  dsStringComputed("OAuth client ID."),
			"scopes":                     dsListStringComputed("Requested scopes."),
			"auto_provision":             dsBoolComputed("Whether users are auto-provisioned."),
			"client_secret_path":         dsStringComputed("OpenBao path holding the client secret, if any."),
			"metadata":                   dsMapStringComputed("Provider metadata."),
			"icon_url":                   dsStringComputed("Provider icon URL."),
			"icon_display_url":           dsStringComputed("Presigned icon URL."),
			"claim_mapping":              dsMapStringComputed("Claim mapping."),
			"idp_metadata":               dsStringComputed("SAML IdP metadata XML."),
			"name_id_format":             dsStringComputed("SAML NameID format."),
			"want_authn_requests_signed": dsBoolComputed("Whether AuthnRequests are signed."),
			"want_assertions_signed":     dsBoolComputed("Whether assertions must be signed."),
			"signature_method":           dsStringComputed("XML signature method."),
			"idp_sso_url":                dsStringComputed("SAML IdP SSO URL."),
			"sp_entity_id":               dsStringComputed("Service Provider entity ID."),
			"sp_metadata_url":            dsStringComputed("Service Provider metadata URL."),
			"sp_acs_url":                 dsStringComputed("Service Provider ACS URL."),
		},
	}
}

func (d *identityProviderDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *identityProviderDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config identityProviderDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(config.KRN)
	realmKRN := valueString(config.RealmKRN)
	name := valueString(config.Name)
	if krn != "" {
		if realmKRN != "" || name != "" {
			resp.Diagnostics.AddError("Invalid identity provider lookup", "Set either krn or realm_krn and name, not both.")
			return
		}
	} else {
		if realmKRN == "" || name == "" {
			resp.Diagnostics.AddError("Invalid identity provider lookup", "Set krn, or set both realm_krn and name.")
			return
		}
		krn = realmKRN + "/identity-providers/" + name
	}
	remote, err := d.client.GetIdentityProvider(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth identity provider failed", dsReadError(err))
		return
	}
	scopes, diags := stringListToTF(ctx, remote.Scopes)
	if diags.HasError() {
		resp.Diagnostics.AddError("Decode Mintauth identity provider failed", diagsError(diags).Error())
		return
	}
	metadata, diags := stringMapToTF(ctx, remote.Metadata)
	if diags.HasError() {
		resp.Diagnostics.AddError("Decode Mintauth identity provider failed", diagsError(diags).Error())
		return
	}
	claimMapping, diags := stringMapToTF(ctx, remote.ClaimMapping)
	if diags.HasError() {
		resp.Diagnostics.AddError("Decode Mintauth identity provider failed", diagsError(diags).Error())
		return
	}
	state := identityProviderDataSourceModel{
		KRN:                     stringValueOrNull(remote.KRN),
		RealmKRN:                stringValueOrNull(remote.RealmKRN),
		Name:                    stringValueOrNull(remote.Name),
		DisplayName:             stringValueOrNull(remote.DisplayName),
		Description:             stringValueOrNull(remote.Description),
		Protocol:                stringValueOrNull(identityProviderProtocolFromAPI(remote.Protocol)),
		Enabled:                 types.BoolValue(remote.Enabled),
		Issuer:                  stringValueOrNull(remote.Issuer),
		ClientID:                stringValueOrNull(remote.ClientID),
		Scopes:                  scopes,
		AutoProvision:           types.BoolValue(remote.AutoProvision),
		ClientSecretPath:        stringValueOrNull(remote.ClientSecretPath),
		Metadata:                metadata,
		IconURL:                 stringValueOrNull(remote.IconURL),
		IconDisplayURL:          stringValueOrNull(remote.IconDisplayURL),
		ClaimMapping:            claimMapping,
		IdpMetadata:             stringValueOrNull(remote.IdpMetadata),
		NameIDFormat:            stringValueOrNull(remote.NameIDFormat),
		WantAuthnRequestsSigned: types.BoolValue(remote.WantAuthnRequestsSigned),
		WantAssertionsSigned:    types.BoolValue(remote.WantAssertionsSigned),
		SignatureMethod:         stringValueOrNull(remote.SignatureMethod),
		IdpSSOURL:               stringValueOrNull(remote.IdpSSOURL),
		SPEntityID:              stringValueOrNull(remote.SPEntityID),
		SPMetadataURL:           stringValueOrNull(remote.SPMetadataURL),
		SPACSURL:                stringValueOrNull(remote.SPACSURL),
	}
	if state.KRN.IsNull() || state.KRN.ValueString() == "" {
		state.KRN = types.StringValue(krn)
	}
	if state.RealmKRN.IsNull() && realmKRN != "" {
		state.RealmKRN = types.StringValue(realmKRN)
	}
	if state.Name.IsNull() && name != "" {
		state.Name = types.StringValue(name)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
