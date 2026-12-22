package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestProviderRegistersAllDataSources(t *testing.T) {
	p := &mintauthProvider{version: "test"}
	want := map[string]bool{
		"mintauth_realm":                 false,
		"mintauth_user":                  false,
		"mintauth_client":                false,
		"mintauth_scope":                 false,
		"mintauth_credential":            false,
		"mintauth_signing_key":           false,
		"mintauth_group":                 false,
		"mintauth_tenant":                false,
		"mintauth_tenant_group":          false,
		"mintauth_identity_provider":     false,
		"mintauth_email_account":         false,
		"mintauth_notification_template": false,
		"mintauth_notification_webhook":  false,
		"mintauth_notification_delivery": false,
	}
	ctx := context.Background()
	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var metaResp datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "mintauth"}, &metaResp)
		if _, ok := want[metaResp.TypeName]; !ok {
			t.Errorf("unexpected data source %q", metaResp.TypeName)
			continue
		}
		if want[metaResp.TypeName] {
			t.Errorf("duplicate data source %q", metaResp.TypeName)
		}
		want[metaResp.TypeName] = true
		var schemaResp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
		if schemaResp.Diagnostics.HasError() {
			t.Errorf("%s schema diagnostics: %v", metaResp.TypeName, schemaResp.Diagnostics)
		}
		if len(schemaResp.Schema.Attributes) == 0 {
			t.Errorf("%s has no schema attributes", metaResp.TypeName)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing data source %q", name)
		}
	}
}
