package deliverymanager

import (
	"fmt"
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/iancoleman/strcase"
)

// Recursively inspects "val" performing validation.
// Currently it checks the Object keys and yields an error when they are not
// snake_case
func validateDynamicValue(attrPath path.Path, val attr.Value, p string, diags *diag.Diagnostics) {
	if val == nil || val.IsNull() {
		return
	}
	if val.IsUnknown() {
		return
	}

	switch v := val.(type) {
	case types.String:
		return
	case types.Bool:
		return
	case types.Int64:
		return
	case types.Float64:
		return
	case types.Number:
		return

		// I have not seen terraform actually create List, Set or Map in response
		// to our dynamic attribute values
	case types.List:
		validateTuple(attrPath, v.Elements(), p, diags)
		return
	case types.Set:
		validateTuple(attrPath, v.Elements(), p, diags)
		return
	case types.Map:
		validateObject(attrPath, v.Elements(), p, diags)
		return

		// tuple and object seem to be the ones actually created by terraform from
		// our dynamic attribute values
	case types.Tuple:
		validateTuple(attrPath, v.Elements(), p, diags)
		return
	case types.Object:
		validateObject(attrPath, v.Attributes(), p, diags)
		return

	default:
		return
	}
}

func validateTuple(attrPath path.Path, elems []attr.Value, p string, diags *diag.Diagnostics) {
	if len(elems) == 0 {
		return
	}

	for i, elem := range elems {
		validateDynamicValue(attrPath, elem, fmt.Sprintf("%s/%d", p, i), diags)
	}
}

func validateObject(attrPath path.Path, elems map[string]attr.Value, p string, diags *diag.Diagnostics) {
	if len(elems) == 0 {
		return
	}
	for _, k := range slices.Sorted(maps.Keys(elems)) {
		snakeKey := strcase.ToSnake(k)
		if snakeKey != k {
			diags.AddAttributeError(attrPath, "Incorrect object key case", fmt.Sprintf("At location '%s/%s' the object key '%s' must be specified in snake_case as '%s'", p, k, k, snakeKey))
		}
		validateDynamicValue(attrPath, elems[k], fmt.Sprintf("%s/%s", p, k), diags)
	}
}
