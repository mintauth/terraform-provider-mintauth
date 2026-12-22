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
	_ resource.Resource                = (*tenantGroupResource)(nil)
	_ resource.ResourceWithConfigure   = (*tenantGroupResource)(nil)
	_ resource.ResourceWithImportState = (*tenantGroupResource)(nil)
)

type tenantGroupResource struct {
	client *apiclient.Client
}

func newTenantGroupResource() resource.Resource {
	return &tenantGroupResource{}
}

type tenantGroupResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	TenantKRN   types.String `tfsdk:"tenant_krn"`
	Name        types.String `tfsdk:"name"`
	Path        types.String `tfsdk:"path"`
	ParentKRN   types.String `tfsdk:"parent_krn"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Labels      types.List   `tfsdk:"labels"`
	Metadata    types.Map    `tfsdk:"metadata"`
}

func (r *tenantGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant_group"
}

func (r *tenantGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a hierarchical user group inside a tenant (Citadel TenantUserGroup).",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical tenant group KRN.",
			},
			"tenant_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the tenant that owns the group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Group name/path label ([A-Za-z0-9_]+).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"path": schema.StringAttribute{
				Computed:    true,
				Description: "Full group path.",
			},
			"parent_krn": schema.StringAttribute{
				Optional:    true,
				Description: "Parent tenant group KRN; omit for a root group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Description: "Group title.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Group description.",
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Group labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Group metadata.",
			},
		},
	}
}

func (r *tenantGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func tenantGroupModelToAPI(ctx context.Context, model tenantGroupResourceModel) (apiclient.TenantUserGroup, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.TenantUserGroup{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.TenantUserGroup{}, diagsError(diags)
	}
	return apiclient.TenantUserGroup{
		KRN:         valueString(model.KRN),
		TenantKRN:   valueString(model.TenantKRN),
		Name:        valueString(model.Name),
		Path:        valueString(model.Path),
		ParentKRN:   valueString(model.ParentKRN),
		Title:       valueString(model.Title),
		Description: valueString(model.Description),
		Labels:      labels,
		Metadata:    metadata,
	}, nil
}

func tenantGroupModelFromAPI(ctx context.Context, group *apiclient.TenantUserGroup, prior *tenantGroupResourceModel) (tenantGroupResourceModel, error) {
	labels, diags := stringListToTF(ctx, group.Labels)
	if diags.HasError() {
		return tenantGroupResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, group.Metadata)
	if diags.HasError() {
		return tenantGroupResourceModel{}, diagsError(diags)
	}
	model := tenantGroupResourceModel{
		KRN:         stringValueOrNull(group.KRN),
		TenantKRN:   stringValueOrNull(group.TenantKRN),
		Name:        stringValueOrNull(group.Name),
		Path:        stringValueOrNull(group.Path),
		ParentKRN:   stringValueOrNull(group.ParentKRN),
		Title:       stringValueOrNull(group.Title),
		Description: stringValueOrNull(group.Description),
		Labels:      labels,
		Metadata:    metadata,
	}
	if prior != nil {
		if (model.KRN.IsNull() || model.KRN.ValueString() == "") && !prior.KRN.IsNull() {
			model.KRN = prior.KRN
		}
		if (model.TenantKRN.IsNull() || model.TenantKRN.ValueString() == "") && !prior.TenantKRN.IsNull() {
			model.TenantKRN = prior.TenantKRN
		}
		if (model.Name.IsNull() || model.Name.ValueString() == "") && !prior.Name.IsNull() {
			model.Name = prior.Name
		}
		if model.ParentKRN.IsNull() && !prior.ParentKRN.IsNull() {
			model.ParentKRN = prior.ParentKRN
		}
	}
	return model, nil
}

func (r *tenantGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tenantGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	group, err := tenantGroupModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant group configuration", err.Error())
		return
	}
	created, err := r.client.CreateTenantUserGroup(ctx, group)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth tenant group failed", err.Error())
		return
	}
	state, err := tenantGroupModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *tenantGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tenantGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing tenant group KRN", "The tenant group state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetTenantUserGroup(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth tenant group failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := tenantGroupModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *tenantGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tenantGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state tenantGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	group, err := tenantGroupModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant group configuration", err.Error())
		return
	}
	updated, err := r.client.UpdateTenantUserGroup(ctx, krn, group)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth tenant group failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := tenantGroupModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth tenant group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *tenantGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state tenantGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteTenantUserGroup(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth tenant group failed", err.Error())
	}
}

func (r *tenantGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
