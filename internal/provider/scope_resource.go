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
	_ resource.Resource                = (*scopeResource)(nil)
	_ resource.ResourceWithConfigure   = (*scopeResource)(nil)
	_ resource.ResourceWithImportState = (*scopeResource)(nil)
)

type scopeResource struct {
	client *apiclient.Client
}

func newScopeResource() resource.Resource {
	return &scopeResource{}
}

type scopeResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	RealmKRN    types.String `tfsdk:"realm_krn"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (r *scopeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scope"
}

func (r *scopeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an OAuth scope in a Citadel realm's scope catalog.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical scope KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the scope.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "OAuth scope token.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Scope description.",
			},
		},
	}
}

func (r *scopeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func scopeModelToAPI(model scopeResourceModel) apiclient.Scope {
	return apiclient.Scope{
		KRN:         valueString(model.KRN),
		RealmKRN:    valueString(model.RealmKRN),
		Name:        valueString(model.Name),
		Description: valueString(model.Description),
	}
}

func scopeModelFromAPI(scope *apiclient.Scope, prior *scopeResourceModel) scopeResourceModel {
	model := scopeResourceModel{
		KRN:         types.StringValue(scope.KRN),
		RealmKRN:    types.StringValue(scope.RealmKRN),
		Name:        types.StringValue(scope.Name),
		Description: stringValueOrNull(scope.Description),
	}
	if (model.KRN.IsNull() || model.KRN.ValueString() == "") && prior != nil {
		model.KRN = prior.KRN
	}
	if (model.RealmKRN.IsNull() || model.RealmKRN.ValueString() == "") && prior != nil {
		model.RealmKRN = prior.RealmKRN
	}
	return model
}

func (r *scopeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scopeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateScope(ctx, valueString(plan.RealmKRN), scopeModelToAPI(plan))
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth scope failed", err.Error())
		return
	}
	state := scopeModelFromAPI(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scopeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scopeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing scope KRN", "The scope state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetScope(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth scope failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next := scopeModelFromAPI(remote, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *scopeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scopeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state scopeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	scope := scopeModelToAPI(plan)
	updated, err := r.client.UpdateScope(ctx, krn, scope)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth scope failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next := scopeModelFromAPI(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *scopeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scopeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteScope(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth scope failed", err.Error())
	}
}

func (r *scopeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
