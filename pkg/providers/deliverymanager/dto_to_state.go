package deliverymanager

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasource_schema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/iancoleman/strcase"
)

func loadDataIntoState(ctx context.Context, data map[string]interface{}, state *tfsdk.State, skip_attrs []string) diag.Diagnostics {
	for k, v := range state.Schema.GetAttributes() {
		if slices.Contains(skip_attrs, k) {
			tflog.Debug(ctx, fmt.Sprintf("skipping %s", k))
			continue
		}

		if data[strcase.ToLowerCamel(k)] == nil {
			tflog.Info(ctx, fmt.Sprintf("%s is not present in data. blanking it out", k))
			switch vt := v.(type) {
			case schema.Int64Attribute:
				d := state.SetAttribute(ctx, path.Root(k), (*int64)(nil))
				if d != nil {
					return d
				}
			case schema.StringAttribute:
				d := state.SetAttribute(ctx, path.Root(k), (*string)(nil))
				if d != nil {
					return d
				}
			case schema.BoolAttribute:
				d := state.SetAttribute(ctx, path.Root(k), (*bool)(nil))
				if d != nil {
					return d
				}
			case schema.ListNestedAttribute:
				d := state.SetAttribute(ctx, path.Root(k), types.ListNull(vt.NestedObject.CustomType))
				if d != nil {
					return d
				}
			case schema.ListAttribute:
				tflog.Info(ctx, fmt.Sprintf("%s type working on...", k))
				d := state.SetAttribute(ctx, path.Root(k), types.ListNull(vt.ElementType))
				if d != nil {
					return d
				}
			case schema.SingleNestedAttribute:
				var null attr.Value = types.ObjectNull(computeObjectTypes(ctx, vt))
				if vt.CustomType != nil {
					// The zero value of a generated custom object value is null; it keeps the
					// framework's expected custom type, which a plain ObjectNull would not.
					null = vt.CustomType.ValueType(ctx)
				}
				d := state.SetAttribute(ctx, path.Root(k), null)
				if d != nil {
					return d
				}

			case schema.DynamicAttribute:
				d := state.SetAttribute(ctx, path.Root(k), types.DynamicNull())
				if d != nil {
					return d
				}

				// for datasources
			case datasource_schema.Int64Attribute:
				d := state.SetAttribute(ctx, path.Root(k), (*int64)(nil))
				if d != nil {
					return d
				}

			case datasource_schema.StringAttribute:
				d := state.SetAttribute(ctx, path.Root(k), (*string)(nil))
				if d != nil {
					return d
				}

			case datasource_schema.ListAttribute:
				tflog.Info(ctx, fmt.Sprintf("%s type working on...", k))
				d := state.SetAttribute(ctx, path.Root(k), types.ListNull(vt.ElementType))
				if d != nil {
					return d
				}

			case datasource_schema.ListNestedAttribute:
				d := state.SetAttribute(ctx, path.Root(k), types.ListNull(vt.NestedObject.CustomType))
				if d != nil {
					return d
				}

			default:
				tflog.Info(ctx, fmt.Sprintf("%s type not yet supported %v %v", k, v, reflect.TypeOf(vt)))
				diags := diag.Diagnostics{}
				diags.AddError("type not implemented for loadDataIntoState nil handling", fmt.Sprintf("implement %T", vt))
				return diags
			}
			continue
		}

		d := loadDataIntoStateAttribute(ctx, v, path.Root(k), data[strcase.ToLowerCamel(k)], state)
		if d != nil {
			return d
		}
	}

	return nil
}

func genericArray(s interface{}) []any {
	v := reflect.ValueOf(s)
	r := make([]any, v.Len())
	for i := 0; i < v.Len(); i++ {
		r[i] = v.Index(i).Interface()
	}
	return r
}

func loadDataIntoStateAttribute(ctx context.Context, attribute schema.Attribute, p path.Path, data interface{}, state *tfsdk.State) diag.Diagnostics {

	tflog.Info(ctx, fmt.Sprintf("trying to load '%s'", p))
	switch attrType := attribute.(type) {

	case schema.StringAttribute:
		value, ok := data.(string)
		if !ok {
			tflog.Error(ctx, fmt.Sprintf("Expecting StringAttribute %v got %v", attrType, data))
			d := state.SetAttribute(ctx, p, (*string)(nil))
			if d != nil {
				return d
			}
			return nil
		}
		d := state.SetAttribute(ctx, p, value)
		if d != nil {
			return d
		}
		tflog.Info(ctx, fmt.Sprintf("String attr '%s' set to '%v'", p, value))

	case schema.Int64Attribute:
		value, ok := data.(int64)
		if !ok {
			tflog.Error(ctx, fmt.Sprintf("Expecting StringAttribute %v got %v", attrType, data))
			return nil
		}
		d := state.SetAttribute(ctx, p, value)
		if d != nil {
			return d
		}
		tflog.Info(ctx, fmt.Sprintf("Int64 attr '%s' set to '%v'", p, value))

	case schema.BoolAttribute:
		value, ok := data.(bool)
		if !ok {
			tflog.Error(ctx, fmt.Sprintf("Expecting BoolAttribute %v got %v", attrType, data))
			return nil
		}
		d := state.SetAttribute(ctx, p, value)
		if d != nil {
			return d
		}
		tflog.Info(ctx, fmt.Sprintf("Bool attr '%s' set to '%v'", p, value))

	case schema.ListAttribute:
		tflog.Error(ctx, fmt.Sprintf("ListAttribute %v", attrType))

		var previous types.List
		d := state.GetAttribute(ctx, p, &previous)
		if d != nil {
			return d
		}
		prevLen := len(previous.Elements())
		tflog.Info(ctx, fmt.Sprintf("previous length %d", prevLen))

		switch attrType.ElementType.(type) {
		case basetypes.Int64Type:
			tflog.Info(ctx, fmt.Sprintf("list is of type int64 %v %s", data, reflect.TypeOf(data)))
			value, ok := data.([]interface{})
			tflog.Info(ctx, fmt.Sprintf("value=%v ok=%v", value, ok))
			if ok {
				tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", value))
				for i := 0; i < len(value); i++ {
					tflog.Info(ctx, fmt.Sprintf("type of value to set is %v", reflect.TypeOf(value[i])))
					d := state.SetAttribute(ctx, p.AtListIndex(i), int64(value[i].(float64)))
					if d != nil {
						return d
					}
					tflog.Info(ctx, fmt.Sprintf("int64 list item '%s' set to '%v'", p.AtListIndex(i), value[i]))
				}
				// remove extra indexes that are no longer in the list
				if prevLen > len(value) {
					for i := len(value); i < prevLen; i++ {
						tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
						state.SetAttribute(ctx, p.AtListIndex(i), (*int64)(nil))
					}
				}
			}
		case basetypes.StringType:
			tflog.Info(ctx, fmt.Sprintf("list is of type string %v %s", data, reflect.TypeOf(data)))
			value, ok := data.([]string)
			if !ok {
				tflog.Info(ctx, fmt.Sprintf("unable to cast value %v to []string trying []interface{}", data))
				ifvalue, ok := data.([]interface{})
				if ok {
					value = make([]string, len(ifvalue))
					for i := 0; i < len(ifvalue); i++ {
						tflog.Info(ctx, fmt.Sprintf("ifvalue %d %v", i, ifvalue[i]))
						value[i] = ifvalue[i].(string)
					}
					tflog.Info(ctx, fmt.Sprintf("created new string list %v", value))
				}
			}
			tflog.Info(ctx, fmt.Sprintf("value=%v ok=%v", value, ok))
			if len(value) > 0 {
				tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", value))
				for i := 0; i < len(value); i++ {
					tflog.Info(ctx, fmt.Sprintf("type of value to set is %v", reflect.TypeOf(value[i])))
					d := state.SetAttribute(ctx, p.AtListIndex(i), value[i])
					if d != nil {
						return d
					}
					tflog.Info(ctx, fmt.Sprintf("string list item '%s' set to '%v'", p.AtListIndex(i), value[i]))
				}
				// remove extra indexes that are no longer in the list
				if prevLen > len(value) {
					for i := len(value); i < prevLen; i++ {
						tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
						state.SetAttribute(ctx, p.AtListIndex(i), (*int64)(nil))
					}
				}
			}

		default:
			tflog.Error(ctx, fmt.Sprintf("list type not supported"))
		}

	case schema.ListNestedAttribute:
		tflog.Error(ctx, fmt.Sprintf("ListNestedAttribute %v", attrType))
		var previous types.List
		d := state.GetAttribute(ctx, p, &previous)
		if d != nil {
			return d
		}
		prevLen := len(previous.Elements())
		tflog.Info(ctx, fmt.Sprintf("previous length %d", prevLen))

		nestedList, ok := data.([]interface{})
		if ok {
			tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", nestedList))
			for i := 0; i < len(nestedList); i++ {
				for k, v := range attrType.GetNestedObject().GetAttributes() {
					d := loadDataIntoStateAttribute(ctx, v, p.AtListIndex(i).AtName(k), nestedList[i].(map[string]interface{})[strcase.ToLowerCamel(k)], state)
					if d != nil {
						return d
					}
				}
				// remove extra indexes that are no longer in the list
				if prevLen > len(nestedList) {
					for i := len(nestedList); i < prevLen; i++ {
						tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
						d := state.SetAttribute(ctx, p.AtListIndex(i), (*map[string]interface{})(nil))
						if d != nil {
							return d
						}
					}
				}
			}
		}

	case schema.SingleNestedAttribute:
		tflog.Error(ctx, fmt.Sprintf("SingleNestedAttribute %v", data))
		nested, ok := data.(map[string]interface{})
		if ok {
			tflog.Info(ctx, fmt.Sprintf("found valid map in data %v", nested))
			for k, v := range attrType.GetNestedObject().GetAttributes() {

				dataValue, ok := nested[strcase.ToLowerCamel(k)]
				if ok {
					d := loadDataIntoStateAttribute(ctx, v, p.AtName(k), dataValue, state)
					if d != nil {
						return d
					}
				} else {
					tflog.Info(ctx, fmt.Sprintf("TODO %s %s is not present in data. must blank out. %v", p, k, nested))
					d := loadDataIntoStateAttribute(ctx, v, p.AtName(k), nil, state)
					if d != nil {
						return d
					}
				}

			}
		} else {
			tflog.Info(ctx, fmt.Sprintf("not map in data %v", data))
			if data == nil {
				tflog.Info(ctx, fmt.Sprintf("setting null due to blank data"))
				d := state.SetAttribute(ctx, p, types.ObjectNull(computeObjectTypes(ctx, attrType)))
				if d != nil {
					return d
				}
			}
		}

	case schema.DynamicAttribute:
		tflog.Error(ctx, fmt.Sprintf("DynamicAttribute %v", data))
		if data != nil {
			_, dynVal, d := convertDynamic(ctx, data)
			if d != nil {
				return d
			}
			d = state.SetAttribute(ctx, p, types.DynamicValue(dynVal))
			if d != nil {
				return d
			}
		} else {
			tflog.Info(ctx, fmt.Sprintf("setting null due to blank data"))
			d := state.SetAttribute(ctx, p, types.DynamicNull())
			if d != nil {
				return d
			}
		}

	// data_source variants
	case datasource_schema.StringAttribute:
		value, ok := data.(string)
		if !ok {
			tflog.Error(ctx, fmt.Sprintf("Expecting StringAttribute %v got %v", attrType, data))
			d := state.SetAttribute(ctx, p, (*string)(nil))
			if d != nil {
				return d
			}
			return nil
		}
		d := state.SetAttribute(ctx, p, value)
		if d != nil {
			return d
		}
		tflog.Info(ctx, fmt.Sprintf("String attr '%s' set to '%v'", p, value))

	case datasource_schema.Int64Attribute:
		value, ok := data.(int64)
		if !ok {
			var ee error
			value, ee = parseNumber(data)
			if ee != nil {
				tflog.Error(ctx, fmt.Sprintf("Unable to parse number %v got %v", attrType, data))
				return nil
			}
		}
		d := state.SetAttribute(ctx, p, value)
		if d != nil {
			return d
		}
		tflog.Info(ctx, fmt.Sprintf("Int64 attr '%s' set to '%v'", p, value))

	case datasource_schema.ListAttribute:
		tflog.Error(ctx, fmt.Sprintf("ListAttribute %v", attrType))

		var previous types.List
		d := state.GetAttribute(ctx, p, &previous)
		if d != nil {
			return d
		}
		prevLen := len(previous.Elements())
		tflog.Info(ctx, fmt.Sprintf("previous length %d", prevLen))

		switch attrType.ElementType.(type) {
		case basetypes.Int64Type:
			tflog.Info(ctx, fmt.Sprintf("list is of type int64 %v %s", data, reflect.TypeOf(data)))
			value, ok := data.([]interface{})
			tflog.Info(ctx, fmt.Sprintf("value=%v ok=%v", value, ok))
			if ok {
				tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", value))
				for i := 0; i < len(value); i++ {
					tflog.Info(ctx, fmt.Sprintf("type of value to set is %v", reflect.TypeOf(value[i])))
					d := state.SetAttribute(ctx, p.AtListIndex(i), int64(value[i].(float64)))
					if d != nil {
						return d
					}
					tflog.Info(ctx, fmt.Sprintf("int64 list item '%s' set to '%v'", p.AtListIndex(i), value[i]))
				}
				// remove extra indexes that are no longer in the list
				if prevLen > len(value) {
					for i := len(value); i < prevLen; i++ {
						tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
						state.SetAttribute(ctx, p.AtListIndex(i), (*int64)(nil))
					}
				}
			}
		case basetypes.StringType:
			tflog.Info(ctx, fmt.Sprintf("list is of type string %v %s", data, reflect.TypeOf(data)))
			value, ok := data.([]string)
			if !ok {
				tflog.Info(ctx, fmt.Sprintf("unable to cast value %v to []string trying []interface{}", data))
				ifvalue, ok := data.([]interface{})
				if ok {
					value = make([]string, len(ifvalue))
					for i := 0; i < len(ifvalue); i++ {
						tflog.Info(ctx, fmt.Sprintf("ifvalue %d %v", i, ifvalue[i]))
						value[i] = ifvalue[i].(string)
					}
					tflog.Info(ctx, fmt.Sprintf("created new string list %v", value))
				}
			}
			tflog.Info(ctx, fmt.Sprintf("value=%v ok=%v", value, ok))
			if len(value) > 0 {
				tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", value))
				for i := 0; i < len(value); i++ {
					tflog.Info(ctx, fmt.Sprintf("type of value to set is %v", reflect.TypeOf(value[i])))
					d := state.SetAttribute(ctx, p.AtListIndex(i), value[i])
					if d != nil {
						return d
					}
					tflog.Info(ctx, fmt.Sprintf("string list item '%s' set to '%v'", p.AtListIndex(i), value[i]))
				}
				// remove extra indexes that are no longer in the list
				if prevLen > len(value) {
					for i := len(value); i < prevLen; i++ {
						tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
						state.SetAttribute(ctx, p.AtListIndex(i), (*int64)(nil))
					}
				}
			}

		default:
			tflog.Error(ctx, fmt.Sprintf("list type not supported"))
		}

	case datasource_schema.SingleNestedAttribute:
		tflog.Error(ctx, fmt.Sprintf("SingleNestedAttribute %v", data))
		nested, ok := data.(map[string]interface{})
		if ok {
			tflog.Info(ctx, fmt.Sprintf("found valid map in data %v", nested))
			for k, v := range attrType.GetNestedObject().GetAttributes() {

				dataValue, ok := nested[strcase.ToLowerCamel(k)]
				if ok {
					d := loadDataIntoStateAttribute(ctx, v, p.AtName(k), dataValue, state)
					if d != nil {
						return d
					}
				} else {
					tflog.Info(ctx, fmt.Sprintf("TODO %s %s is not present in data. must blank out. %v", p, k, nested))
					d := loadDataIntoStateAttribute(ctx, v, p.AtName(k), nil, state)
					if d != nil {
						return d
					}
				}

			}
		} else {
			tflog.Info(ctx, fmt.Sprintf("not map in data %v", data))
			if data == nil {
				tflog.Info(ctx, fmt.Sprintf("setting null due to blank data"))
				d := state.SetAttribute(ctx, p, types.ObjectNull(computeObjectTypes(ctx, attrType)))
				if d != nil {
					return d
				}
			}
		}

	case datasource_schema.ListNestedAttribute:
		tflog.Error(ctx, fmt.Sprintf("datasource ListNestedAttribute %v", attrType))
		var previous types.List
		d := state.GetAttribute(ctx, p, &previous)
		if d != nil {
			return d
		}
		prevLen := len(previous.Elements())
		tflog.Info(ctx, fmt.Sprintf("previous length %d", prevLen))

		nestedList, ok := data.([]interface{})
		if ok {
			if len(nestedList) == 0 {
				d := state.SetAttribute(ctx, p, types.ListNull(attrType.NestedObject.CustomType))
				if d != nil {
					return d
				}
			} else {
				tflog.Info(ctx, fmt.Sprintf("found valid list in data %v", nestedList))
				for i := 0; i < len(nestedList); i++ {
					for k, v := range attrType.GetNestedObject().GetAttributes() {
						d := loadDataIntoStateAttribute(ctx, v, p.AtListIndex(i).AtName(k), nestedList[i].(map[string]interface{})[strcase.ToLowerCamel(k)], state)
						if d != nil {
							return d
						}
					}
					if prevLen > len(nestedList) {
						for i := len(nestedList); i < prevLen; i++ {
							tflog.Info(ctx, fmt.Sprintf("Removing extra index %d", i))
							d := state.SetAttribute(ctx, p.AtListIndex(i), (*map[string]interface{})(nil))
							if d != nil {
								return d
							}
						}
					}
				}
			}
		}

	default:
		tflog.Error(ctx, fmt.Sprintf("Can't determine nested object!!! %T", attrType))
		diags := diag.Diagnostics{}
		diags.AddError("type not implemented for loadDataIntoStateAttribute", fmt.Sprintf("implement %T", attrType))
		return diags
	}

	return nil
}

// pack raw go type (aka map[string]interface{} into a hcl attr.Value for use as the DynamicType value
func convertDynamic(ctx context.Context, input interface{}) (attr.Type, attr.Value, diag.Diagnostics) {
	switch v := input.(type) {
	case bool:
		return types.BoolType, types.BoolValue(v), nil

	case string:
		return types.StringType, types.StringValue(v), nil

	case json.Number:
		floatV, err := v.Float64()
		if err != nil {
			var diags diag.Diagnostics
			diags.AddError("Unable to coorce json.Number to float", fmt.Sprintf("Float64() returns %s", err))
			return nil, nil, diags
		}
		return types.NumberType, types.NumberValue(big.NewFloat(floatV)), nil

	case map[string]interface{}:
		elementTypes := make(map[string]attr.Type)
		elements := make(map[string]attr.Value)
		var diags diag.Diagnostics

		for kk, vv := range v {
			tflog.Info(ctx, fmt.Sprintf("map entry k=%s v=%s", kk, vv))
			elementTypes[strcase.ToSnake(kk)], elements[strcase.ToSnake(kk)], diags = convertDynamic(ctx, v[kk])
			if diags != nil {
				return nil, nil, diags
			}
		}

		resultType := types.ObjectType{}.WithAttributeTypes(elementTypes)
		result, diag := types.ObjectValue(elementTypes, elements)

		return resultType, result, diag

	case []interface{}:
		elementTypes := make([]attr.Type, len(v))
		elements := make([]attr.Value, len(v))
		var diags diag.Diagnostics

		for i, vv := range v {
			tflog.Info(ctx, fmt.Sprintf("list entry i=%d v=%s", i, vv))
			elementTypes[i], elements[i], diags = convertDynamic(ctx, vv)
			if diags != nil {
				return nil, nil, diags
			}
		}
		resultType := types.TupleType{}.WithElementTypes(elementTypes)
		result, diag := types.TupleValue(elementTypes, elements)

		return resultType, result, diag

	default:
		var diags diag.Diagnostics
		diags.AddError("Type not implemented for convertDynamic.", fmt.Sprintf("Implement convertDynamic for %T", v))
		return nil, nil, diags
	}
}
