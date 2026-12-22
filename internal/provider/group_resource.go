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
	_ resource.Resource                = (*groupResource)(nil)
	_ resource.ResourceWithConfigure   = (*groupResource)(nil)
	_ resource.ResourceWithImportState = (*groupResource)(nil)
)

type groupResource struct {
	client *apiclient.Client
}

func newGroupResource() resource.Resource {
	return &groupResource{}
}

type groupResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	RealmKRN    types.String `tfsdk:"realm_krn"`
	Name        types.String `tfsdk:"name"`
	Path        types.String `tfsdk:"path"`
	ParentKRN   types.String `tfsdk:"parent_krn"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Labels      types.List   `tfsdk:"labels"`
	Metadata    types.Map    `tfsdk:"metadata"`
}

func (r *groupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group"
}

func (r *groupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a hierarchical realm user group.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical group KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the group.",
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
				Description: "Parent group KRN; omit for a root group.",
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

func (r *groupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func groupModelToAPI(ctx context.Context, model groupResourceModel) (apiclient.RealmUserGroup, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.RealmUserGroup{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.RealmUserGroup{}, diagsError(diags)
	}
	return apiclient.RealmUserGroup{
		KRN:         valueString(model.KRN),
		RealmKRN:    valueString(model.RealmKRN),
		Name:        valueString(model.Name),
		Path:        valueString(model.Path),
		ParentKRN:   valueString(model.ParentKRN),
		Title:       valueString(model.Title),
		Description: valueString(model.Description),
		Labels:      labels,
		Metadata:    metadata,
	}, nil
}

func groupModelFromAPI(ctx context.Context, group *apiclient.RealmUserGroup, prior *groupResourceModel) (groupResourceModel, error) {
	labels, diags := stringListToTF(ctx, group.Labels)
	if diags.HasError() {
		return groupResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, group.Metadata)
	if diags.HasError() {
		return groupResourceModel{}, diagsError(diags)
	}
	model := groupResourceModel{
		KRN:         stringValueOrNull(group.KRN),
		RealmKRN:    stringValueOrNull(group.RealmKRN),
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
		if (model.RealmKRN.IsNull() || model.RealmKRN.ValueString() == "") && !prior.RealmKRN.IsNull() {
			model.RealmKRN = prior.RealmKRN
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

func (r *groupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	group, err := groupModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group configuration", err.Error())
		return
	}
	created, err := r.client.CreateRealmUserGroup(ctx, group)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth group failed", err.Error())
		return
	}
	state, err := groupModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *groupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing group KRN", "The group state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetRealmUserGroup(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth group failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := groupModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *groupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	group, err := groupModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group configuration", err.Error())
		return
	}
	updated, err := r.client.UpdateRealmUserGroup(ctx, krn, group)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth group failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := groupModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth group response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *groupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteRealmUserGroup(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth group failed", err.Error())
	}
}

func (r *groupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
