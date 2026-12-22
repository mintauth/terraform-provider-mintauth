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
	_ resource.Resource                = (*permissionResource)(nil)
	_ resource.ResourceWithConfigure   = (*permissionResource)(nil)
	_ resource.ResourceWithImportState = (*permissionResource)(nil)
)

type permissionResource struct {
	client *apiclient.Client
}

func newPermissionResource() resource.Resource {
	return &permissionResource{}
}

type permissionResourceModel struct {
	ObjectKRN  types.String `tfsdk:"object_krn"`
	Relation   types.String `tfsdk:"relation"`
	SubjectKRN types.String `tfsdk:"subject_krn"`
}

func (r *permissionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_permission"
}

func (r *permissionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a permission grant (relation on an object for a subject) in Citadel. Destroying the resource revokes the grant. Import ID format: <object_krn>|<relation>|<subject_krn>.",
		Attributes: map[string]schema.Attribute{
			"object_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the object the permission applies to, e.g. a realm, tenant, user, client, or group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"relation": schema.StringAttribute{
				Required:    true,
				Description: "Granted relation or permission name, e.g. read, write, or write_permissions.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subject_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the subject receiving the permission (user, client, or group).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *permissionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *permissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan permissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.GrantAccess(ctx, valueString(plan.ObjectKRN), valueString(plan.Relation), []string{valueString(plan.SubjectKRN)}); err != nil {
		resp.Diagnostics.AddError("Grant Mintauth permission failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *permissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state permissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	objectKRN := valueString(state.ObjectKRN)
	relation := valueString(state.Relation)
	subjectKRN := valueString(state.SubjectKRN)
	grants, err := r.client.ListAccessGrants(ctx, objectKRN)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth permissions failed", err.Error())
		return
	}
	for _, grant := range grants {
		if grant.Deleted {
			continue
		}
		if grant.ObjectKRN == objectKRN && grant.Relation == relation && grant.SubjectKRN == subjectKRN {
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *permissionResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
	// All attributes require replacement, so Update is never called.
}

func (r *permissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state permissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.RevokeAccess(ctx, valueString(state.ObjectKRN), valueString(state.Relation), []string{valueString(state.SubjectKRN)}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Revoke Mintauth permission failed", err.Error())
	}
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 3)
	if len(parts) != 3 {
		resp.Diagnostics.AddError("Invalid permission import ID", fmt.Sprintf("expected <object_krn>|<relation>|<subject_krn>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("object_krn"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("relation"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subject_krn"), parts[2])...)
}
