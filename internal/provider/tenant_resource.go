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
	_ resource.Resource                = (*tenantResource)(nil)
	_ resource.ResourceWithConfigure   = (*tenantResource)(nil)
	_ resource.ResourceWithImportState = (*tenantResource)(nil)
)

type tenantResource struct {
	client *apiclient.Client
}

func newTenantResource() resource.Resource {
	return &tenantResource{}
}

type tenantResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	RealmKRN    types.String `tfsdk:"realm_krn"`
	Name        types.String `tfsdk:"name"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Labels      types.List   `tfsdk:"labels"`
	Metadata    types.Map    `tfsdk:"metadata"`
}

func (r *tenantResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (r *tenantResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a tenant (organization/workspace) within a Citadel realm.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical tenant KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the tenant.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Tenant name (unique within the realm).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Description: "Tenant title.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Tenant description.",
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Tenant labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Tenant metadata.",
			},
		},
	}
}

func (r *tenantResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func tenantModelToAPI(ctx context.Context, model tenantResourceModel) (apiclient.Tenant, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.Tenant{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.Tenant{}, diagsError(diags)
	}
	return apiclient.Tenant{
		KRN:         valueString(model.KRN),
		RealmKRN:    valueString(model.RealmKRN),
		Name:        valueString(model.Name),
		Title:       valueString(model.Title),
		Description: valueString(model.Description),
		Labels:      labels,
		Metadata:    metadata,
	}, nil
}

func tenantModelFromAPI(ctx context.Context, tenant *apiclient.Tenant, prior *tenantResourceModel) (tenantResourceModel, error) {
	labels, diags := stringListToTF(ctx, tenant.Labels)
	if diags.HasError() {
		return tenantResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, tenant.Metadata)
	if diags.HasError() {
		return tenantResourceModel{}, diagsError(diags)
	}
	model := tenantResourceModel{
		KRN:         stringValueOrNull(tenant.KRN),
		RealmKRN:    stringValueOrNull(tenant.RealmKRN),
		Name:        stringValueOrNull(tenant.Name),
		Title:       stringValueOrNull(tenant.Title),
		Description: stringValueOrNull(tenant.Description),
		Labels:      labels,
		Metadata:    metadata,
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
	}
	return model, nil
}

func (r *tenantResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tenantResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tenant, err := tenantModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant configuration", err.Error())
		return
	}
	created, err := r.client.CreateTenant(ctx, tenant)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth tenant failed", err.Error())
		return
	}
	state, err := tenantModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *tenantResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tenantResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing tenant KRN", "The tenant state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetTenant(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth tenant failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := tenantModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *tenantResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tenantResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state tenantResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	existing, err := r.client.GetTenant(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Read Mintauth tenant before update failed", err.Error())
		return
	}
	tenant, err := tenantModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant configuration", err.Error())
		return
	}
	tenant.Claims = existing.Claims
	updated, err := r.client.UpdateTenant(ctx, krn, tenant)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth tenant failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := tenantModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *tenantResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state tenantResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteTenant(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth tenant failed", err.Error())
	}
}

func (r *tenantResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
