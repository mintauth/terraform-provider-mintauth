package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ resource.Resource                = (*emailAccountResource)(nil)
	_ resource.ResourceWithConfigure   = (*emailAccountResource)(nil)
	_ resource.ResourceWithImportState = (*emailAccountResource)(nil)
)

type emailAccountResource struct {
	client *apiclient.Client
}

func newEmailAccountResource() resource.Resource {
	return &emailAccountResource{}
}

type emailAccountResourceModel struct {
	RealmKRN       types.String `tfsdk:"realm_krn"`
	Name           types.String `tfsdk:"name"`
	Host           types.String `tfsdk:"host"`
	Port           types.Int64  `tfsdk:"port"`
	Username       types.String `tfsdk:"username"`
	Password       types.String `tfsdk:"password"`
	FromEmail      types.String `tfsdk:"from_email"`
	FromName       types.String `tfsdk:"from_name"`
	TLSMode        types.String `tfsdk:"tls_mode"`
	SkipCertVerify types.Bool   `tfsdk:"skip_cert_verify"`
	Enabled        types.Bool   `tfsdk:"enabled"`
}

func (r *emailAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_account"
}

func (r *emailAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a realm-scoped outbound SMTP email account. Password is write-only at Citadel and stored in Terraform state when configured; treat state as secret. Import ID format: <realm_krn>|<name>.",
		Attributes: map[string]schema.Attribute{
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "SMTP account name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"host": schema.StringAttribute{
				Required:    true,
				Description: "SMTP host.",
			},
			"port": schema.Int64Attribute{
				Required:    true,
				Description: "SMTP port.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Description: "SMTP username.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "SMTP password; required on create, optional on rotate/update.",
			},
			"from_email": schema.StringAttribute{
				Required:    true,
				Description: "From email address.",
			},
			"from_name": schema.StringAttribute{
				Optional:    true,
				Description: "From display name.",
			},
			"tls_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "none, tls (STARTTLS), or ssl (direct TLS).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"skip_cert_verify": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Skip SMTP certificate verification (development only).",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable the account.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *emailAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func emailAccountFromAPI(account *apiclient.EmailAccount, prior *emailAccountResourceModel) emailAccountResourceModel {
	model := emailAccountResourceModel{
		RealmKRN:       types.StringNull(),
		Name:           types.StringNull(),
		Host:           stringValueOrNull(account.Host),
		Port:           types.Int64Value(account.Port),
		Username:       stringValueOrNull(account.Username),
		Password:       types.StringNull(),
		FromEmail:      stringValueOrNull(account.FromEmail),
		FromName:       stringValueOrNull(account.FromName),
		TLSMode:        stringValueOrNull(account.TLSMode),
		SkipCertVerify: types.BoolValue(account.SkipCertVerify),
		Enabled:        types.BoolValue(account.Enabled),
	}
	if account.Name != "" {
		model.Name = types.StringValue(account.Name)
	}
	if account.Port == 0 {
		model.Port = types.Int64Null()
	}
	if prior != nil {
		model.RealmKRN = prior.RealmKRN
		if model.Name.IsNull() || model.Name.ValueString() == "" {
			model.Name = prior.Name
		}
		model.Password = prior.Password
	}
	return model
}

func (r *emailAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan emailAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	password := valueString(plan.Password)
	if password == "" {
		resp.Diagnostics.AddError("Missing email account password", "password is required when creating an email account.")
		return
	}
	write := apiclient.EmailAccountWrite{
		RealmKRN:       valueString(plan.RealmKRN),
		Name:           valueString(plan.Name),
		Host:           ptrString(plan.Host),
		Port:           ptrInt64(plan.Port),
		Username:       ptrString(plan.Username),
		Password:       &password,
		FromEmail:      ptrString(plan.FromEmail),
		FromName:       ptrString(plan.FromName),
		TLSMode:        ptrString(plan.TLSMode),
		SkipCertVerify: ptrBool(plan.SkipCertVerify),
		Enabled:        ptrBool(plan.Enabled),
	}
	created, err := r.client.CreateEmailAccount(ctx, write)
	if err != nil {
		resp.Diagnostics.AddError("Create Mintauth email account failed", err.Error())
		return
	}
	state := emailAccountFromAPI(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *emailAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state emailAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	realmKRN := valueString(state.RealmKRN)
	name := valueString(state.Name)
	if realmKRN == "" || name == "" {
		resp.Diagnostics.AddError("Missing email account identity", "The email account state needs realm_krn and name; re-import the resource.")
		return
	}
	accounts, err := r.client.ListEmailAccounts(ctx, realmKRN)
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth email accounts failed", err.Error())
		return
	}
	for i := range accounts {
		if accounts[i].Name == name {
			next := emailAccountFromAPI(&accounts[i], &state)
			resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *emailAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan emailAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state emailAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.TLSMode.IsNull() || plan.TLSMode.IsUnknown() {
		plan.TLSMode = state.TLSMode
	}
	if plan.SkipCertVerify.IsNull() || plan.SkipCertVerify.IsUnknown() {
		plan.SkipCertVerify = state.SkipCertVerify
	}
	if plan.Enabled.IsNull() || plan.Enabled.IsUnknown() {
		plan.Enabled = state.Enabled
	}
	var password *string
	if !plan.Password.IsNull() && !plan.Password.IsUnknown() && plan.Password.ValueString() != "" &&
		plan.Password.ValueString() != valueString(state.Password) {
		v := plan.Password.ValueString()
		password = &v
	}
	write := apiclient.EmailAccountWrite{
		RealmKRN:       valueString(plan.RealmKRN),
		Name:           valueString(plan.Name),
		Host:           ptrString(plan.Host),
		Port:           ptrInt64(plan.Port),
		Username:       ptrString(plan.Username),
		Password:       password,
		FromEmail:      ptrString(plan.FromEmail),
		FromName:       ptrString(plan.FromName),
		TLSMode:        ptrString(plan.TLSMode),
		SkipCertVerify: ptrBool(plan.SkipCertVerify),
		Enabled:        ptrBool(plan.Enabled),
	}
	updated, err := r.client.UpdateEmailAccount(ctx, valueString(plan.RealmKRN), valueString(plan.Name), write)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth email account failed", err.Error())
		return
	}
	next := emailAccountFromAPI(updated, &plan)
	if password == nil {
		next.Password = state.Password
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *emailAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state emailAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteEmailAccount(ctx, valueString(state.RealmKRN), valueString(state.Name)); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth email account failed", err.Error())
	}
}

func (r *emailAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid email account import ID", fmt.Sprintf("expected <realm_krn>|<name>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("realm_krn"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[1])...)
}
