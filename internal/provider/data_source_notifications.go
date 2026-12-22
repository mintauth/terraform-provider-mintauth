package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var (
	_ datasource.DataSource              = (*emailAccountDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*emailAccountDataSource)(nil)
)

type emailAccountDataSource struct {
	client *apiclient.Client
}

func newEmailAccountDataSource() datasource.DataSource { return &emailAccountDataSource{} }

type emailAccountDataSourceModel struct {
	RealmKRN       types.String `tfsdk:"realm_krn"`
	Name           types.String `tfsdk:"name"`
	Host           types.String `tfsdk:"host"`
	Port           types.Int64  `tfsdk:"port"`
	Username       types.String `tfsdk:"username"`
	FromEmail      types.String `tfsdk:"from_email"`
	FromName       types.String `tfsdk:"from_name"`
	TLSMode        types.String `tfsdk:"tls_mode"`
	SkipCertVerify types.Bool   `tfsdk:"skip_cert_verify"`
	Enabled        types.Bool   `tfsdk:"enabled"`
}

func (d *emailAccountDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_account"
}

func (d *emailAccountDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a realm SMTP email account by realm_krn and name.",
		Attributes: map[string]dsschema.Attribute{
			"realm_krn":        dsStringRequired("Realm KRN."),
			"name":             dsStringRequired("Account name."),
			"host":             dsStringComputed("SMTP host."),
			"port":             dsInt64Computed("SMTP port."),
			"username":         dsStringComputed("SMTP username."),
			"from_email":       dsStringComputed("From email address."),
			"from_name":        dsStringComputed("From display name."),
			"tls_mode":         dsStringComputed("TLS mode."),
			"skip_cert_verify": dsBoolComputed("Whether certificate verification is skipped."),
			"enabled":          dsBoolComputed("Whether the account is enabled."),
		},
	}
}

func (d *emailAccountDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *emailAccountDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config emailAccountDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	realmKRN := valueString(config.RealmKRN)
	name := valueString(config.Name)
	accounts, err := d.client.ListEmailAccounts(ctx, realmKRN)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth email account failed", dsReadError(err))
		return
	}
	for i := range accounts {
		if accounts[i].Name == name {
			state := emailAccountDataSourceModel{
				RealmKRN:       config.RealmKRN,
				Name:           types.StringValue(accounts[i].Name),
				Host:           stringValueOrNull(accounts[i].Host),
				Port:           types.Int64Value(accounts[i].Port),
				Username:       stringValueOrNull(accounts[i].Username),
				FromEmail:      stringValueOrNull(accounts[i].FromEmail),
				FromName:       stringValueOrNull(accounts[i].FromName),
				TLSMode:        stringValueOrNull(accounts[i].TLSMode),
				SkipCertVerify: types.BoolValue(accounts[i].SkipCertVerify),
				Enabled:        types.BoolValue(accounts[i].Enabled),
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.Diagnostics.AddError("Email account not found", "No email account named "+name+" exists in the realm.")
}

var (
	_ datasource.DataSource              = (*notificationTemplateDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*notificationTemplateDataSource)(nil)
)

type notificationTemplateDataSource struct {
	client *apiclient.Client
}

func newNotificationTemplateDataSource() datasource.DataSource {
	return &notificationTemplateDataSource{}
}

func (d *notificationTemplateDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_template"
}

func (d *notificationTemplateDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Look up a realm notification template by realm_krn, name, channel, and language.",
		Attributes: map[string]dsschema.Attribute{
			"realm_krn":    dsStringRequired("Realm KRN."),
			"name":         dsStringRequired("Template name."),
			"channel":      dsStringInput("Template channel (email or webhook; defaults to email)."),
			"language":     dsStringInput("Template language (defaults to en)."),
			"description":  dsStringComputed("Template description."),
			"tags":         dsListStringComputed("Template tags."),
			"active":       dsBoolComputed("Whether the version is active."),
			"subject":      dsStringComputed("Email subject template."),
			"body_html":    dsStringComputed("HTML body."),
			"body_text":    dsStringComputed("Plain-text body or webhook payload."),
			"schema":       dsStringComputed("Template variable schema JSON."),
			"preview_data": dsStringComputed("Preview data JSON."),
			"version":      dsInt64Computed("Template version."),
		},
	}
}

func (d *notificationTemplateDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *notificationTemplateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config notificationTemplateDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	channel := valueString(config.Channel)
	if channel == "" {
		channel = "email"
	}
	language := valueString(config.Language)
	if language == "" {
		language = "en"
	}
	remote, err := d.client.GetTemplate(ctx, valueString(config.RealmKRN), valueString(config.Name), channel, language)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth notification template failed", dsReadError(err))
		return
	}
	tags, diags := stringListToTF(ctx, remote.Tags)
	if diags.HasError() {
		resp.Diagnostics.AddError("Decode Mintauth notification template failed", diagsError(diags).Error())
		return
	}
	state := notificationTemplateDataSourceModel{
		RealmKRN:    config.RealmKRN,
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
	if state.Name.IsNull() || state.Name.ValueString() == "" {
		state.Name = config.Name
	}
	if state.Channel.IsNull() || state.Channel.ValueString() == "" {
		state.Channel = types.StringValue(channel)
	}
	if state.Language.IsNull() || state.Language.ValueString() == "" {
		state.Language = types.StringValue(language)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

type notificationTemplateDataSourceModel struct {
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

var (
	_ datasource.DataSource              = (*notificationWebhookDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*notificationWebhookDataSource)(nil)
)

type notificationWebhookDataSource struct {
	client *apiclient.Client
}

func newNotificationWebhookDataSource() datasource.DataSource {
	return &notificationWebhookDataSource{}
}

func (d *notificationWebhookDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_webhook"
}

func (d *notificationWebhookDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Read a realm's notification webhook target.",
		Attributes: map[string]dsschema.Attribute{
			"realm_krn": dsStringRequired("Realm KRN."),
			"url":       dsStringComputed("Webhook URL."),
			"method":    dsStringComputed("HTTP method."),
			"headers":   dsMapStringComputed("HTTP headers."),
			"query":     dsMapStringComputed("Query parameters."),
			"enabled":   dsBoolComputed("Whether the webhook channel is enabled."),
		},
	}
}

func (d *notificationWebhookDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *notificationWebhookDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config notificationWebhookResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	realmKRN := valueString(config.RealmKRN)
	remote, err := d.client.GetWebhookConfig(ctx, realmKRN)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth notification webhook failed", dsReadError(err))
		return
	}
	state, err := webhookModelFromAPI(ctx, remote, &config)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth notification webhook failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*notificationDeliveryDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*notificationDeliveryDataSource)(nil)
)

type notificationDeliveryDataSource struct {
	client *apiclient.Client
}

func newNotificationDeliveryDataSource() datasource.DataSource {
	return &notificationDeliveryDataSource{}
}

func (d *notificationDeliveryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_delivery"
}

func (d *notificationDeliveryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Read a realm's notification delivery-method settings.",
		Attributes: map[string]dsschema.Attribute{
			"realm_krn":         dsStringRequired("Realm KRN."),
			"driver":            dsStringComputed("Notification delivery driver."),
			"language":          dsStringComputed("Default template language."),
			"default_channel":   dsStringComputed("Default notification channel."),
			"default_account":   dsStringComputed("Default email account name."),
			"channels":          dsMapStringComputed("Per-purpose channel overrides."),
			"templates":         dsMapStringComputed("Per-purpose email template overrides."),
			"webhook_templates": dsMapStringComputed("Per-purpose webhook template overrides."),
		},
	}
}

func (d *notificationDeliveryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if c := configureDataSource(req, resp); c != nil {
		d.client = c
	}
}

func (d *notificationDeliveryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config notificationDeliveryResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	realmKRN := valueString(config.RealmKRN)
	settings, err := d.client.ListEntitySettings(ctx, realmKRN)
	if err != nil {
		resp.Diagnostics.AddError("Lookup Mintauth notification delivery settings failed", dsReadError(err))
		return
	}
	values := map[string]string{}
	for _, setting := range settings {
		values[setting.Key] = setting.Value
	}
	state, err := notificationDeliveryModelFromSettings(ctx, realmKRN, values)
	if err != nil {
		resp.Diagnostics.AddError("Decode Mintauth notification delivery settings failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
