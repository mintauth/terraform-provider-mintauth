package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	apiclient "github.com/mintauth/terraform-provider-mintauth/internal/client"
)

func configureDataSource(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *apiclient.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, err := requireProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Provider not configured", err.Error())
		return nil
	}
	return c
}

func dsStringInput(desc string) dsschema.StringAttribute {
	return dsschema.StringAttribute{Optional: true, Computed: true, Description: desc}
}

func dsStringRequired(desc string) dsschema.StringAttribute {
	return dsschema.StringAttribute{Required: true, Description: desc}
}

func dsStringComputed(desc string) dsschema.StringAttribute {
	return dsschema.StringAttribute{Computed: true, Description: desc}
}

func dsBoolComputed(desc string) dsschema.BoolAttribute {
	return dsschema.BoolAttribute{Computed: true, Description: desc}
}

func dsInt64Computed(desc string) dsschema.Int64Attribute {
	return dsschema.Int64Attribute{Computed: true, Description: desc}
}

func dsListStringComputed(desc string) dsschema.ListAttribute {
	return dsschema.ListAttribute{Computed: true, ElementType: types.StringType, Description: desc}
}

func dsMapStringComputed(desc string) dsschema.MapAttribute {
	return dsschema.MapAttribute{Computed: true, ElementType: types.StringType, Description: desc}
}

func dsStringSensitiveComputed(desc string) dsschema.StringAttribute {
	return dsschema.StringAttribute{Computed: true, Sensitive: true, Description: desc}
}

func dsReadError(err error) string {
	if apiclient.IsNotFound(err) {
		return "not found: " + err.Error()
	}
	return err.Error()
}
