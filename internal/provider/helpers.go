package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// stringListToTF converts a Go string slice to a Terraform list. A nil slice
// becomes null; a non-nil empty slice becomes an empty list.
func stringListToTF(ctx context.Context, values []string) (types.List, diag.Diagnostics) {
	if values == nil {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, values)
}

// stringListFromTF converts a Terraform list of strings to a Go slice.
func stringListFromTF(ctx context.Context, value types.List) ([]string, diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil
	}
	var result []string
	diags := value.ElementsAs(ctx, &result, false)
	return result, diags
}

func stringMapToTF(ctx context.Context, values map[string]string) (types.Map, diag.Diagnostics) {
	if values == nil {
		return types.MapNull(types.StringType), nil
	}
	return types.MapValueFrom(ctx, types.StringType, values)
}

func stringMapFromTF(ctx context.Context, value types.Map) (map[string]string, diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil
	}
	result := map[string]string{}
	diags := value.ElementsAs(ctx, &result, false)
	return result, diags
}

func stringValueOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func diagsError(diags diag.Diagnostics) error {
	parts := make([]string, 0, len(diags))
	for _, d := range diags {
		if d.Severity() == diag.SeverityError {
			parts = append(parts, d.Summary()+": "+d.Detail())
		}
	}
	if len(parts) == 0 {
		return errors.New("invalid Terraform value")
	}
	return errors.New(strings.Join(parts, "; "))
}

func valueString(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func valueBool(value types.Bool) bool {
	if value.IsNull() || value.IsUnknown() {
		return false
	}
	return value.ValueBool()
}

func valueInt64Ptr(value types.Int64) *int64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueInt64()
	return &v
}

func ptrString(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueString()
	return &v
}

func ptrBool(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueBool()
	return &v
}

func ptrInt64(value types.Int64) *int64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueInt64()
	return &v
}

func apiErrorDiagnostic(summary string, err error) diag.Diagnostics {
	var diags diag.Diagnostics
	diags.AddError(summary, fmt.Sprintf("%v", err))
	return diags
}
