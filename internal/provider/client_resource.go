package provider

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ resource.Resource                = (*clientResource)(nil)
	_ resource.ResourceWithConfigure   = (*clientResource)(nil)
	_ resource.ResourceWithImportState = (*clientResource)(nil)
)

type clientResource struct {
	client *apiclient.Client
}

func newClientResource() resource.Resource {
	return &clientResource{}
}

type clientResourceModel struct {
	KRN                              types.String `tfsdk:"krn"`
	RealmKRN                         types.String `tfsdk:"realm_krn"`
	ClientID                         types.String `tfsdk:"client_id"`
	Name                             types.String `tfsdk:"name"`
	Title                            types.String `tfsdk:"title"`
	Description                      types.String `tfsdk:"description"`
	Labels                           types.List   `tfsdk:"labels"`
	Metadata                         types.Map    `tfsdk:"metadata"`
	RedirectURIs                     types.List   `tfsdk:"redirect_uris"`
	GrantTypes                       types.List   `tfsdk:"grant_types"`
	ResponseTypes                    types.List   `tfsdk:"response_types"`
	TokenEndpointAuthMethod          types.String `tfsdk:"token_endpoint_auth_method"`
	PKCERequired                     types.Bool   `tfsdk:"pkce_required"`
	RestrictLogin                    types.Bool   `tfsdk:"restrict_login"`
	AllowedScopes                    types.List   `tfsdk:"allowed_scopes"`
	ConsentRequired                  types.Bool   `tfsdk:"consent_required"`
	PostLogoutRedirectURIs           types.List   `tfsdk:"post_logout_redirect_uris"`
	AllowedIPRanges                  types.List   `tfsdk:"allowed_ip_ranges"`
	AllowedCertThumbprints           types.List   `tfsdk:"allowed_cert_thumbprints"`
	CertAuthCAPEM                    types.String `tfsdk:"cert_auth_ca_pem"`
	CertAuthSubjectDN                types.String `tfsdk:"cert_auth_subject_dn"`
	AccessTokenTTLSeconds            types.Int64  `tfsdk:"access_token_ttl_seconds"`
	RefreshTokenTTLSeconds           types.Int64  `tfsdk:"refresh_token_ttl_seconds"`
	IDTokenTTLSeconds                types.Int64  `tfsdk:"id_token_ttl_seconds"`
	ClientAssertionJWKS              types.String `tfsdk:"client_assertion_jwks"`
	AllowedResources                 types.List   `tfsdk:"allowed_resources"`
	BackchannelLogoutURI             types.String `tfsdk:"backchannel_logout_uri"`
	BackchannelLogoutSessionRequired types.Bool   `tfsdk:"backchannel_logout_session_required"`
	AssignedScopes                   types.List   `tfsdk:"assigned_scopes"`
	ClientSecretSet                  types.Bool   `tfsdk:"client_secret_set"`
}

func (r *clientResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_client"
}

func (r *clientResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an OIDC client in a Citadel realm. Client secrets are not managed by this resource.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical client KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the client.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"client_id": schema.StringAttribute{
				Required:    true,
				Description: "OAuth client_id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Client display name. Defaults to client_id on create.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Description: "Client title.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Client description.",
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Client labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Client metadata.",
			},
			"redirect_uris": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed OAuth redirect URIs.",
			},
			"grant_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed OAuth grants, e.g. authorization_code, client_credentials, refresh_token, password, device_code, or token exchange URNs.",
			},
			"response_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed OAuth response types, e.g. code.",
			},
			"token_endpoint_auth_method": schema.StringAttribute{
				Optional:    true,
				Description: "Token endpoint auth method: none, client_secret_basic, client_secret_post, tls_client_auth, self_signed_tls_client_auth, or private_key_jwt.",
			},
			"pkce_required": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Force PKCE for the authorization code grant.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"restrict_login": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Restrict which users may authenticate through this client.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"allowed_scopes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Scopes this client may request. Empty means unrestricted (openid is always allowed).",
			},
			"consent_required": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Ask the user to consent to requested scopes; defaults to true on the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"post_logout_redirect_uris": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed post-logout redirect URIs.",
			},
			"allowed_ip_ranges": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Source IPs/CIDRs allowed to use this client.",
			},
			"allowed_cert_thumbprints": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed lowercase hex SHA-256 certificate thumbprints (RFC 8705).",
			},
			"cert_auth_ca_pem": schema.StringAttribute{
				Optional:    true,
				Description: "PEM CA bundle for tls_client_auth.",
			},
			"cert_auth_subject_dn": schema.StringAttribute{
				Optional:    true,
				Description: "Expected certificate subject DN.",
			},
			"access_token_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional access-token TTL override in seconds.",
			},
			"refresh_token_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional refresh-token TTL override in seconds.",
			},
			"id_token_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional ID-token TTL override in seconds.",
			},
			"client_assertion_jwks": schema.StringAttribute{
				Optional:    true,
				Description: "Client's public JWKS JSON for private_key_jwt.",
			},
			"allowed_resources": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Allowed RFC 8707 resource indicators.",
			},
			"backchannel_logout_uri": schema.StringAttribute{
				Optional:    true,
				Description: "OIDC Back-Channel Logout endpoint URI.",
			},
			"backchannel_logout_session_required": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Include sid in back-channel logout tokens.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"assigned_scopes": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Realm scope catalog names assigned to this client. Set [] explicitly to clear.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"client_secret_set": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the client has an active client secret. Secret values are never returned or managed.",
			},
		},
	}
}

func (r *clientResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func clientModelToAPI(ctx context.Context, model clientResourceModel) (apiclient.ClientModel, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	redirectURIs, diags := stringListFromTF(ctx, model.RedirectURIs)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	grantNames, diags := stringListFromTF(ctx, model.GrantTypes)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	grantTypes, err := grantsToAPI(grantNames)
	if err != nil {
		return apiclient.ClientModel{}, err
	}
	responseNames, diags := stringListFromTF(ctx, model.ResponseTypes)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	responseTypes, err := responseTypesToAPI(responseNames)
	if err != nil {
		return apiclient.ClientModel{}, err
	}
	allowedScopes, diags := stringListFromTF(ctx, model.AllowedScopes)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	postLogout, diags := stringListFromTF(ctx, model.PostLogoutRedirectURIs)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	allowedIPs, diags := stringListFromTF(ctx, model.AllowedIPRanges)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	thumbprints, diags := stringListFromTF(ctx, model.AllowedCertThumbprints)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	allowedResources, diags := stringListFromTF(ctx, model.AllowedResources)
	if diags.HasError() {
		return apiclient.ClientModel{}, diagsError(diags)
	}
	authMethod, err := authMethodToAPI(valueString(model.TokenEndpointAuthMethod))
	if err != nil {
		return apiclient.ClientModel{}, err
	}
	var consent *bool
	if !model.ConsentRequired.IsNull() && !model.ConsentRequired.IsUnknown() {
		v := model.ConsentRequired.ValueBool()
		consent = &v
	}
	client := apiclient.ClientModel{
		KRN:                              valueString(model.KRN),
		RealmKRN:                         valueString(model.RealmKRN),
		Name:                             valueString(model.Name),
		Title:                            valueString(model.Title),
		Description:                      valueString(model.Description),
		Labels:                           labels,
		Metadata:                         metadata,
		ClientID:                         valueString(model.ClientID),
		RedirectURIs:                     redirectURIs,
		GrantTypes:                       grantTypes,
		ResponseTypes:                    responseTypes,
		TokenEndpointAuthMethod:          authMethod,
		PKCERequired:                     valueBool(model.PKCERequired),
		RestrictLogin:                    valueBool(model.RestrictLogin),
		AllowedScopes:                    allowedScopes,
		ConsentRequired:                  consent,
		PostLogoutRedirectURIs:           postLogout,
		AllowedIPRanges:                  allowedIPs,
		AllowedCertThumbprints:           thumbprints,
		CertAuthCAPEM:                    valueString(model.CertAuthCAPEM),
		CertAuthSubjectDN:                valueString(model.CertAuthSubjectDN),
		AccessTokenTTLSeconds:            valueInt64Ptr(model.AccessTokenTTLSeconds),
		RefreshTokenTTLSeconds:           valueInt64Ptr(model.RefreshTokenTTLSeconds),
		IDTokenTTLSeconds:                valueInt64Ptr(model.IDTokenTTLSeconds),
		ClientAssertionJWKS:              valueString(model.ClientAssertionJWKS),
		AllowedResources:                 allowedResources,
		BackchannelLogoutURI:             valueString(model.BackchannelLogoutURI),
		BackchannelLogoutSessionRequired: valueBool(model.BackchannelLogoutSessionRequired),
	}
	return client, nil
}

func clientModelFromAPI(ctx context.Context, remote *apiclient.ClientModel, prior *clientResourceModel) (clientResourceModel, error) {
	labels, diags := stringListToTF(ctx, remote.Labels)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, remote.Metadata)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	redirectURIs, diags := stringListToTF(ctx, remote.RedirectURIs)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	grantTypes, diags := stringListToTF(ctx, grantsFromAPI(remote.GrantTypes))
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	responseTypes, diags := stringListToTF(ctx, responseTypesFromAPI(remote.ResponseTypes))
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	allowedScopes, diags := stringListToTF(ctx, remote.AllowedScopes)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	postLogout, diags := stringListToTF(ctx, remote.PostLogoutRedirectURIs)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	allowedIPs, diags := stringListToTF(ctx, remote.AllowedIPRanges)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	thumbprints, diags := stringListToTF(ctx, remote.AllowedCertThumbprints)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	allowedResources, diags := stringListToTF(ctx, remote.AllowedResources)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	assignedScopes, diags := stringListToTF(ctx, remote.AssignedScopes)
	if diags.HasError() {
		return clientResourceModel{}, diagsError(diags)
	}
	var consent types.Bool
	if remote.ConsentRequired == nil {
		consent = types.BoolNull()
	} else {
		consent = types.BoolValue(*remote.ConsentRequired)
	}
	model := clientResourceModel{
		KRN:                              stringValueOrNull(remote.KRN),
		RealmKRN:                         stringValueOrNull(remote.RealmKRN),
		ClientID:                         stringValueOrNull(remote.ClientID),
		Name:                             stringValueOrNull(remote.Name),
		Title:                            stringValueOrNull(remote.Title),
		Description:                      stringValueOrNull(remote.Description),
		Labels:                           labels,
		Metadata:                         metadata,
		RedirectURIs:                     redirectURIs,
		GrantTypes:                       grantTypes,
		ResponseTypes:                    responseTypes,
		TokenEndpointAuthMethod:          stringValueOrNull(authMethodFromAPI(remote.TokenEndpointAuthMethod)),
		PKCERequired:                     types.BoolValue(remote.PKCERequired),
		RestrictLogin:                    types.BoolValue(remote.RestrictLogin),
		AllowedScopes:                    allowedScopes,
		ConsentRequired:                  consent,
		PostLogoutRedirectURIs:           postLogout,
		AllowedIPRanges:                  allowedIPs,
		AllowedCertThumbprints:           thumbprints,
		CertAuthCAPEM:                    stringValueOrNull(remote.CertAuthCAPEM),
		CertAuthSubjectDN:                stringValueOrNull(remote.CertAuthSubjectDN),
		AccessTokenTTLSeconds:            int64ValueOrNull(remote.AccessTokenTTLSeconds),
		RefreshTokenTTLSeconds:           int64ValueOrNull(remote.RefreshTokenTTLSeconds),
		IDTokenTTLSeconds:                int64ValueOrNull(remote.IDTokenTTLSeconds),
		ClientAssertionJWKS:              stringValueOrNull(remote.ClientAssertionJWKS),
		AllowedResources:                 allowedResources,
		BackchannelLogoutURI:             stringValueOrNull(remote.BackchannelLogoutURI),
		BackchannelLogoutSessionRequired: types.BoolValue(remote.BackchannelLogoutSessionRequired),
		AssignedScopes:                   assignedScopes,
		ClientSecretSet:                  types.BoolValue(remote.ClientSecretSet),
	}
	if (model.KRN.IsNull() || model.KRN.ValueString() == "") && prior != nil {
		model.KRN = prior.KRN
	}
	if (model.RealmKRN.IsNull() || model.RealmKRN.ValueString() == "") && prior != nil {
		model.RealmKRN = prior.RealmKRN
	}
	if (model.ClientID.IsNull() || model.ClientID.ValueString() == "") && prior != nil {
		model.ClientID = prior.ClientID
	}
	if model.Name.IsNull() && prior != nil {
		model.Name = prior.Name
	}
	return model, nil
}

func int64ValueOrNull(value *int64) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*value)
}

func scopeKRNs(realmKRN string, names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		result = append(result, realmKRN+"/scopes/"+name)
	}
	return result
}

func (r *clientResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan clientResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Name.IsNull() || plan.Name.IsUnknown() || plan.Name.ValueString() == "" {
		plan.Name = plan.ClientID
	}
	client, err := clientModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth client configuration", err.Error())
		return
	}
	created, err := r.client.CreateClient(ctx, client)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth client failed", err.Error())
		return
	}
	if created.KRN == "" && created.ClientID != "" {
		created.KRN = valueString(plan.RealmKRN) + "/clients/" + created.ClientID
	}
	assignedNames, diags := stringListFromTF(ctx, plan.AssignedScopes)
	if diags.HasError() {
		resp.Diagnostics.AddError("Invalid assigned_scopes", diagsError(diags).Error())
		return
	}
	if !plan.AssignedScopes.IsNull() && !plan.AssignedScopes.IsUnknown() {
		if _, err = r.client.SetClientScopes(ctx, created.KRN, scopeKRNs(valueString(plan.RealmKRN), assignedNames)); err != nil {
			resp.Diagnostics.AddError("Assign Mintauth client scopes failed", err.Error())
			return
		}
	}
	remote, err := r.client.GetClient(ctx, created.KRN)
	if err != nil {
		remote = created
	}
	state, err := clientModelFromAPI(ctx, remote, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth client response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *clientResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state clientResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing client KRN", "The client state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetClient(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth client failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := clientModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth client response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *clientResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan clientResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state clientResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Optional+Computed attributes can be unknown or null in the plan when the
	// configuration omits them; preserve the prior state value for the update
	// payload instead of clearing it accidentally.
	if plan.Name.IsNull() || plan.Name.IsUnknown() {
		plan.Name = state.Name
	}
	if plan.PKCERequired.IsNull() || plan.PKCERequired.IsUnknown() {
		plan.PKCERequired = state.PKCERequired
	}
	if plan.RestrictLogin.IsNull() || plan.RestrictLogin.IsUnknown() {
		plan.RestrictLogin = state.RestrictLogin
	}
	if plan.ConsentRequired.IsNull() || plan.ConsentRequired.IsUnknown() {
		plan.ConsentRequired = state.ConsentRequired
	}
	if plan.BackchannelLogoutSessionRequired.IsNull() || plan.BackchannelLogoutSessionRequired.IsUnknown() {
		plan.BackchannelLogoutSessionRequired = state.BackchannelLogoutSessionRequired
	}
	if plan.AssignedScopes.IsNull() || plan.AssignedScopes.IsUnknown() {
		plan.AssignedScopes = state.AssignedScopes
	}

	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	existing, err := r.client.GetClient(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Read Mintauth client before update failed", err.Error())
		return
	}
	client, err := clientModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth client configuration", err.Error())
		return
	}
	client.ClaimMappers = existing.ClaimMappers
	updated, err := r.client.UpdateClient(ctx, krn, client)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth client failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}

	planAssigned, diags := stringListFromTF(ctx, plan.AssignedScopes)
	if diags.HasError() {
		resp.Diagnostics.AddError("Invalid assigned_scopes", diagsError(diags).Error())
		return
	}
	stateAssigned, diags := stringListFromTF(ctx, state.AssignedScopes)
	if diags.HasError() {
		resp.Diagnostics.AddError("Invalid assigned_scopes state", diagsError(diags).Error())
		return
	}
	if !slices.Equal(planAssigned, stateAssigned) {
		if _, err = r.client.SetClientScopes(ctx, krn, scopeKRNs(valueString(plan.RealmKRN), planAssigned)); err != nil {
			resp.Diagnostics.AddError("Assign Mintauth client scopes failed", err.Error())
			return
		}
	}

	remote, err := r.client.GetClient(ctx, krn)
	if err != nil {
		remote = updated
	}
	next, err := clientModelFromAPI(ctx, remote, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth client response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *clientResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state clientResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteClient(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth client failed", err.Error())
	}
}

func (r *clientResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
