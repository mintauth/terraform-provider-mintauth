package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ resource.Resource                = (*credentialResource)(nil)
	_ resource.ResourceWithConfigure   = (*credentialResource)(nil)
	_ resource.ResourceWithImportState = (*credentialResource)(nil)
)

type credentialResource struct {
	client *apiclient.Client
}

func newCredentialResource() resource.Resource {
	return &credentialResource{}
}

type credentialResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	UserKRN     types.String `tfsdk:"user_krn"`
	Type        types.String `tfsdk:"type"`
	Value       types.String `tfsdk:"value"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
}

func (r *credentialResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_credential"
}

func (r *credentialResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a user credential (password, TOTP, device, fingerprint, passkey, or recovery code). The value attribute is sensitive and retained in Terraform state for the configured value; treat the state file as secret.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical credential KRN.",
			},
			"user_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the user that owns the credential.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Credential type: password, totp, device, fingerprint, passkey, or recovery_code.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Credential value (plaintext only on write). Required when creating or rotating. Passwords are breach-checked and hashed by Citadel; they are never returned by the API.",
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Description: "Optional credential label.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Optional credential description.",
			},
		},
	}
}

func (r *credentialResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func credentialModelFromAPI(cred *apiclient.Credential, prior *credentialResourceModel) credentialResourceModel {
	model := credentialResourceModel{
		KRN:         stringValueOrNull(cred.KRN),
		UserKRN:     stringValueOrNull(cred.UserKRN),
		Type:        stringValueOrNull(credentialTypeFromAPI(cred.Type)),
		Value:       types.StringNull(),
		Title:       stringValueOrNull(cred.Title),
		Description: stringValueOrNull(cred.Description),
	}
	if prior != nil {
		if model.KRN.IsNull() || model.KRN.ValueString() == "" {
			model.KRN = prior.KRN
		}
		if model.UserKRN.IsNull() || model.UserKRN.ValueString() == "" {
			model.UserKRN = prior.UserKRN
		}
		if model.Type.IsNull() || model.Type.ValueString() == "" {
			model.Type = prior.Type
		}
		// Password values are never returned; for other types the API returns
		// the stored value, but preserve the configured value in state so the
		// sensitive input does not churn.
		model.Value = prior.Value
	}
	return model
}

func (r *credentialResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan credentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := valueString(plan.Value)
	if value == "" {
		resp.Diagnostics.AddError("Missing credential value", "value is required when creating a credential.")
		return
	}
	apiType, err := credentialTypeToAPI(valueString(plan.Type))
	if err != nil {
		resp.Diagnostics.AddError("Invalid credential type", err.Error())
		return
	}
	created, err := r.client.SetCredential(ctx, valueString(plan.UserKRN), apiclient.Credential{
		Type:        apiType,
		Value:       value,
		Title:       valueString(plan.Title),
		Description: valueString(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Set Mintauth credential failed", err.Error())
		return
	}
	state := credentialModelFromAPI(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *credentialResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state credentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing credential KRN", "The credential state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetCredential(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth credential failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next := credentialModelFromAPI(remote, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *credentialResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan credentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state credentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := valueString(plan.Value)
	if value == "" {
		value = valueString(state.Value)
	}
	apiType, err := credentialTypeToAPI(valueString(plan.Type))
	if err != nil {
		resp.Diagnostics.AddError("Invalid credential type", err.Error())
		return
	}
	updated, err := r.client.SetCredential(ctx, valueString(plan.UserKRN), apiclient.Credential{
		Type:        apiType,
		Value:       value,
		Title:       valueString(plan.Title),
		Description: valueString(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth credential failed", err.Error())
		return
	}
	next := credentialModelFromAPI(updated, &plan)
	// Keep the configured sensitive value available for future plans.
	next.Value = plan.Value
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *credentialResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state credentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteCredential(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth credential failed", err.Error())
	}
}

func (r *credentialResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
