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
	_ resource.Resource                = (*userResource)(nil)
	_ resource.ResourceWithConfigure   = (*userResource)(nil)
	_ resource.ResourceWithImportState = (*userResource)(nil)
)

type userResource struct {
	client *apiclient.Client
}

func newUserResource() resource.Resource {
	return &userResource{}
}

type userResourceModel struct {
	KRN         types.String `tfsdk:"krn"`
	RealmKRN    types.String `tfsdk:"realm_krn"`
	Username    types.String `tfsdk:"username"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Labels      types.List   `tfsdk:"labels"`
	Metadata    types.Map    `tfsdk:"metadata"`
}

func (r *userResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *userResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a user in a Citadel realm. Credentials are managed separately.",
		Attributes: map[string]schema.Attribute{
			"krn": schema.StringAttribute{
				Computed:    true,
				Description: "Canonical user KRN.",
			},
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm that owns the user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "Unique username within the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Description: "User title.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "User description.",
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "User labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "User metadata.",
			},
		},
	}
}

func (r *userResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func userModelToAPI(ctx context.Context, model userResourceModel) (apiclient.User, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.User{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.User{}, diagsError(diags)
	}
	return apiclient.User{
		KRN:         valueString(model.KRN),
		RealmKRN:    valueString(model.RealmKRN),
		Username:    valueString(model.Username),
		Title:       valueString(model.Title),
		Description: valueString(model.Description),
		Labels:      labels,
		Metadata:    metadata,
	}, nil
}

func userModelFromAPI(ctx context.Context, user *apiclient.User, prior *userResourceModel) (userResourceModel, error) {
	labels, diags := stringListToTF(ctx, user.Labels)
	if diags.HasError() {
		return userResourceModel{}, diagsError(diags)
	}
	metadata, diags := stringMapToTF(ctx, user.Metadata)
	if diags.HasError() {
		return userResourceModel{}, diagsError(diags)
	}
	model := userResourceModel{
		KRN:         stringValueOrNull(user.KRN),
		RealmKRN:    stringValueOrNull(user.RealmKRN),
		Username:    stringValueOrNull(user.Username),
		Title:       stringValueOrNull(user.Title),
		Description: stringValueOrNull(user.Description),
		Labels:      labels,
		Metadata:    metadata,
	}
	if (model.KRN.IsNull() || model.KRN.ValueString() == "") && prior != nil {
		model.KRN = prior.KRN
	}
	if (model.RealmKRN.IsNull() || model.RealmKRN.ValueString() == "") && prior != nil {
		model.RealmKRN = prior.RealmKRN
	}
	if (model.Username.IsNull() || model.Username.ValueString() == "") && prior != nil {
		model.Username = prior.Username
	}
	return model, nil
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	user, err := userModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth user configuration", err.Error())
		return
	}
	created, err := r.client.CreateUser(ctx, user)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth user failed", err.Error())
		return
	}
	state, err := userModelFromAPI(ctx, created, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth user response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		resp.Diagnostics.AddError("Missing user KRN", "The user state has no KRN; re-import the resource.")
		return
	}
	remote, err := r.client.GetUser(ctx, krn)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth user failed", err.Error())
		return
	}
	if remote.KRN == "" {
		remote.KRN = krn
	}
	next, err := userModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth user response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		krn = valueString(plan.KRN)
	}
	existing, err := r.client.GetUser(ctx, krn)
	if err != nil {
		resp.Diagnostics.AddError("Read Mintauth user before update failed", err.Error())
		return
	}
	user, err := userModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth user configuration", err.Error())
		return
	}
	user.Claims = existing.Claims
	updated, err := r.client.UpdateUser(ctx, krn, user)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth user failed", err.Error())
		return
	}
	if updated.KRN == "" {
		updated.KRN = krn
	}
	next, err := userModelFromAPI(ctx, updated, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth user response failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	krn := valueString(state.KRN)
	if krn == "" {
		return
	}
	if err := r.client.DeleteUser(ctx, krn); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth user failed", err.Error())
	}
}

func (r *userResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("krn"), req, resp)
}
