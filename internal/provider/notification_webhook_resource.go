package provider

import (
	"context"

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
	_ resource.Resource                = (*notificationWebhookResource)(nil)
	_ resource.ResourceWithConfigure   = (*notificationWebhookResource)(nil)
	_ resource.ResourceWithImportState = (*notificationWebhookResource)(nil)
)

type notificationWebhookResource struct {
	client *apiclient.Client
}

func newNotificationWebhookResource() resource.Resource {
	return &notificationWebhookResource{}
}

type notificationWebhookResourceModel struct {
	RealmKRN types.String `tfsdk:"realm_krn"`
	URL      types.String `tfsdk:"url"`
	Method   types.String `tfsdk:"method"`
	Headers  types.Map    `tfsdk:"headers"`
	Query    types.Map    `tfsdk:"query"`
	Enabled  types.Bool   `tfsdk:"enabled"`
}

func (r *notificationWebhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_webhook"
}

func (r *notificationWebhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a realm's outbound notification webhook target. Import ID is the realm KRN.",
		Attributes: map[string]schema.Attribute{
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"url": schema.StringAttribute{
				Required:    true,
				Description: "Outbound webhook URL.",
			},
			"method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "HTTP method; defaults to POST.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"headers": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Additional HTTP headers.",
			},
			"query": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Query parameters.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable the webhook channel.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *notificationWebhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func webhookModelToAPI(ctx context.Context, model notificationWebhookResourceModel) (apiclient.WebhookConfig, error) {
	headers, diags := stringMapFromTF(ctx, model.Headers)
	if diags.HasError() {
		return apiclient.WebhookConfig{}, diagsError(diags)
	}
	query, diags := stringMapFromTF(ctx, model.Query)
	if diags.HasError() {
		return apiclient.WebhookConfig{}, diagsError(diags)
	}
	return apiclient.WebhookConfig{
		URL:     valueString(model.URL),
		Method:  valueString(model.Method),
		Headers: headers,
		Query:   query,
		Enabled: valueBool(model.Enabled),
	}, nil
}

func webhookModelFromAPI(ctx context.Context, config *apiclient.WebhookConfig, prior *notificationWebhookResourceModel) (notificationWebhookResourceModel, error) {
	headers, diags := stringMapToTF(ctx, config.Headers)
	if diags.HasError() {
		return notificationWebhookResourceModel{}, diagsError(diags)
	}
	query, diags := stringMapToTF(ctx, config.Query)
	if diags.HasError() {
		return notificationWebhookResourceModel{}, diagsError(diags)
	}
	model := notificationWebhookResourceModel{
		RealmKRN: types.StringNull(),
		URL:      stringValueOrNull(config.URL),
		Method:   stringValueOrNull(config.Method),
		Headers:  headers,
		Query:    query,
		Enabled:  types.BoolValue(config.Enabled),
	}
	if prior != nil {
		model.RealmKRN = prior.RealmKRN
	}
	return model, nil
}

func (r *notificationWebhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationWebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Method.IsNull() || plan.Method.IsUnknown() || plan.Method.ValueString() == "" {
		plan.Method = types.StringValue("POST")
	}
	if plan.Enabled.IsNull() || plan.Enabled.IsUnknown() {
		plan.Enabled = types.BoolValue(true)
	}
	config, err := webhookModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth webhook configuration", err.Error())
		return
	}
	if err = r.client.SetWebhookConfig(ctx, valueString(plan.RealmKRN), config); err != nil {
		resp.Diagnostics.AddError("Set Mintauth webhook failed", err.Error())
		return
	}
	state := plan
	state.Enabled = types.BoolValue(config.Enabled)
	state.Method = types.StringValue(config.Method)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *notificationWebhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationWebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.GetWebhookConfig(ctx, valueString(state.RealmKRN))
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth webhook failed", err.Error())
		return
	}
	if remote.URL == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	next, err := webhookModelFromAPI(ctx, remote, &state)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth webhook failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *notificationWebhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan notificationWebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state notificationWebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Method.IsNull() || plan.Method.IsUnknown() {
		plan.Method = state.Method
	}
	if plan.Enabled.IsNull() || plan.Enabled.IsUnknown() {
		plan.Enabled = state.Enabled
	}
	config, err := webhookModelToAPI(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth webhook configuration", err.Error())
		return
	}
	if err = r.client.SetWebhookConfig(ctx, valueString(plan.RealmKRN), config); err != nil {
		resp.Diagnostics.AddError("Update Mintauth webhook failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *notificationWebhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationWebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// There is no delete RPC; clearing the URL and disabling the target removes
	// its active configuration.
	if err := r.client.SetWebhookConfig(ctx, valueString(state.RealmKRN), apiclient.WebhookConfig{Enabled: false}); err != nil && !apiclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Clear Mintauth webhook failed", err.Error())
	}
}

func (r *notificationWebhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("realm_krn"), req, resp)
}
