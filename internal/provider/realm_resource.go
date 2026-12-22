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
	_ resource.Resource                = (*realmResource)(nil)
	_ resource.ResourceWithConfigure   = (*realmResource)(nil)
	_ resource.ResourceWithImportState = (*realmResource)(nil)
)

type realmResource struct {
	client *apiclient.Client
}

func newRealmResource() resource.Resource {
	return &realmResource{}
}

type realmResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	Name        types.String `tfsdk:"name"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Labels      types.List   `tfsdk:"labels"`
	Metadata    types.Map    `tfsdk:"metadata"`
	Partition   types.String `tfsdk:"partition"`
	Region      types.String `tfsdk:"region"`
	ParentKRN   types.String `tfsdk:"parent_krn"`
}

func (r *realmResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_realm"
}

func (r *realmResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Mintauth/Citadel realm.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical realm KRN.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "URL-safe realm slug.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable realm title.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Realm description.",
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Realm labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Realm metadata.",
			},
			"partition": schema.StringAttribute{
				Required:    true,
				Description: "Citadel partition for the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"region": schema.StringAttribute{
				Required:    true,
				Description: "Citadel region for the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"parent_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the parent realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *realmResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func realmModelToAPI(ctx context.Context, model realmResourceModel) (*apiclient.Realm, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return nil, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return nil, diagsError(diags)
	}
	return &apiclient.Realm{
		KRN:         valueString(model.KRN),
		Name:        valueString(model.Name),
		Title:       valueString(model.Title),
		Description: valueString(model.Description),
		Labels:      labels,
		Metadata:    metadata,
		Partition:   valueString(model.Partition),
		Region:      valueString(model.Region),
		ParentKRN:   valueString(model.ParentKRN),
	}, nil
}

func realmModelFromAPI(ctx context.Context, realm *apiclient.Realm, prior *realmResourceModel) (realmResourceModel, error) {
	labels, diags := stringListToTF(ctx, realm.Labels)
	if diags.HasError() {
		return realmResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, realm.Metadata)
	if diags.HasError() {
		return realmResourceModel{}, diagsError(diags)
	}
	model := realmResourceModel{
		KRN:         types.StringValue(realm.KRN),
		Name:        types.StringValue(realm.Name),
		Title:       types.StringValue(realm.Title),
		Description: stringValueOrNull(realm.Description),
		Labels:      labels,
		Metadata:    metadata,
		Partition:   types.StringValue(realm.Partition),
		Region:      types.StringValue(realm.Region),
		ParentKRN:   stringValueOrNull(realm.ParentKRN),
	}
	if model.KRN.IsNull() || model.KRN.ValueString() == "" {
		if prior != nil {
			model.KRN = prior.KRN
		}
	}
	if (model.ParentKRN.IsNull() || model.ParentKRN.ValueString() == "") && prior != nil {
		model.ParentKRN = prior.ParentKRN
	}
	return model, nil
}

func (r *realmResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan realmResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	realm, err := realmModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid realm configuration", err.Error())
		return
	}
	created, err := r.client.CreateRealm(ctx, *realm)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth realm failed", err.Error())
		return
	}
	state, err := realmModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth realm response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *realmResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state realmResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing realm KRN", "The realm state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetRealm(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth realm failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := realmModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth realm response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *realmResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan realmResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state realmResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	realm, err := realmModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid realm configuration", err.Error())
		return
	}
	updated, err := r.client.UpdateRealm(ctx, krn, *realm)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth realm failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := realmModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth realm response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *realmResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state realmResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteRealm(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth realm failed", err.Error())
	}
}

func (r *realmResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
