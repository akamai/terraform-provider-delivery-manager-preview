package deliverymanager

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/iancoleman/strcase"
)

func createDtoFromPlan(ctx context.Context, plan tfsdk.Plan, skip_attrs []string) (map[string]interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	result := make(map[string]interface{})

	for k, v := range plan.Schema.GetAttributes() {
		if slices.Contains(skip_attrs, k) {
			tflog.Debug(ctx, fmt.Sprintf("skipping %s", k))
			continue
		}
		if v.IsWriteOnly() {
			tflog.Debug(ctx, fmt.Sprintf("skipping write-only attribute %s", k))
			continue
		}
		if v.IsComputed() && !v.IsOptional() && !v.IsRequired() {
			tflog.Debug(ctx, fmt.Sprintf("skipping computed-only attribute %s", k))
			continue
		}
		var d diag.Diagnostics

		tflog.Info(ctx, fmt.Sprintf("attr %s -> %s", k, v))

		value, d := createDtoAttributeFromPlan(ctx, v, path.Root(k), plan)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}
		if value != nil {
			result[strcase.ToLowerCamel(k)] = value
		}
	}
	tflog.Info(ctx, fmt.Sprintf("result %v", result))

	return result, nil
}

func createDtoAttributeFromPlan(ctx context.Context, attr schema.Attribute, path path.Path, plan tfsdk.Plan) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	switch attrType := attr.(type) {
	case schema.StringAttribute:
		var stringVal types.String
		d := plan.GetAttribute(ctx, path, &stringVal)
		if d != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to get %s from plan %s", path, d))
			return nil, d
		}

		tflog.Info(ctx, fmt.Sprintf("path=%s string attribute -> %s", path, stringVal))
		if !stringVal.IsNull() {
			return stringVal.ValueString(), nil
		} else {
			return nil, nil
		}

	case schema.BoolAttribute:
		var boolVal types.Bool
		d := plan.GetAttribute(ctx, path, &boolVal)
		if d != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to get %s from plan %s", path, d))
			return nil, d
		}
		tflog.Info(ctx, fmt.Sprintf("path=%s bool attribute -> %v", path, boolVal))
		if !boolVal.IsNull() && !boolVal.IsUnknown() {
			return boolVal.ValueBool(), nil
		} else {
			return nil, nil
		}

	case schema.Int64Attribute:
		var int64Val types.Int64
		d := plan.GetAttribute(ctx, path, &int64Val)
		if d != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to get %s from plan %s", path, d))
			return nil, d
		}
		tflog.Info(ctx, fmt.Sprintf("path=%s int64 attribute -> %v", path, int64Val))
		if !int64Val.IsNull() && !int64Val.IsUnknown() {
			return int64Val.ValueInt64(), nil
		} else {
			return nil, nil
		}

	case schema.ListAttribute:
		var listVal types.List
		d := plan.GetAttribute(ctx, path, &listVal)
		if d != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to get %s from plan %s", path, d))
			return nil, d
		}
		tflog.Info(ctx, fmt.Sprintf("path=%s list attribute -> %#v elementType %#v", path, listVal, attrType.ElementType))
		if !listVal.IsNull() && !listVal.IsUnknown() {
			switch attrType.ElementType.(type) {
			case basetypes.Int64Type:
				listResult := make([]int64, len(listVal.Elements()))
				for i, v := range listVal.Elements() {
					value := v.(basetypes.Int64Value).ValueInt64()
					listResult[i] = value
				}
				return listResult, nil

			case basetypes.StringType:
				listResult := make([]string, len(listVal.Elements()))
				for i, v := range listVal.Elements() {
					value := v.(basetypes.StringValue).ValueString()
					listResult[i] = value
				}
				return listResult, nil

			default:
				tflog.Error(ctx, "list type not supported")
			}
		}
		return nil, nil

	case schema.ListNestedAttribute:
		tflog.Info(ctx, fmt.Sprintf("path=%s list nested attribute", path))
		var listVal types.List
		d := plan.GetAttribute(ctx, path, &listVal)
		if d != nil {
			return nil, d
		}

		if len(listVal.Elements()) == 0 {
			return nil, nil
		}

		nestedArray := make([]interface{}, len(listVal.Elements()))
		for i := 0; i < len(listVal.Elements()); i++ {
			nested, d := createNestedDtoFromPlan(ctx, attrType.NestedObject.Attributes, path.AtListIndex(i), plan)
			if d != nil {
				return nil, d
			}
			nestedArray[i] = nested
		}
		return nestedArray, nil

	case schema.SetNestedAttribute:
		var setVal types.Set
		if d := plan.GetAttribute(ctx, path, &setVal); d.HasError() {
			return nil, d
		}
		if setVal.IsNull() || setVal.IsUnknown() {
			return nil, nil
		}
		elements := setVal.Elements()
		nestedArray := make([]interface{}, len(elements))
		for i, element := range elements {
			nested, d := createNestedDtoFromPlan(ctx, attrType.NestedObject.Attributes, path.AtSetValue(element), plan)
			if d != nil {
				return nil, d
			}
			nestedArray[i] = nested
		}
		return nestedArray, nil

	case schema.SingleNestedAttribute:
		tflog.Info(ctx, fmt.Sprintf("path=%s single nested attribute", path))

		// check if the single-nested is unknown or null before continuing
		var objVal = computeObjectValue(ctx, attrType)
		d := plan.GetAttribute(ctx, path, &objVal)
		if d != nil {
			return nil, d
		}
		tflog.Info(ctx, fmt.Sprintf("Checking if path %s %T is in terraform plan IsNull=%t IsUnknown=%t", path, objVal, objVal.IsNull(), objVal.IsUnknown()))

		if objVal.IsNull() || objVal.IsUnknown() {
			return nil, nil
		}
		tflog.Info(ctx, fmt.Sprintf("Checking if path %s is present, so building the object", path))

		// we have a value in the plan, so we can continue building the attributes
		return createNestedDtoFromPlan(ctx, attrType.Attributes, path, plan)

	case schema.DynamicAttribute:
		tflog.Info(ctx, fmt.Sprintf("path=%s dynamic attribute", path))

		var dynVal types.Dynamic
		d := plan.GetAttribute(ctx, path, &dynVal)
		if d != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to get %s from plan %s", path, d))
			return nil, d
		}
		tflog.Info(ctx, fmt.Sprintf("path=%s dynamic attribute -> %v", path, dynVal))

		if !dynVal.IsNull() && !dynVal.IsUnknown() {
			expanded, d := expandDynamic(ctx, dynVal.UnderlyingValue())
			if d != nil {
				tflog.Error(ctx, fmt.Sprintf("Failed to expand %s from plan %s", path, d))
				return nil, d
			}

			return expanded, nil
		} else {
			return nil, nil
		}

	default:
		tflog.Error(ctx, fmt.Sprintf("path=%s unsupported...", path))
		diags.AddError("type not implemented", fmt.Sprintf("implement %T", attrType))
		return nil, diags
	}
}

func createNestedDtoFromPlan(ctx context.Context, attributes map[string]schema.Attribute, path path.Path, plan tfsdk.Plan) (map[string]interface{}, diag.Diagnostics) {
	nested := make(map[string]interface{}, len(attributes))
	for name, attribute := range attributes {
		value, d := createDtoAttributeFromPlan(ctx, attribute, path.AtName(name), plan)
		if d != nil {
			return nil, d
		}
		if value != nil {
			nested[strcase.ToLowerCamel(name)] = value
		}
	}
	return nested, nil
}

// unpack from hcl DynamicType into json compatible interface{} (usually map[string]interface{}
// see https://developer.hashicorp.com/terraform/plugin/framework/handling-data/dynamic-data#handling-all-possible-types
// for context
func expandDynamic(ctx context.Context, value attr.Value) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	switch v := value.(type) {
	case types.Bool:
		return v.ValueBool(), nil

	case types.String:
		return v.ValueString(), nil

	case types.Number:
		bf := v.ValueBigFloat()
		if bf.IsInt() {
			result, _ := bf.Int64()
			return result, nil
		}
		result, _ := bf.Float64()
		return result, nil

	case types.Object:
		result := make(map[string]interface{})
		for kk, vv := range v.Attributes() {
			var err diag.Diagnostics
			result[strcase.ToLowerCamel(kk)], err = expandDynamic(ctx, vv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil

	case types.Map:
		result := make(map[string]interface{})
		for kk, vv := range v.Elements() {
			var err diag.Diagnostics
			result[strcase.ToLowerCamel(kk)], err = expandDynamic(ctx, vv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil

	case types.Tuple:
		result := make([]interface{}, len(v.Elements()))
		for i, vv := range v.Elements() {
			var err diag.Diagnostics
			result[i], err = expandDynamic(ctx, vv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil

	case types.List:
		result := make([]interface{}, len(v.Elements()))
		for i, vv := range v.Elements() {
			var err diag.Diagnostics
			result[i], err = expandDynamic(ctx, vv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil

	case types.Set:
		result := make([]interface{}, len(v.Elements()))
		for i, vv := range v.Elements() {
			var err diag.Diagnostics
			result[i], err = expandDynamic(ctx, vv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil

	default:
		tflog.Error(ctx, fmt.Sprintf("Json type not supported for expand from dynamic attr: %T", v))
		diags.AddError("Json type not implemented. This is a problem with the provider.", fmt.Sprintf("implement %T for data %s", v, v))
		return nil, diags
	}
}
