package provider

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

var _ provider.Provider = (*mintauthProvider)(nil)

type mintauthProvider struct {
	version string
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &mintauthProvider{version: version}
	}
}

type providerData struct {
	client *apiclient.Client
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Realm    types.String `tfsdk:"realm"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	ClientID types.String `tfsdk:"client_id"`
	CAPEM    types.String `tfsdk:"ca_pem"`
}

func (p *mintauthProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mintauth"
	resp.Version = p.version
}

func (p *mintauthProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Mintauth/Citadel resources through its /v1 management API.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Citadel base URL, e.g. https://api.mintauth.io. Defaults to MINTAUTH_ENDPOINT.",
			},
			"realm": schema.StringAttribute{
				Optional:    true,
				Description: "Realm used for username/password authentication. Defaults to MINTAUTH_REALM.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Description: "Administrator username used for the password grant. Defaults to MINTAUTH_USERNAME.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Administrator password. Prefer MINTAUTH_PASSWORD instead of putting it in configuration or state.",
			},
			"client_id": schema.StringAttribute{
				Optional:    true,
				Description: "OAuth client_id used for the password grant. Defaults to MINTAUTH_CLIENT_ID or the provisioned public citadel-admin client.",
			},
			"ca_pem": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "PEM CA bundle used to verify the Citadel endpoint. Defaults to MINTAUTH_CA_PEM or the system roots.",
			},
		},
	}
}

func (p *mintauthProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := resolveString(config.Endpoint, "MINTAUTH_ENDPOINT", "")
	realm := resolveString(config.Realm, "MINTAUTH_REALM", "")
	username := resolveString(config.Username, "MINTAUTH_USERNAME", "")
	password := resolveString(config.Password, "MINTAUTH_PASSWORD", "")
	clientID := resolveString(config.ClientID, "MINTAUTH_CLIENT_ID", "citadel-admin")
	caPEM := resolveString(config.CAPEM, "MINTAUTH_CA_PEM", "")

	if endpoint == "" {
		resp.Diagnostics.AddError("Missing Mintauth endpoint", "Set the provider endpoint attribute or MINTAUTH_ENDPOINT.")
	}
	if realm == "" {
		resp.Diagnostics.AddError("Missing Mintauth realm", "Set the provider realm attribute or MINTAUTH_REALM.")
	}
	if username == "" {
		resp.Diagnostics.AddError("Missing Mintauth username", "Set the provider username attribute or MINTAUTH_USERNAME.")
	}
	if password == "" {
		resp.Diagnostics.AddError("Missing Mintauth password", "Set the provider password attribute or MINTAUTH_PASSWORD.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if caPEM != "" {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM([]byte(caPEM)) {
			resp.Diagnostics.AddError("Invalid ca_pem", "ca_pem did not contain any PEM certificates.")
			return
		}
		transport.TLSClientConfig.RootCAs = pool
	}

	client, err := apiclient.New(apiclient.Config{
		Endpoint: endpoint,
		Realm:    realm,
		Username: username,
		Password: password,
		ClientID: clientID,
		HTTPClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
	})
	if err != nil {
		resp.Diagnostics.AddError("Invalid Mintauth provider configuration", err.Error())
		return
	}

	data := &providerData{client: client}
	resp.ResourceData = data
	resp.DataSourceData = data
}

func resolveString(value types.String, envName, fallback string) string {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		return value.ValueString()
	}
	if env := os.Getenv(envName); env != "" {
		return env
	}
	return fallback
}

func (p *mintauthProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newRealmDataSource,
		newUserDataSource,
		newClientDataSource,
		newScopeDataSource,
		newCredentialDataSource,
		newSigningKeyDataSource,
		newGroupDataSource,
		newTenantDataSource,
		newTenantGroupDataSource,
		newIdentityProviderDataSource,
		newEmailAccountDataSource,
		newNotificationTemplateDataSource,
		newNotificationWebhookDataSource,
		newNotificationDeliveryDataSource,
	}
}

func (p *mintauthProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newRealmResource,
		newScopeResource,
		newClientResource,
		newUserResource,
		newCredentialResource,
		newJwkResource,
		newGroupResource,
		newGroupMemberResource,
		newTenantResource,
		newTenantMemberResource,
		newTenantGroupResource,
		newTenantGroupMemberResource,
		newPermissionResource,
		newIdentityProviderResource,
		newEmailAccountResource,
		newNotificationTemplateResource,
		newNotificationWebhookResource,
		newNotificationDeliveryResource,
	}
}

func requireProviderData(req any) (*apiclient.Client, error) {
	switch data := req.(type) {
	case *providerData:
		if data == nil || data.client == nil {
			return nil, fmt.Errorf("provider is not configured")
		}
		return data.client, nil
	case nil:
		return nil, fmt.Errorf("provider is not configured")
	default:
		return nil, fmt.Errorf("unexpected provider data type %T", req)
	}
}
