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
	_ resource.Resource                = (*tenantMemberResource)(nil)
	_ resource.ResourceWithConfigure   = (*tenantMemberResource)(nil)
	_ resource.ResourceWithImportState = (*tenantMemberResource)(nil)
)

type tenantMemberResource struct {
	client *apiclient.Client
}

func newTenantMemberResource() resource.Resource {
	return &tenantMemberResource{}
}

type tenantMemberResourceModel struct {
	TenantKRN      types.String `tfsdk:"tenant_krn"`
	UserKRN        types.String `tfsdk:"user_krn"`
	MembershipType types.String `tfsdk:"membership_type"`
	Labels         types.List   `tfsdk:"labels"`
	Metadata       types.Map    `tfsdk:"metadata"`
}

func (r *tenantMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant_member"
}

func (r *tenantMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a user membership in a tenant. Import ID format: <tenant_krn>|<user_krn>|<membership_type>.",
		Attributes: map[string]schema.Attribute{
			"tenant_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the tenant.",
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
				Description: "Membership type; one membership per (tenant, user, type).",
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

func (r *tenantMemberResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *tenantMemberResource) memberInput(ctx context.Context, model tenantMemberResourceModel) (apiclient.TenantMemberInput, error) {
	labels, diags := stringListFromTF(ctx, model.Labels)
	if diags.HasError() {
		return apiclient.TenantMemberInput{}, diagsError(diags)
	}
	metadata, diags := stringMapFromTF(ctx, model.Metadata)
	if diags.HasError() {
		return apiclient.TenantMemberInput{}, diagsError(diags)
	}
	return apiclient.TenantMemberInput{
		UserKRN:        valueString(model.UserKRN),
		MembershipType: valueString(model.MembershipType),
		Labels:         labels,
		Metadata:       metadata,
	}, nil
}

func (r *tenantMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tenantMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input, err := r.memberInput(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant member configuration", err.Error())
		return
	}
	added, err := r.client.AddTenantMembers(ctx, valueString(plan.TenantKRN), []apiclient.TenantMemberInput{input})
	if err != nil {
		resp.Diagnostics.AddError("Add Mintauth tenant member failed", err.Error())
		return
	}
	state := plan
	if len(added) > 0 {
		labels, diags := stringListToTF(ctx, added[0].Labels)
		if diags.HasError() {
			resp.Diagnostics.AddError("Decode Mintauth tenant member response failed", diagsError(diags).Error())
			return
		}
		metadata, diags := stringMapToTF(ctx, added[0].Metadata)
		if diags.HasError() {
			resp.Diagnostics.AddError("Decode Mintauth tenant member response failed", diagsError(diags).Error())
			return
		}
		state.Labels = labels
		state.Metadata = metadata
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *tenantMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tenantMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	members, err := r.client.ListTenantMembers(ctx, valueString(state.TenantKRN))
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth tenant members failed", err.Error())
		return
	}
	for _, member := range members {
		if member.UserKRN == valueString(state.UserKRN) && member.MembershipType == valueString(state.MembershipType) {
			labels, diags := stringListToTF(ctx, member.Labels)
			if diags.HasError() {
				resp.Diagnostics.AddError("Decode Mintauth tenant member failed", diagsError(diags).Error())
				return
			}
			metadata, diags := stringMapToTF(ctx, member.Metadata)
			if diags.HasError() {
				resp.Diagnostics.AddError("Decode Mintauth tenant member failed", diagsError(diags).Error())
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

func (r *tenantMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tenantMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state tenantMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tenantKRN := valueString(state.TenantKRN)
	oldInput, err := r.memberInput(ctx, state)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant member state", err.Error())
		return
	}
	if err := r.client.RemoveTenantMembers(ctx, tenantKRN, []apiclient.TenantMemberInput{{
		UserKRN:        oldInput.UserKRN,
		MembershipType: oldInput.MembershipType,
	}}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Remove old Mintauth tenant member failed", err.Error())
		return
	}
	newInput, err := r.memberInput(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant member configuration", err.Error())
		return
	}
	if _, err = r.client.AddTenantMembers(ctx, tenantKRN, []apiclient.TenantMemberInput{newInput}); err != nil {
		resp.Diagnostics.AddError("Add updated Mintauth tenant member failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *tenantMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state tenantMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input, err := r.memberInput(ctx, state)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth tenant member state", err.Error())
		return
	}
	if err := r.client.RemoveTenantMembers(ctx, valueString(state.TenantKRN), []apiclient.TenantMemberInput{{
		UserKRN:        input.UserKRN,
		MembershipType: input.MembershipType,
	}}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth tenant member failed", err.Error())
	}
}

func (r *tenantMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 3)
	if len(parts) != 3 {
		resp.Diagnostics.AddError("Invalid tenant member import ID", fmt.Sprintf("expected <tenant_krn>|<user_krn>|<membership_type>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("tenant_krn"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_krn"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("membership_type"), parts[2])...)
}
