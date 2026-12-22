package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ resource.Resource                = (*groupMemberResource)(nil)
	_ resource.ResourceWithConfigure   = (*groupMemberResource)(nil)
	_ resource.ResourceWithImportState = (*groupMemberResource)(nil)
)

type groupMemberResource struct {
	client *apiclient.Client
}

func newGroupMemberResource() resource.Resource {
	return &groupMemberResource{}
}

type groupMemberResourceModel struct {
	GroupKRN       types.String `tfsdk:"group_krn"`
	UserKRN        types.String `tfsdk:"user_krn"`
	MembershipType types.String `tfsdk:"membership_type"`
	Labels         types.List   `tfsdk:"labels"`
	Metadata       types.Map    `tfsdk:"metadata"`
}

func (r *groupMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group_member"
}

func (r *groupMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a user membership in a realm user group. Import ID format: <group_krn>|<user_krn>|<membership_type>.",
		Attributes: map[string]schema.Attribute{
			"group_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm user group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"user_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"membership_type": schema.StringAttribute{
				Required:    true,
				Description: "Membership type; one membership per (group, user, type).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"labels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Membership labels.",
			},
			"metadata": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Membership metadata.",
			},
		},
	}
}

func (r *groupMemberResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *groupMemberResource) memberInput(ctx context.Context, model groupMemberResourceModel) (apiclient.RealmUserGroupMemberInput, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.RealmUserGroupMemberInput{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.RealmUserGroupMemberInput{}, diagsError(diags)
	}
	return apiclient.RealmUserGroupMemberInput{
		UserKRN:        valueString(model.UserKRN),
		MembershipType: valueString(model.MembershipType),
		Labels:         labels,
		Metadata:       metadata,
	}, nil
}

func (r *groupMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input, err := r.memberInput(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group member configuration", err.Error())
		return
	}
	added, err := r.client.AddRealmUserGroupMembers(ctx, valueString(plan.GroupKRN), []apiclient.RealmUserGroupMemberInput{input})
	if err != nil {
		resp.Diagnostics.AddError("Add Mintauth group member failed", err.Error())
		return
	}
	state := plan
	if len(added) > 0 {
		labels, diags := stringListToTF(ctx, added[0].Labels)
		if diags.HasError() {
			resp.Diagnostics.AddError("Decode Mintauth group member response failed", diagsError(diags).Error())
			return
		}
		metadata, diags := stringMapToTF(ctx, added[0].Metadata)
		if diags.HasError() {
			resp.Diagnostics.AddError("Decode Mintauth group member response failed", diagsError(diags).Error())
			return
		}
		state.Labels = labels
		state.Metadata = metadata
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *groupMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state groupMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	members, err := r.client.ListRealmUserGroupMembers(ctx, valueString(state.GroupKRN))
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth group members failed", err.Error())
		return
	}
	for _, member := range members {
		if member.UserKRN == valueString(state.UserKRN) && member.MembershipType == valueString(state.MembershipType) {
			labels, diags := stringListToTF(ctx, member.Labels)
			if diags.HasError() {
				resp.Diagnostics.AddError("Decode Mintauth group member failed", diagsError(diags).Error())
				return
			}
			metadata, diags := stringMapToTF(ctx, member.Metadata)
			if diags.HasError() {
				resp.Diagnostics.AddError("Decode Mintauth group member failed", diagsError(diags).Error())
				return
			}
			state.Labels = labels
			state.Metadata = metadata
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *groupMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan groupMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state groupMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	groupKRN := valueString(state.GroupKRN)
	oldInput, err := r.memberInput(ctx, state)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group member state", err.Error())
		return
	}
	if err := r.client.RemoveRealmUserGroupMembers(ctx, groupKRN, []apiclient.RealmUserGroupMemberInput{{
		UserKRN:        oldInput.UserKRN,
		MembershipType: oldInput.MembershipType,
	}}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Remove old Mintauth group member failed", err.Error())
		return
	}
	newInput, err := r.memberInput(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group member configuration", err.Error())
		return
	}
	if _, err = r.client.AddRealmUserGroupMembers(ctx, groupKRN, []apiclient.RealmUserGroupMemberInput{newInput}); err != nil {
		resp.Diagnostics.AddError("Add updated Mintauth group member failed", err.Error())
		return
	}
	next := plan
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *groupMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state groupMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input, err := r.memberInput(ctx, state)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth group member state", err.Error())
		return
	}
	if err := r.client.RemoveRealmUserGroupMembers(ctx, valueString(state.GroupKRN), []apiclient.RealmUserGroupMemberInput{{
		UserKRN:        input.UserKRN,
		MembershipType: input.MembershipType,
	}}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth group member failed", err.Error())
	}
}

func (r *groupMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 3)
	if len(parts) != 3 {
		resp.Diagnostics.AddError("Invalid group member import ID", fmt.Sprintf("expected <group_krn>|<user_krn>|<membership_type>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_krn"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_krn"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("membership_type"), parts[2])...)
}
