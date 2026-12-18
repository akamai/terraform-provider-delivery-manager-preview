package deliverymanager

import (
	"context"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_custom_rule_set_version"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCustomRuleSetVersionResourceValidateConfig(t *testing.T) {
	ctx := context.Background()

	r := NewCustomRuleSetVersionResource().(*customRuleSetVersionResource)

	var schemaResponse resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)

	defaultModel := resource_custom_rule_set_version.CustomRuleSetVersionModel{
		WorkspaceName:   types.StringValue("test-workspace"),
		EnvironmentName: types.StringValue("test-environment"),
		RuleSetName:     types.StringValue("test-custom-rule-set"),
		Rules:           types.DynamicNull(),
		Version:         types.Int64Unknown(),
	}

	object := func(attributes map[string]attr.Value) types.Object {
		attributeTypes := make(map[string]attr.Type, len(attributes))
		for name, value := range attributes {
			attributeTypes[name] = value.Type(context.Background())
		}
		return types.ObjectValueMust(attributeTypes, attributes)
	}

	tuple := func(values ...attr.Value) types.Tuple {
		elementTypes := make([]attr.Type, len(values))
		for i, value := range values {
			elementTypes[i] = value.Type(context.Background())
		}
		return types.TupleValueMust(elementTypes, values)
	}

	tests := []struct {
		name            string
		rules           types.Dynamic
		wantDiagnostics diag.Diagnostics
	}{
		{
			name: "validates successfully",
			rules: types.DynamicValue(tuple(object(map[string]attr.Value{
				"behaviors": tuple(object(map[string]attr.Value{
					"name": types.StringValue("setOriginTemplate"),
					"options": object(map[string]attr.Value{
						"origin_name": types.StringValue("example-origin"),
					}),
				})),
			}))),
		},
		{
			name: "camelCase in rules",
			rules: types.DynamicValue(tuple(object(map[string]attr.Value{
				"behaviors": tuple(object(map[string]attr.Value{
					"name": types.StringValue("setOriginTemplate"),
					"options": object(map[string]attr.Value{
						"originName": types.StringValue("example-origin"),
					}),
				})),
			}))),
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("rules"), "Incorrect object key case", "At location 'rules/0/behaviors/0/options/originName' the object key 'originName' must be specified in snake_case as 'origin_name'"),
			},
		},
		{
			name:  "unknown rules",
			rules: types.DynamicUnknown(),
		},
		{
			name:  "null rules",
			rules: types.DynamicNull(),
		},
		{
			name:  "unknown underlying rules",
			rules: types.DynamicValue(types.StringNull()),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := defaultModel
			model.Rules = tt.rules

			data := tfsdk.Plan{Schema: schemaResponse.Schema}
			if diags := data.Set(ctx, &model); diags.HasError() {
				t.Fatalf("set configuration data: %v", diags)
			}

			config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: data.Raw}
			request := resource.ValidateConfigRequest{
				Config: config,
			}

			var response resource.ValidateConfigResponse

			r.ValidateConfig(ctx, request, &response)
			if len(response.Diagnostics) != len(tt.wantDiagnostics) {
				t.Fatalf("expected diagnostics %v, got %v", tt.wantDiagnostics, response.Diagnostics)
			}

			for _, expected := range tt.wantDiagnostics {
				if !response.Diagnostics.Contains(expected) {
					t.Errorf("expected diagnostics %v, got %v", expected, response.Diagnostics)
				}
			}
		})
	}
}
