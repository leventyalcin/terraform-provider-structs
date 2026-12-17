package provider

import (
	"context"
	"fmt"
	"math/big"
	"reflect"
	"time"

	"github.com/itchyny/gojq"
)

const jqTimeout = 5 * time.Second

// Functions that would make results change between plan and apply, or have side effects.
var jqBlocked = map[string]bool{
	"now": true, "input": true, "inputs": true, "input_filename": true,
	"debug": true, "stderr": true, "halt": true, "halt_error": true, "input_line_number": true,
}

// jqCalledFuncs returns the names of all functions called anywhere in the query.
func jqCalledFuncs(q *gojq.Query) []string {
	var names []string
	funcType := reflect.TypeOf(gojq.Func{})
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Ptr, reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.Type() == funcType {
				names = append(names, v.FieldByName("Name").String())
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		}
	}
	walk(reflect.ValueOf(q))
	return names
}

func jqCompile(query string) (*gojq.Code, error) {
	q, err := gojq.Parse(query)
	if err != nil {
		return nil, fmt.Errorf("invalid jq query: %w", err)
	}
	for _, name := range jqCalledFuncs(q) {
		if jqBlocked[name] {
			return nil, fmt.Errorf("jq function %q is not allowed (results must not change between plan and apply)", name)
		}
	}
	code, err := gojq.Compile(q, gojq.WithEnvironLoader(func() []string { return nil }))
	if err != nil {
		return nil, fmt.Errorf("invalid jq query: %w", err)
	}
	return code, nil
}

// jqRun returns every result the query produces.
func jqRun(ctx context.Context, input any, query string) ([]any, error) {
	code, err := jqCompile(query)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, jqTimeout)
	defer cancel()

	results := []any{}
	iter := code.RunWithContext(ctx, toJQ(input))
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, isErr := v.(error); isErr {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("jq query timed out after %s", jqTimeout)
			}
			return nil, fmt.Errorf("jq: %w", err)
		}
		results = append(results, fromJQ(v))
	}
	return results, nil
}

// jqOne returns the single result of a query: null when it produces nothing,
// an error when it produces more than one.
func jqOne(ctx context.Context, input any, query string) (any, error) {
	res, err := jqRun(ctx, input, query)
	if err != nil {
		return nil, err
	}
	switch len(res) {
	case 0:
		return nil, nil
	case 1:
		return res[0], nil
	}
	return nil, fmt.Errorf("jq query produced %d results; use jq_all, or wrap the query in [ ... ]", len(res))
}

func toJQ(v any) any {
	switch tv := v.(type) {
	case *big.Float:
		if tv.IsInt() {
			if i, acc := tv.Int64(); acc == big.Exact {
				return int(i)
			}
			bi, _ := tv.Int(nil)
			return bi
		}
		f, _ := tv.Float64()
		return f
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, x := range tv {
			out[k] = toJQ(x)
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, x := range tv {
			out[i] = toJQ(x)
		}
		return out
	}
	return v
}

func fromJQ(v any) any {
	switch tv := v.(type) {
	case int:
		return new(big.Float).SetInt64(int64(tv))
	case float64:
		return big.NewFloat(tv)
	case *big.Int:
		return new(big.Float).SetInt(tv)
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, x := range tv {
			out[k] = fromJQ(x)
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, x := range tv {
			out[i] = fromJQ(x)
		}
		return out
	}
	return v
}
