package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ resource.Resource                = (*identityProviderResource)(nil)
	_ resource.ResourceWithConfigure   = (*identityProviderResource)(nil)
	_ resource.ResourceWithImportState = (*identityProviderResource)(nil)
)

type identityProviderResource struct {
	client *apiclient.Client
}

func newIdentityProviderResource() resource.Resource {
	return &identityProviderResource{}
}

type identityProviderResourceModel struct {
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
	ClientSecret            types.String `tfsdk:"client_secret"`
	ClientSecretPath        types.String `tfsdk:"client_secret_path"`
	Metadata                types.Map    `tfsdk:"metadata"`
	IconURL                 types.String `tfsdk:"icon_url"`
	IconDisplayURL          types.String `tfsdk:"icon_display_url"`
	ClaimMapping            types.Map    `tfsdk:"claim_mapping"`
	IdpMetadata             types.String `tfsdk:"idp_metadata"`
	IdpMetadataURL          types.String `tfsdk:"idp_metadata_url"`
	NameIDFormat            types.String `tfsdk:"name_id_format"`
	WantAuthnRequestsSigned types.Bool   `tfsdk:"want_authn_requests_signed"`
	WantAssertionsSigned    types.Bool   `tfsdk:"want_assertions_signed"`
	SignatureMethod         types.String `tfsdk:"signature_method"`
	IdpSSOURL               types.String `tfsdk:"idp_sso_url"`
	SPEntityID              types.String `tfsdk:"sp_entity_id"`
	SPMetadataURL           types.String `tfsdk:"sp_metadata_url"`
	SPACSURL                types.String `tfsdk:"sp_acs_url"`
}

func (r *identityProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_provider"
}

func (r *identityProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an external OIDC or SAML identity provider in a Citadel realm.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical identity provider KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the identity provider.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Immutable URL-safe provider slug ([a-z0-9][a-z0-9-]*).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{
				Optional:    true,
				Description: "Label shown on the login page.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Provider description.",
			},
			"protocol": schema.StringAttribute{
				Required:    true,
				Description: "Federation protocol: oidc or saml.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Offer this provider on the hosted login page.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"issuer": schema.StringAttribute{
				Optional:    true,
				Description: "OIDC issuer URL (required for OIDC).",
			},
			"client_id": schema.StringAttribute{
				Optional:    true,
				Description: "OAuth client ID registered with the provider (required for OIDC).",
			},
			"scopes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "OAuth scopes requested from the provider.",
			},
			"auto_provision": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Create realm users on first federated sign-in.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"client_secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Confidential client secret (write-only at Citadel; stored in state for configured input).",
			},
			"client_secret_path": schema.StringAttribute{
				Computed:    true,
				Description: "OpenBao path where the client secret is stored, when configured.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Provider metadata.",
			},
			"icon_url": schema.StringAttribute{
				Optional:    true,
				Description: "Object-storage URL of the provider sign-in icon.",
			},
			"icon_display_url": schema.StringAttribute{
				Computed:    true,
				Description: "Short-lived presigned icon URL.",
			},
			"claim_mapping": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Claim name to CEL expression mapping.",
			},
			"idp_metadata": schema.StringAttribute{
				Optional:    true,
				Description: "SAML 2.0 EntityDescriptor XML (required for SAML).",
			},
			"idp_metadata_url": schema.StringAttribute{
				Optional:    true,
				Description: "URL Citadel fetches SAML metadata from on create/update (write-only).",
			},
			"name_id_format": schema.StringAttribute{
				Optional:    true,
				Description: "SAML NameID format.",
			},
			"want_authn_requests_signed": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Sign outgoing SAML AuthnRequests.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"want_assertions_signed": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Require signed SAML assertions.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"signature_method": schema.StringAttribute{
				Optional:    true,
				Description: "XML signature algorithm, e.g. rsa-sha256.",
			},
			"idp_sso_url": schema.StringAttribute{
				Computed:    true,
				Description: "SAML IdP Single Sign-On endpoint derived from metadata.",
			},
			"sp_entity_id": schema.StringAttribute{
				Computed:    true,
				Description: "Service Provider entity ID.",
			},
			"sp_metadata_url": schema.StringAttribute{
				Computed:    true,
				Description: "Service Provider metadata URL.",
			},
			"sp_acs_url": schema.StringAttribute{
				Computed:    true,
				Description: "Service Provider Assertion Consumer Service URL.",
			},
		},
	}
}

func (r *identityProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, err := requireProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Provider not configured", err.Error())
		return
	}
	r.client = c
}

func identityProviderModelToAPI(ctx context.Context, model identityProviderResourceModel) (apiclient.IdentityProvider, error) {
	protocol, err := identityProviderProtocolToAPI(valueString(model.Protocol))
	if err != nil {
		return apiclient.IdentityProvider{}, err
	}
	scopes, diags := stringListFromTF(ctx, model.Scopes)
	if diags.HasError() {
		return apiclient.IdentityProvider{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.IdentityProvider{}, diagsError(diags)
	}
	claimMapping, diags := stringMapFromTF(ctx, model.ClaimMapping)
	if diags.HasError() {
		return apiclient.IdentityProvider{}, diagsError(diags)
	}
	return apiclient.IdentityProvider{
		KRN:                     valueString(model.KRN),
		RealmKRN:                valueString(model.RealmKRN),
		Name:                    valueString(model.Name),
		DisplayName:             valueString(model.DisplayName),
		Description:             valueString(model.Description),
		Protocol:                protocol,
		Enabled:                 valueBool(model.Enabled),
		Issuer:                  valueString(model.Issuer),
		ClientID:                valueString(model.ClientID),
		Scopes:                  scopes,
		AutoProvision:           valueBool(model.AutoProvision),
		Metadata:                metadata,
		IconURL:                 valueString(model.IconURL),
		ClaimMapping:            claimMapping,
		IdpMetadata:             valueString(model.IdpMetadata),
		IdpMetadataURL:          valueString(model.IdpMetadataURL),
		NameIDFormat:            valueString(model.NameIDFormat),
		WantAuthnRequestsSigned: valueBool(model.WantAuthnRequestsSigned),
		WantAssertionsSigned:    valueBool(model.WantAssertionsSigned),
		SignatureMethod:         valueString(model.SignatureMethod),
	}, nil
}

func identityProviderModelFromAPI(ctx context.Context, remote *apiclient.IdentityProvider, prior *identityProviderResourceModel) (identityProviderResourceModel, error) {
	scopes, diags := stringListToTF(ctx, remote.Scopes)
	if diags.HasError() {
		return identityProviderResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, remote.Metadata)
	if diags.HasError() {
		return identityProviderResourceModel{}, diagsError(diags)
	}
	claimMapping, diags := stringMapToTF(ctx, remote.ClaimMapping)
	if diags.HasError() {
		return identityProviderResourceModel{}, diagsError(diags)
	}
	model := identityProviderResourceModel{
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
	if prior != nil {
		if (model.KRN.IsNull() || model.KRN.ValueString() == "") && !prior.KRN.IsNull() {
			model.KRN = prior.KRN
		}
		if (model.RealmKRN.IsNull() || model.RealmKRN.ValueString() == "") && !prior.RealmKRN.IsNull() {
			model.RealmKRN = prior.RealmKRN
		}
		if (model.Name.IsNull() || model.Name.ValueString() == "") && !prior.Name.IsNull() {
			model.Name = prior.Name
		}
		if (model.Protocol.IsNull() || model.Protocol.ValueString() == "") && !prior.Protocol.IsNull() {
			model.Protocol = prior.Protocol
		}
		// Write-only values are never returned by the server; preserve them so
		// the configured inputs do not churn.
		model.ClientSecret = prior.ClientSecret
		model.IdpMetadataURL = prior.IdpMetadataURL
	}
	return model, nil
}

func (r *identityProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan identityProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	provider, err := identityProviderModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth identity provider configuration", err.Error())
		return
	}
	var secret *string
	if !plan.ClientSecret.IsNull() && !plan.ClientSecret.IsUnknown() && plan.ClientSecret.ValueString() != "" {
		v := plan.ClientSecret.ValueString()
		secret = &v
	}
	created, err := r.client.CreateIdentityProvider(ctx, provider, secret)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth identity provider failed", err.Error())
		return
	}
	state, err := identityProviderModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth identity provider response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *identityProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state identityProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing identity provider KRN", "The identity provider state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetIdentityProvider(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth identity provider failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := identityProviderModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth identity provider response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *identityProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan identityProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state identityProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Optional+Computed flags preserve prior values when omitted.
	if plan.Enabled.IsNull() || plan.Enabled.IsUnknown() {
		plan.Enabled = state.Enabled
	}
	if plan.AutoProvision.IsNull() || plan.AutoProvision.IsUnknown() {
		plan.AutoProvision = state.AutoProvision
	}
	if plan.WantAuthnRequestsSigned.IsNull() || plan.WantAuthnRequestsSigned.IsUnknown() {
		plan.WantAuthnRequestsSigned = state.WantAuthnRequestsSigned
	}
	if plan.WantAssertionsSigned.IsNull() || plan.WantAssertionsSigned.IsUnknown() {
		plan.WantAssertionsSigned = state.WantAssertionsSigned
	}
	if plan.ClientSecret.IsNull() || plan.ClientSecret.IsUnknown() {
		plan.ClientSecret = state.ClientSecret
	}
	if plan.IdpMetadataURL.IsNull() || plan.IdpMetadataURL.IsUnknown() {
		plan.IdpMetadataURL = state.IdpMetadataURL
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	provider, err := identityProviderModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth identity provider configuration", err.Error())
		return
	}
	var secret *string
	if !plan.ClientSecret.IsNull() && !plan.ClientSecret.IsUnknown() && plan.ClientSecret.ValueString() != "" {
		v := plan.ClientSecret.ValueString()
		secret = &v
	}
	updated, err := r.client.UpdateIdentityProvider(ctx, krn, provider, secret)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth identity provider failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := identityProviderModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth identity provider response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *identityProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state identityProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteIdentityProvider(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth identity provider failed", err.Error())
	}
}

func (r *identityProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
