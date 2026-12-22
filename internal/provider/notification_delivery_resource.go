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

const (
	settingEmailDriver             = "email.driver"
	settingEmailLanguage           = "email.language"
	settingEmailChannel            = "email.notification.channel"
	settingEmailAccount            = "email.notification.account"
	settingEmailTemplatePrefix     = "email.notification.template."
	settingEmailChannelPrefix      = "email.notification.channel."
	settingEmailWebhookTemplatePre = "email.notification.webhook.template."
)

var (
	_ resource.Resource                = (*notificationDeliveryResource)(nil)
	_ resource.ResourceWithConfigure   = (*notificationDeliveryResource)(nil)
	_ resource.ResourceWithImportState = (*notificationDeliveryResource)(nil)
)

type notificationDeliveryResource struct {
	client *apiclient.Client
}

func newNotificationDeliveryResource() resource.Resource {
	return &notificationDeliveryResource{}
}

type notificationDeliveryResourceModel struct {
	RealmKRN         types.String `tfsdk:"realm_krn"`
	Driver           types.String `tfsdk:"driver"`
	Language         types.String `tfsdk:"language"`
	DefaultChannel   types.String `tfsdk:"default_channel"`
	DefaultAccount   types.String `tfsdk:"default_account"`
	Channels         types.Map    `tfsdk:"channels"`
	Templates        types.Map    `tfsdk:"templates"`
	WebhookTemplates types.Map    `tfsdk:"webhook_templates"`
}

func (r *notificationDeliveryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_delivery"
}

func (r *notificationDeliveryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a realm's notification delivery-method settings: default driver/language/channel/account and per-purpose channel/template overrides (password_reset, email_otp, magic_link, email_test). Import ID is the realm KRN.",
		Attributes: map[string]schema.Attribute{
			"realm_krn": schema.StringAttribute{
				Required:    true,
				Description: "KRN of the realm.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"driver": schema.StringAttribute{
				Optional:    true,
				Description: "Delivery driver: notification (default) or logging (development only).",
			},
			"language": schema.StringAttribute{
				Optional:    true,
				Description: "Default template language, e.g. en.",
			},
			"default_channel": schema.StringAttribute{
				Optional:    true,
				Description: "Default channel: email (default) or webhook.",
			},
			"default_account": schema.StringAttribute{
				Optional:    true,
				Description: "Default email account name; empty uses the notification service default.",
			},
			"channels": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Per-purpose channel overrides keyed by purpose (password_reset, email_otp, magic_link, email_test).",
			},
			"templates": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Per-purpose email template overrides keyed by purpose.",
			},
			"webhook_templates": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Per-purpose webhook payload template overrides keyed by purpose.",
			},
		},
	}
}

func (r *notificationDeliveryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func notificationDeliverySettingsDesired(ctx context.Context, model notificationDeliveryResourceModel) (map[string]string, error) {
	desired := map[string]string{}
	setIfValue := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() {
			desired[key] = value.ValueString()
		}
	}
	setIfValue(settingEmailDriver, model.Driver)
	setIfValue(settingEmailLanguage, model.Language)
	setIfValue(settingEmailChannel, model.DefaultChannel)
	setIfValue(settingEmailAccount, model.DefaultAccount)

	channels, diags := stringMapFromTF(ctx, model.Channels)
	if diags.HasError() {
		return nil, diagsError(diags)
	}
	for purpose, channel := range channels {
		desired[settingEmailChannelPrefix+purpose] = channel
	}
	templates, diags := stringMapFromTF(ctx, model.Templates)
	if diags.HasError() {
		return nil, diagsError(diags)
	}
	for purpose, template := range templates {
		desired[settingEmailTemplatePrefix+purpose] = template
	}
	webhookTemplates, diags := stringMapFromTF(ctx, model.WebhookTemplates)
	if diags.HasError() {
		return nil, diagsError(diags)
	}
	for purpose, template := range webhookTemplates {
		desired[settingEmailWebhookTemplatePre+purpose] = template
	}
	return desired, nil
}

func notificationDeliverySettingsManaged(key string) bool {
	switch key {
	case settingEmailDriver, settingEmailLanguage, settingEmailChannel, settingEmailAccount:
		return true
	}
	return hasPrefix(key, settingEmailTemplatePrefix) ||
		hasPrefix(key, settingEmailChannelPrefix) ||
		hasPrefix(key, settingEmailWebhookTemplatePre)
}

func hasPrefix(value, prefix string) bool {
	return len(value) >= len(prefix) && value[:len(prefix)] == prefix
}

func notificationDeliveryModelFromSettings(ctx context.Context, realmKRN string, values map[string]string) (notificationDeliveryResourceModel, error) {
	channels := map[string]string{}
	templates := map[string]string{}
	webhookTemplates := map[string]string{}
	for key, value := range values {
		if !notificationDeliverySettingsManaged(key) {
			continue
		}
		switch {
		case key == settingEmailDriver, key == settingEmailLanguage, key == settingEmailChannel, key == settingEmailAccount:
		case hasPrefix(key, settingEmailChannelPrefix):
			channels[key[len(settingEmailChannelPrefix):]] = value
		case hasPrefix(key, settingEmailTemplatePrefix):
			templates[key[len(settingEmailTemplatePrefix):]] = value
		case hasPrefix(key, settingEmailWebhookTemplatePre):
			webhookTemplates[key[len(settingEmailWebhookTemplatePre):]] = value
		}
	}
	var channelsMap map[string]string
	if len(channels) > 0 {
		channelsMap = channels
	}
	var templatesMap map[string]string
	if len(templates) > 0 {
		templatesMap = templates
	}
	var webhookMap map[string]string
	if len(webhookTemplates) > 0 {
		webhookMap = webhookTemplates
	}
	channelsTF, diags := stringMapToTF(ctx, channelsMap)
	if diags.HasError() {
		return notificationDeliveryResourceModel{}, diagsError(diags)
	}
	templatesTF, diags := stringMapToTF(ctx, templatesMap)
	if diags.HasError() {
		return notificationDeliveryResourceModel{}, diagsError(diags)
	}
	webhookTF, diags := stringMapToTF(ctx, webhookMap)
	if diags.HasError() {
		return notificationDeliveryResourceModel{}, diagsError(diags)
	}
	return notificationDeliveryResourceModel{
		RealmKRN:         types.StringValue(realmKRN),
		Driver:           stringValueOrNull(values[settingEmailDriver]),
		Language:         stringValueOrNull(values[settingEmailLanguage]),
		DefaultChannel:   stringValueOrNull(values[settingEmailChannel]),
		DefaultAccount:   stringValueOrNull(values[settingEmailAccount]),
		Channels:         channelsTF,
		Templates:        templatesTF,
		WebhookTemplates: webhookTF,
	}, nil
}

func (r *notificationDeliveryResource) save(ctx context.Context, model notificationDeliveryResourceModel) error {
	realmKRN := valueString(model.RealmKRN)
	existing, err := r.client.ListEntitySettings(ctx, realmKRN)
	if err != nil {
		return err
	}
	existingManaged := map[string]string{}
	for _, setting := range existing {
		if notificationDeliverySettingsManaged(setting.Key) {
			existingManaged[setting.Key] = setting.Value
		}
	}
	desired, err := notificationDeliverySettingsDesired(ctx, model)
	if err != nil {
		return err
	}
	upserts := map[string]string{}
	for key, value := range desired {
		if current, ok := existingManaged[key]; !ok || current != value {
			upserts[key] = value
		}
	}
	if len(upserts) > 0 {
		if err = r.client.UpsertEntitySettings(ctx, realmKRN, upserts); err != nil {
			return err
		}
	}
	for key := range existingManaged {
		if _, keep := desired[key]; !keep {
			if err = r.client.DeleteEntitySetting(ctx, realmKRN, key); err != nil && !apiclient.IsNotFound(err) {
				return err
			}
		}
	}
	return nil
}

func (r *notificationDeliveryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationDeliveryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.save(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Save Mintauth notification delivery settings failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *notificationDeliveryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationDeliveryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings, err := r.client.ListEntitySettings(ctx, valueString(state.RealmKRN))
	if err != nil {
		if apiclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Mintauth notification delivery settings failed", err.Error())
		return
	}
	values := map[string]string{}
	for _, setting := range settings {
		values[setting.Key] = setting.Value
	}
	next, err := notificationDeliveryModelFromSettings(ctx, valueString(state.RealmKRN), values)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth notification delivery settings failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *notificationDeliveryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan notificationDeliveryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.save(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Update Mintauth notification delivery settings failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *notificationDeliveryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationDeliveryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings, err := r.client.ListEntitySettings(ctx, valueString(state.RealmKRN))
	if err != nil {
		if apiclient.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Read Mintauth notification delivery settings failed", err.Error())
		return
	}
	for _, setting := range settings {
		if notificationDeliverySettingsManaged(setting.Key) {
			if err = r.client.DeleteEntitySetting(ctx, valueString(state.RealmKRN), setting.Key); err != nil && !apiclient.IsNotFound(err) {
				resp.Diagnostics.AddError("Delete Mintauth notification delivery setting failed", err.Error())
				return
			}
		}
	}
}

func (r *notificationDeliveryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("realm_krn"), req, resp)
}
