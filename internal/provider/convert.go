package provider

import (
	"context"
	"fmt"
	"math/big"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Go-native representation used by all functions:
//   nil, bool, string, *big.Float, map[string]any, []any

// toGo converts a Terraform value into its Go-native form.
func toGo(ctx context.Context, v attr.Value) (any, error) {
	if v == nil || v.IsNull() {
		return nil, nil
	}
	if v.IsUnknown() {
		return nil, fmt.Errorf("value is not yet known")
	}
	switch tv := v.(type) {
	case basetypes.DynamicValue:
		return toGo(ctx, tv.UnderlyingValue())
	case basetypes.StringValue:
		return tv.ValueString(), nil
	case basetypes.BoolValue:
		return tv.ValueBool(), nil
	case basetypes.NumberValue:
		return new(big.Float).Copy(tv.ValueBigFloat()), nil
	case basetypes.Int64Value:
		return new(big.Float).SetInt64(tv.ValueInt64()), nil
	case basetypes.Int32Value:
		return new(big.Float).SetInt64(int64(tv.ValueInt32())), nil
	case basetypes.Float64Value:
		return big.NewFloat(tv.ValueFloat64()), nil
	case basetypes.Float32Value:
		return big.NewFloat(float64(tv.ValueFloat32())), nil
	case basetypes.ObjectValue:
		return mapToGo(ctx, tv.Attributes())
	case basetypes.MapValue:
		return mapToGo(ctx, tv.Elements())
	case basetypes.ListValue:
		return listToGo(ctx, tv.Elements())
	case basetypes.SetValue:
		return listToGo(ctx, tv.Elements())
	case basetypes.TupleValue:
		return listToGo(ctx, tv.Elements())
	}
	return nil, fmt.Errorf("unsupported value type %T", v)
}

func mapToGo(ctx context.Context, in map[string]attr.Value) (map[string]any, error) {
	out := make(map[string]any, len(in))
	for k, v := range in {
		g, err := toGo(ctx, v)
		if err != nil {
			return nil, err
		}
		out[k] = g
	}
	return out, nil
}

func listToGo(ctx context.Context, in []attr.Value) ([]any, error) {
	out := make([]any, len(in))
	for i, v := range in {
		g, err := toGo(ctx, v)
		if err != nil {
			return nil, err
		}
		out[i] = g
	}
	return out, nil
}

// fromGo converts a Go-native value back into a Terraform value.
// Maps become objects and slices become tuples, so mixed element types are preserved.
func fromGo(v any) (attr.Value, error) {
	switch tv := v.(type) {
	case nil:
		return types.StringNull(), nil
	case bool:
		return types.BoolValue(tv), nil
	case string:
		return types.StringValue(tv), nil
	case *big.Float:
		return types.NumberValue(tv), nil
	case int:
		return types.NumberValue(new(big.Float).SetInt64(int64(tv))), nil
	case float64:
		return types.NumberValue(big.NewFloat(tv)), nil
	case *big.Int:
		return types.NumberValue(new(big.Float).SetInt(tv)), nil
	case map[string]any:
		attrs := make(map[string]attr.Value, len(tv))
		attrTypes := make(map[string]attr.Type, len(tv))
		for k, e := range tv {
			av, err := fromGo(e)
			if err != nil {
				return nil, err
			}
			attrs[k] = av
			attrTypes[k] = av.Type(context.Background())
		}
		obj, diags := types.ObjectValue(attrTypes, attrs)
		if diags.HasError() {
			return nil, fmt.Errorf("building object: %v", diags)
		}
		return obj, nil
	case []any:
		elems := make([]attr.Value, len(tv))
		elemTypes := make([]attr.Type, len(tv))
		for i, e := range tv {
			av, err := fromGo(e)
			if err != nil {
				return nil, err
			}
			elems[i] = av
			elemTypes[i] = av.Type(context.Background())
		}
		tup, diags := types.TupleValue(elemTypes, elems)
		if diags.HasError() {
			return nil, fmt.Errorf("building tuple: %v", diags)
		}
		return tup, nil
	}
	return nil, fmt.Errorf("unsupported Go type %T", v)
}

// equal reports deep equality of two Go-native values.
func equal(a, b any) bool {
	switch av := a.(type) {
	case nil:
		return b == nil
	case *big.Float:
		bv, ok := b.(*big.Float)
		return ok && av.Cmp(bv) == 0
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, x := range av {
			y, ok := bv[k]
			if !ok || !equal(x, y) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !equal(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
