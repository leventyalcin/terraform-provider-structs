package provider

import (
	"context"
	"math/big"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestToGoFromGo(t *testing.T) {
	ctx := context.Background()
	obj := types.ObjectValueMust(
		map[string]attr.Type{"s": types.StringType, "l": types.ListType{ElemType: types.NumberType}},
		map[string]attr.Value{
			"s": types.StringValue("x"),
			"l": types.ListValueMust(types.NumberType, []attr.Value{types.NumberValue(big.NewFloat(1))}),
		},
	)
	cases := []struct {
		in   attr.Value
		want any
	}{
		{types.StringNull(), nil},
		{types.DynamicValue(types.BoolValue(true)), true},
		{types.Int64Value(3), n(3)},
		{types.Int32Value(4), n(4)},
		{types.Float64Value(1.5), n(1.5)},
		{types.Float32Value(2.5), n(2.5)},
		{types.MapValueMust(types.StringType, map[string]attr.Value{"k": types.StringValue("v")}), m{"k": "v"}},
		{types.SetValueMust(types.StringType, []attr.Value{types.StringValue("a")}), l{"a"}},
		{types.TupleValueMust([]attr.Type{types.StringType}, []attr.Value{types.StringValue("a")}), l{"a"}},
		{obj, m{"s": "x", "l": l{n(1)}}},
	}
	for _, c := range cases {
		got, err := toGo(ctx, c.in)
		if err != nil || !equal(got, c.want) {
			t.Errorf("toGo(%v) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}

	for _, bad := range []attr.Value{
		types.StringUnknown(),
		types.ObjectValueMust(map[string]attr.Type{"u": types.StringType}, map[string]attr.Value{"u": types.StringUnknown()}),
		types.TupleValueMust([]attr.Type{types.StringType}, []attr.Value{types.StringUnknown()}),
	} {
		if _, err := toGo(ctx, bad); err == nil {
			t.Errorf("toGo(%v) expected unknown error", bad)
		}
	}

	// fromGo round trip, including jq-style ints and floats
	bi, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	for _, v := range []any{nil, true, "s", n(1), m{"a": l{n(1), "x", nil}}, l{}} {
		av, err := fromGo(v)
		if err != nil {
			t.Fatalf("fromGo(%v): %v", v, err)
		}
		back, err := toGo(ctx, av)
		if err != nil || !equal(back, v) {
			t.Errorf("roundtrip %v -> %v, %v", v, back, err)
		}
	}
	for v, want := range map[any]any{1: n(1), 2.5: n(2.5)} {
		av, _ := fromGo(v)
		back, _ := toGo(ctx, av)
		assertEqual(t, "numeric fromGo", back, want)
	}
	av, _ := fromGo(bi)
	back, _ := toGo(ctx, av)
	assertEqual(t, "big.Int fromGo", back, new(big.Float).SetInt(bi))

	if _, err := fromGo(struct{}{}); err == nil {
		t.Error("fromGo(struct) expected error")
	}
	if _, err := fromGo(m{"x": struct{}{}}); err == nil {
		t.Error("fromGo(nested struct) expected error")
	}
	if _, err := fromGo(l{struct{}{}}); err == nil {
		t.Error("fromGo(list struct) expected error")
	}
}
