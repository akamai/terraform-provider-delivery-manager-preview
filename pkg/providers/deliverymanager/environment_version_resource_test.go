package deliverymanager

import (
	"context"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_environment_version"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func object(attributes map[string]attr.Value) types.Object {
	attributeTypes := make(map[string]attr.Type, len(attributes))
	for name, value := range attributes {
		attributeTypes[name] = value.Type(context.Background())
	}
	return types.ObjectValueMust(attributeTypes, attributes)
}

func tuple(values ...attr.Value) types.Tuple {
	elementTypes := make([]attr.Type, len(values))
	for i, value := range values {
		elementTypes[i] = value.Type(context.Background())
	}
	return types.TupleValueMust(elementTypes, values)
}

func environmentVersionTestModel(ctx context.Context) resource_environment_version.EnvironmentVersionModel {

	defaultRuleSet := types.DynamicValue(object(map[string]attr.Value{
		"default_settings": tuple(object(map[string]attr.Value{
			"name": types.StringValue("setOriginTemplate"),
			"options": object(map[string]attr.Value{
				"origin_name": types.StringValue("example-origin"),
			}),
		})),
	}))

	origins := types.DynamicValue(tuple(object(map[string]attr.Value{
		"origin_name": types.StringValue("example-origin"),
		"options": object(map[string]attr.Value{
			"hostname":  types.StringValue("origin.example.com"),
			"base_path": types.StringValue("/content/"),
		}),
	})))

	ruleSetOrderType := resource_environment_version.RuleSetOrderType{
		ObjectType: types.ObjectType{
			AttrTypes: resource_environment_version.RuleSetOrderValue{}.AttributeTypes(ctx),
		},
	}
	ruleSetOrder := resource_environment_version.NewRuleSetOrderValueMust(
		ruleSetOrderType.AttrTypes,
		map[string]attr.Value{
			"enabled":       types.BoolValue(true),
			"namespace":     types.StringValue("INLINE_RULES"),
			"rule_set_name": types.StringValue("default"),
			"version":       types.Int64Null(),
		},
	)

	return resource_environment_version.EnvironmentVersionModel{
		DefaultRuleSet:  defaultRuleSet,
		Description:     types.StringValue("test environment version"),
		DisplayName:     types.StringNull(),
		EnvironmentName: types.StringValue("test-environment"),
		Origins:         origins,
		RuleSetOrder:    types.ListValueMust(ruleSetOrderType, []attr.Value{ruleSetOrder}),
		VariableOverrides: types.ListNull(resource_environment_version.VariableOverridesType{
			ObjectType: types.ObjectType{
				AttrTypes: resource_environment_version.VariableOverridesValue{}.AttributeTypes(ctx),
			},
		}),
		VariableSetVersion: types.Int64Null(),
		Version:            types.Int64Unknown(),
		WorkspaceName:      types.StringValue("test-workspace"),
	}
}

func TestEnvironmentVersionResourceValidateConfig(t *testing.T) {
	ctx := context.Background()
	r := NewEnvironmentVersionResource().(*environmentVersionResource)

	var schemaResponse resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)

	defaultModel := environmentVersionTestModel(ctx)

	listNestedObject := func() types.List {
		objectAttrTypes := map[string]attr.Type{
			"originName": types.StringType,
		}
		obj1 := types.ObjectValueMust(objectAttrTypes, map[string]attr.Value{
			"originName": types.StringValue("oops"),
		},
		)
		return types.ListValueMust(
			types.ObjectType{AttrTypes: objectAttrTypes},
			[]attr.Value{obj1},
		)
	}

	setNestedObject := func() types.Set {
		objectAttrTypes := map[string]attr.Type{
			"originName": types.StringType,
		}
		obj1 := types.ObjectValueMust(objectAttrTypes, map[string]attr.Value{
			"originName": types.StringValue("oops"),
		},
		)
		return types.SetValueMust(
			types.ObjectType{AttrTypes: objectAttrTypes},
			[]attr.Value{obj1},
		)
	}

	mapNestedObject := func() types.Map {
		objectAttrTypes := map[string]attr.Type{
			"originName": types.StringType,
		}
		obj1 := types.ObjectValueMust(objectAttrTypes, map[string]attr.Value{
			"originName": types.StringValue("oops"),
		},
		)
		return types.MapValueMust(
			types.ObjectType{AttrTypes: objectAttrTypes},
			map[string]attr.Value{
				"nested": obj1,
			},
		)
	}

	tests := []struct {
		name            string
		defaultRuleSet  types.Dynamic
		origins         types.Dynamic
		wantDiagnostics diag.Diagnostics
	}{
		{
			name:           "validates successfully",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        defaultModel.Origins,
		},
		{
			name: "camelCase in defaultRuleSet",
			defaultRuleSet: types.DynamicValue(object(map[string]attr.Value{
				"default_settings": tuple(object(map[string]attr.Value{
					"name": types.StringValue("setOriginTemplate"),
					"options": object(map[string]attr.Value{
						"originName": types.StringValue("example-origin"),
					}),
				})),
			})),
			origins: defaultModel.Origins,
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("default_rule_set"), "Incorrect object key case", "At location 'default_rule_set/default_settings/0/options/originName' the object key 'originName' must be specified in snake_case as 'origin_name'"),
			},
		},
		{
			name:           "camelCase in origins",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins: types.DynamicValue(tuple(object(map[string]attr.Value{
				"origin_name": types.StringValue("example-origin"),
				"options": object(map[string]attr.Value{
					"hostname": types.StringValue("origin.example.com"),
					"basePath": types.StringValue("/content/"),
				}),
			}))),
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("origins"), "Incorrect object key case", "At location 'origins/0/options/basePath' the object key 'basePath' must be specified in snake_case as 'base_path'"),
			},
		},
		{
			name:           "unknown default_rule_set",
			defaultRuleSet: types.DynamicUnknown(),
			origins:        defaultModel.Origins,
		},
		{
			name:           "unknown origins",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicUnknown(),
		},
		{
			name:           "null default_rule_set",
			defaultRuleSet: types.DynamicNull(),
			origins:        defaultModel.Origins,
		},
		{
			name:           "null origins",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicNull(),
		},
		{
			name:           "unknown underlying default_rule_set",
			defaultRuleSet: types.DynamicValue(types.StringNull()),
			origins:        defaultModel.Origins,
		},
		{
			name:           "unknown underlying origins",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicValue(types.Int64Null()),
		},

		// the following are not really possible because we do not ever use homogeneous containers
		// if we could use such containers for our dynamic attributes we wouldn't need to use
		// the dynamic attributes at all anyways.  testing because the robots want this and
		// to verify functionality in case terraform decides to generate homogeneous data from
		// our unspecified schema in a future version or something like that.
		{
			name:           "dynamic attribute List case that never happens with terraform",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicValue(listNestedObject()),
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("origins"), "Incorrect object key case", "At location 'origins/0/originName' the object key 'originName' must be specified in snake_case as 'origin_name'"),
			},
		},
		{
			name:           "dynamic attribute Set case that never happens with terraform",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicValue(setNestedObject()),
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("origins"), "Incorrect object key case", "At location 'origins/0/originName' the object key 'originName' must be specified in snake_case as 'origin_name'"),
			},
		},
		{
			name:           "dynamic attribute Map case that never happens with terraform",
			defaultRuleSet: defaultModel.DefaultRuleSet,
			origins:        types.DynamicValue(mapNestedObject()),
			wantDiagnostics: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(path.Root("origins"), "Incorrect object key case", "At location 'origins/nested/originName' the object key 'originName' must be specified in snake_case as 'origin_name'"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := defaultModel
			model.DefaultRuleSet = tt.defaultRuleSet
			model.Origins = tt.origins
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
