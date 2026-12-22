package provider

import (
	"bytes"
	"context"
	"encoding/json"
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
	_ resource.Resource                = (*notificationTemplateResource)(nil)
	_ resource.ResourceWithConfigure   = (*notificationTemplateResource)(nil)
	_ resource.ResourceWithImportState = (*notificationTemplateResource)(nil)
)

type notificationTemplateResource struct {
	client *apiclient.Client
}

func newNotificationTemplateResource() resource.Resource {
	return &notificationTemplateResource{}
}

type notificationTemplateResourceModel struct {
	RealmKRN    types.String `tfsdk:"realm_krn"`
	Name        types.String `tfsdk:"name"`
	Channel     types.String `tfsdk:"channel"`
	Language    types.String `tfsdk:"language"`
	Description types.String `tfsdk:"description"`
	Tags        types.List   `tfsdk:"tags"`
	Active      types.Bool   `tfsdk:"active"`
	Subject     types.String `tfsdk:"subject"`
	BodyHTML    types.String `tfsdk:"body_html"`
	BodyText    types.String `tfsdk:"body_text"`
	Schema      types.String `tfsdk:"schema"`
	PreviewData types.String `tfsdk:"preview_data"`
	Version     types.Int64  `tfsdk:"version"`
}

func (r *notificationTemplateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_template"
}

func (r *notificationTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a realm-owned notification template. Updates publish a new version. Import ID format: <realm_krn>|<name>|<channel>|<language>.",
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
				Description: "Template name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"channel": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Template channel: email (default) or webhook.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"language": schema.StringAttribute{
				Required:    true,
				Description: "Template language tag, e.g. en.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Template description.",
			},
			"tags": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Template tags.",
			},
			"active": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the uploaded version is active.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"subject": schema.StringAttribute{
				Optional:    true,
				Description: "Email subject template.",
			},
			"body_html": schema.StringAttribute{
				Optional:    true,
				Description: "HTML body template.",
			},
			"body_text": schema.StringAttribute{
				Optional:    true,
				Description: "Plain-text body template (or webhook payload).",
			},
			"schema": schema.StringAttribute{
				Optional:    true,
				Description: "JSON object string describing the template variable schema.",
			},
			"preview_data": schema.StringAttribute{
				Optional:    true,
				Description: "JSON object string of sample preview data.",
			},
			"version": schema.Int64Attribute{
				Computed:    true,
				Description: "Active template version.",
			},
		},
	}
}

func (r *notificationTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func rawJSONFromTF(value types.String) (json.RawMessage, error) {
	if value.IsNull() || value.IsUnknown() || strings.TrimSpace(value.ValueString()) == "" {
		return nil, nil
	}
	raw := []byte(value.ValueString())
	if !json.Valid(raw) {
		return nil, fmt.Errorf("value is not valid JSON")
	}
	return json.RawMessage(raw), nil
}

func tfStringFromRawJSON(raw json.RawMessage) types.String {
	if len(raw) == 0 || string(raw) == "null" {
		return types.StringNull()
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return types.StringValue(string(raw))
	}
	return types.StringValue(compact.String())
}

func templateModelFromAPI(ctx context.Context, remote *apiclient.TemplateDefinition, prior *notificationTemplateResourceModel) (notificationTemplateResourceModel, error) {
	tags, diags := stringListToTF(ctx, remote.Tags)
	if diags.HasError() {
		return notificationTemplateResourceModel{}, diagsError(diags)
	}
	model := notificationTemplateResourceModel{
		RealmKRN:    types.StringNull(),
		Name:        stringValueOrNull(remote.Name),
		Channel:     stringValueOrNull(remote.Channel),
		Language:    stringValueOrNull(remote.Language),
		Description: stringValueOrNull(remote.Description),
		Tags:        tags,
		Active:      types.BoolValue(remote.Active),
		Subject:     stringValueOrNull(remote.Subject),
		BodyHTML:    stringValueOrNull(remote.BodyHTML),
		BodyText:    stringValueOrNull(remote.BodyText),
		Schema:      tfStringFromRawJSON(remote.Schema),
		PreviewData: tfStringFromRawJSON(remote.PreviewData),
		Version:     types.Int64Value(remote.Version),
	}
	if remote.Version == 0 {
		model.Version = types.Int64Null()
	}
	if prior != nil {
		model.RealmKRN = prior.RealmKRN
		if model.Name.IsNull() || model.Name.ValueString() == "" {
			model.Name = prior.Name
		}
		if model.Channel.IsNull() || model.Channel.ValueString() == "" {
			model.Channel = prior.Channel
		}
		if model.Language.IsNull() || model.Language.ValueString() == "" {
			model.Language = prior.Language
		}
	}
	return model, nil
}

func (r *notificationTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	channel := valueString(plan.Channel)
	if channel == "" {
		channel = "email"
		plan.Channel = types.StringValue(channel)
	}
	schemaRaw, err := rawJSONFromTF(plan.Schema)
	if err != nil {
		resp.Diagnostics.AddError("Invalid template schema JSON", err.Error())
		return
	}
	previewRaw, err := rawJSONFromTF(plan.PreviewData)
	if err != nil {
		resp.Diagnostics.AddError("Invalid preview_data JSON", err.Error())
		return
	}
	tags, diags := stringListFromTF(ctx, plan.Tags)
	if diags.HasError() {
		resp.Diagnostics.AddError("Invalid template tags", diagsError(diags).Error())
		return
	}
	includeActive := !plan.Active.IsNull() && !plan.Active.IsUnknown()
	uploaded, err := r.client.UploadTemplateForRealm(ctx, valueString(plan.RealmKRN), apiclient.TemplateDefinition{
		Name:        valueString(plan.Name),
		Channel:     channel,
		Language:    valueString(plan.Language),
		Description: valueString(plan.Description),
		Tags:        tags,
		Subject:     valueString(plan.Subject),
		BodyHTML:    valueString(plan.BodyHTML),
		BodyText:    valueString(plan.BodyText),
		Schema:      schemaRaw,
		PreviewData: previewRaw,
		Active:      valueBool(plan.Active),
	}, includeActive)
	if err != nil {
		resp.Diagnostics.AddError("Upload Mintauth notification template failed", err.Error())
		return
	}
	next := plan
	if uploaded.Version != 0 {
		next.Version = types.Int64Value(uploaded.Version)
	}
	next.Channel = types.StringValue(channel)
	next.Active = types.BoolValue(uploaded.Active)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *notificationTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.GetTemplate(ctx, valueString(state.RealmKRN), valueString(state.Name), valueString(state.Channel), valueString(state.Language))
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth notification template failed", err.Error())
		return
	}
	next, err := templateModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth notification template failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *notificationTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan notificationTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state notificationTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Channel.IsNull() || plan.Channel.IsUnknown() {
		plan.Channel = state.Channel
	}
	if plan.Active.IsNull() || plan.Active.IsUnknown() {
		plan.Active = state.Active
	}
	schemaRaw, err := rawJSONFromTF(plan.Schema)
	if err != nil {
		resp.Diagnostics.AddError("Invalid template schema JSON", err.Error())
		return
	}
	previewRaw, err := rawJSONFromTF(plan.PreviewData)
	if err != nil {
		resp.Diagnostics.AddError("Invalid preview_data JSON", err.Error())
		return
	}
	tags, diags := stringListFromTF(ctx, plan.Tags)
	if diags.HasError() {
		resp.Diagnostics.AddError("Invalid template tags", diagsError(diags).Error())
		return
	}
	includeActive := !plan.Active.IsNull() && !plan.Active.IsUnknown()
	uploaded, err := r.client.UploadTemplateForRealm(ctx, valueString(plan.RealmKRN), apiclient.TemplateDefinition{
		Name:        valueString(plan.Name),
		Channel:     valueString(plan.Channel),
		Language:    valueString(plan.Language),
		Description: valueString(plan.Description),
		Tags:        tags,
		Subject:     valueString(plan.Subject),
		BodyHTML:    valueString(plan.BodyHTML),
		BodyText:    valueString(plan.BodyText),
		Schema:      schemaRaw,
		PreviewData: previewRaw,
		Active:      valueBool(plan.Active),
	}, includeActive)
	if err != nil {
		resp.Diagnostics.AddError("Update Mintauth notification template failed", err.Error())
		return
	}
	next := plan
	if uploaded.Version != 0 {
		next.Version = types.Int64Value(uploaded.Version)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *notificationTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteTemplate(ctx, valueString(state.RealmKRN), valueString(state.Name), valueString(state.Channel), valueString(state.Language)); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete Mintauth notification template failed", err.Error())
	}
}

func (r *notificationTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 4)
	if len(parts) != 4 {
		resp.Diagnostics.AddError("Invalid notification template import ID", fmt.Sprintf("expected <realm_krn>|<name>|<channel>|<language>, got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("realm_krn"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("channel"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("language"), parts[3])...)
}
