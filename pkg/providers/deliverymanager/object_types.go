// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasource_schema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

func computeObjectTypes(ctx context.Context, attribute schema.Attribute) map[string]attr.Type {
	switch attrType := attribute.(type) {
	case schema.SingleNestedAttribute:
		attrTypes := make(map[string]attr.Type)
		for k, v := range attrType.GetNestedObject().GetAttributes() {
			switch vt := v.(type) {
			case schema.StringAttribute:
				attrTypes[k] = basetypes.StringType{}

			case schema.BoolAttribute:
				attrTypes[k] = basetypes.BoolType{}

			case schema.SingleNestedAttribute:
				nestedTypes := computeObjectTypes(ctx, vt)
				attrTypes[k] = types.ObjectType{}.WithAttributeTypes(nestedTypes)

			case schema.ListNestedAttribute:
				tflog.Info(ctx, fmt.Sprintf("Found list nested attribute %s %v", k, vt))
				nestedAttrTypes := make(map[string]attr.Type)
				// TODO: can we do this with recursion somehow?
				for kk, vv := range vt.GetNestedObject().GetAttributes() {
					switch vvt := vv.(type) {
					case schema.StringAttribute:
						nestedAttrTypes[kk] = basetypes.StringType{}
					default:
						tflog.Error(ctx, fmt.Sprintf("Need support for sub-type %s %v", kk, vvt))
					}
				}
				attrTypes[k] = types.ListType{}.WithElementType(types.ObjectType{}.WithAttributeTypes(nestedAttrTypes))

			default:
				tflog.Error(ctx, fmt.Sprintf("Need support for type %v ", vt))
				return nil
			}
		}
		return attrTypes

	// data_source variant: derive nested attribute types directly from each
	// attribute's GetType(). This lets datasource SingleNestedAttribute values
	// (e.g. environment's computed "profile") be nulled out with correct types.
	case datasource_schema.SingleNestedAttribute:
		attrTypes := make(map[string]attr.Type)
		for k, v := range attrType.GetNestedObject().GetAttributes() {
			attrTypes[k] = v.GetType()
		}
		return attrTypes

	default:
		tflog.Error(ctx, fmt.Sprintf("TODO, implement %T", attrType))
		return nil
	}
}

// returns an attr.Value suitable for fetching a typed Object (e.g. SingleNestedAttribute)
// we use this to call GetAttribute on a SingleNestedAttribute to check if the attribute
// is Unknown / Null before trying to make the dto, for example.
func computeObjectValue(ctx context.Context, attribute schema.Attribute) attr.Value {
	return types.ObjectType{}.WithAttributeTypes(computeObjectTypes(ctx, attribute)).ValueType(ctx)
}
