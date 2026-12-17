package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// simpleFunction adapts a name, definition and run callback into a function.Function.
type simpleFunction struct {
	name string
	def  function.Definition
	run  func(ctx context.Context, args *argReader) (any, *function.FuncError)
}

func (f simpleFunction) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = f.name
}

func (f simpleFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = f.def
}

func (f simpleFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	out, ferr := f.run(ctx, &argReader{ctx: ctx, req: req})
	if ferr != nil {
		resp.Error = ferr
		return
	}
	av, err := fromGo(out)
	if err != nil {
		resp.Error = function.NewFuncError(err.Error())
		return
	}
	resp.Error = resp.Result.Set(ctx, types.DynamicValue(av))
}

// argReader reads positional arguments as Go-native values.
type argReader struct {
	ctx context.Context
	req function.RunRequest
}

func (a *argReader) value(i int) (any, *function.FuncError) {
	var d types.Dynamic
	if ferr := a.req.Arguments.GetArgument(a.ctx, i, &d); ferr != nil {
		return nil, ferr
	}
	v, err := toGo(a.ctx, d)
	if err != nil {
		return nil, function.NewArgumentFuncError(int64(i), err.Error())
	}
	return v, nil
}

func (a *argReader) str(i int) (string, *function.FuncError) {
	var s string
	ferr := a.req.Arguments.GetArgument(a.ctx, i, &s)
	return s, ferr
}

func (a *argReader) strList(i int) ([]string, *function.FuncError) {
	var s []string
	ferr := a.req.Arguments.GetArgument(a.ctx, i, &s)
	return s, ferr
}

func (a *argReader) list(i int) ([]any, *function.FuncError) {
	v, ferr := a.value(i)
	if ferr != nil {
		return nil, ferr
	}
	l, ok := v.([]any)
	if !ok {
		return nil, function.NewArgumentFuncError(int64(i), "must be a list or tuple")
	}
	return l, nil
}

func (a *argReader) variadic(i int) ([]any, *function.FuncError) {
	var t types.Tuple
	if ferr := a.req.Arguments.GetArgument(a.ctx, i, &t); ferr != nil {
		return nil, ferr
	}
	v, err := toGo(a.ctx, t)
	if err != nil {
		return nil, function.NewArgumentFuncError(int64(i), err.Error())
	}
	l, _ := v.([]any)
	return l, nil
}

func argErr(i int, err error) *function.FuncError {
	return function.NewArgumentFuncError(int64(i), err.Error())
}

func dynParam(name, desc string) function.DynamicParameter {
	return function.DynamicParameter{Name: name, Description: desc}
}

func strParam(name, desc string) function.StringParameter {
	return function.StringParameter{Name: name, Description: desc}
}

func fn(name, summary, desc string, params []function.Parameter, variadic function.Parameter,
	run func(context.Context, *argReader) (any, *function.FuncError),
) func() function.Function {
	return func() function.Function {
		return simpleFunction{name: name, run: run, def: function.Definition{
			Summary:           summary,
			Description:       desc,
			Parameters:        params,
			VariadicParameter: variadic,
			Return:            function.DynamicReturn{},
		}}
	}
}

func runDeepMerge(_ context.Context, a *argReader) (any, *function.FuncError) {
	values, ferr := a.list(0)
	if ferr != nil {
		return nil, ferr
	}
	opts, ferr := a.variadic(1)
	if ferr != nil {
		return nil, ferr
	}
	o := defaultMergeOptions
	switch len(opts) {
	case 0:
	case 1:
		var err error
		if o, err = parseMergeOptions(opts[0]); err != nil {
			return nil, argErr(1, err)
		}
	default:
		return nil, function.NewArgumentFuncError(1, fmt.Sprintf("expected at most one options object, got %d", len(opts)))
	}
	return deepMerge(values, o), nil
}

func runKeyed(f func([]any, string) (map[string]any, error)) func(context.Context, *argReader) (any, *function.FuncError) {
	return func(_ context.Context, a *argReader) (any, *function.FuncError) {
		list, ferr := a.list(0)
		if ferr != nil {
			return nil, ferr
		}
		key, ferr := a.str(1)
		if ferr != nil {
			return nil, ferr
		}
		out, err := f(list, key)
		if err != nil {
			return nil, argErr(0, err)
		}
		return out, nil
	}
}

func runPaths(f func(any, []string) any) func(context.Context, *argReader) (any, *function.FuncError) {
	return func(_ context.Context, a *argReader) (any, *function.FuncError) {
		v, ferr := a.value(0)
		if ferr != nil {
			return nil, ferr
		}
		paths, ferr := a.strList(1)
		if ferr != nil {
			return nil, ferr
		}
		return f(v, paths), nil
	}
}

func runJQ(all bool) func(context.Context, *argReader) (any, *function.FuncError) {
	return func(ctx context.Context, a *argReader) (any, *function.FuncError) {
		v, ferr := a.value(0)
		if ferr != nil {
			return nil, ferr
		}
		q, ferr := a.str(1)
		if ferr != nil {
			return nil, ferr
		}
		var out any
		var err error
		if all {
			var res []any
			res, err = jqRun(ctx, v, q)
			out = res
		} else {
			out, err = jqOne(ctx, v, q)
		}
		if err != nil {
			return nil, argErr(1, err)
		}
		return out, nil
	}
}

func providerFunctions() []func() function.Function {
	value := dynParam("value", "Any object, map or list.")
	sep := strParam("separator", "Key separator, e.g. \".\", \"/\" or \"_\".")
	listParam := dynParam("list", "List of objects.")
	keyParam := strParam("key", "Attribute to use. Dotted paths such as \"meta.name\" reach into nested objects.")
	pathsParam := function.ListParameter{Name: "paths", ElementType: types.StringType, Description: "Keys or dotted paths such as \"spec.replicas\"."}
	query := strParam("query", "jq query, e.g. \".items[] | select(.enabled)\".")

	return []func() function.Function{
		fn("deepmerge", "Recursively merge objects and maps",
			"Merges the values in the list left to right; later values win. Nested objects are merged, lists and other values are replaced. "+
				"An optional second argument changes this: "+
				"`lists` = `replace` (default), `append` or `unique`; "+
				"`nulls` = `overwrite` (default) or `skip` (null never replaces a value); "+
				"`empty` = `keep` (default) or `drop` (remove nulls, `\"\"`, `[]` and `{}` from the result).",
			[]function.Parameter{dynParam("values", "List of objects or maps to merge, e.g. [local.defaults, var.overrides].")},
			dynParam("options", "Optional object such as { lists = \"append\", nulls = \"skip\" }."),
			runDeepMerge),

		fn("flatten_keys", "Flatten a nested object into single-level keys",
			"`{ a = { b = 1 } }` becomes `{ \"a.b\" = 1 }`. List elements use their index as a key segment.",
			[]function.Parameter{value, sep}, nil,
			func(_ context.Context, a *argReader) (any, *function.FuncError) {
				v, ferr := a.value(0)
				if ferr != nil {
					return nil, ferr
				}
				s, ferr := a.str(1)
				if ferr != nil {
					return nil, ferr
				}
				out, err := flattenKeys(v, s)
				if err != nil {
					return nil, argErr(0, err)
				}
				return out, nil
			}),

		fn("unflatten_keys", "Turn single-level keys back into a nested object",
			"`{ \"a.b\" = 1 }` becomes `{ a = { b = 1 } }`. Levels whose keys are exactly `0`..`n-1` become lists.",
			[]function.Parameter{dynParam("value", "Map or object with flattened keys."), sep}, nil,
			func(_ context.Context, a *argReader) (any, *function.FuncError) {
				v, ferr := a.value(0)
				if ferr != nil {
					return nil, ferr
				}
				m, ok := v.(map[string]any)
				if !ok {
					return nil, function.NewArgumentFuncError(0, "must be a map or object")
				}
				s, ferr := a.str(1)
				if ferr != nil {
					return nil, ferr
				}
				out, err := unflattenKeys(m, s)
				if err != nil {
					return nil, argErr(0, err)
				}
				return out, nil
			}),

		fn("index_by", "Turn a list of objects into a map keyed by an attribute",
			"Returns an object keyed by each element's `key` value, ready for `for_each`. Duplicate keys are an error; use `group_by` for those.",
			[]function.Parameter{listParam, keyParam}, nil, runKeyed(indexBy)),

		fn("group_by", "Group a list of objects by an attribute",
			"Returns an object whose keys are the distinct `key` values and whose values are lists of matching elements, in original order.",
			[]function.Parameter{listParam, keyParam}, nil, runKeyed(groupBy)),

		fn("order_by", "Sort a list of objects by an attribute",
			"Sorts by `key` ascending, or descending when `\"desc\"` is passed as the third argument. "+
				"Numbers sort numerically, strings lexically. Elements missing the key go last. The sort is stable.",
			[]function.Parameter{listParam, keyParam},
			strParam("direction", "Optional: \"asc\" (default) or \"desc\"."),
			func(_ context.Context, a *argReader) (any, *function.FuncError) {
				list, ferr := a.list(0)
				if ferr != nil {
					return nil, ferr
				}
				key, ferr := a.str(1)
				if ferr != nil {
					return nil, ferr
				}
				var dirs []string
				if ferr := a.req.Arguments.GetArgument(a.ctx, 2, &dirs); ferr != nil {
					return nil, ferr
				}
				dir := "asc"
				switch len(dirs) {
				case 0:
				case 1:
					dir = dirs[0]
				default:
					return nil, function.NewArgumentFuncError(2, fmt.Sprintf("expected at most one direction, got %d", len(dirs)))
				}
				out, err := orderBy(list, key, dir)
				if err != nil {
					return nil, function.NewFuncError(err.Error())
				}
				return out, nil
			}),

		fn("pick", "Keep only the given keys",
			"Returns a copy with only the listed keys or dotted paths. Given a list of objects, applies to each element. Missing paths are ignored.",
			[]function.Parameter{value, pathsParam}, nil, runPaths(pick)),

		fn("omit", "Remove the given keys",
			"Returns a copy without the listed keys or dotted paths. Given a list of objects, applies to each element. Missing paths are ignored.",
			[]function.Parameter{value, pathsParam}, nil, runPaths(omit)),

		fn("jq", "Run a jq query and return its single result",
			"Returns the query's result, or null when it produces none. Errors when it produces more than one; use `jq_all` for that. "+
				"`now`, `env`, `input` and similar functions are disabled so results stay the same between plan and apply.",
			[]function.Parameter{value, query}, nil, runJQ(false)),

		fn("jq_all", "Run a jq query and return all results as a list",
			"Like `jq`, but always returns a list of every result the query produces.",
			[]function.Parameter{value, query}, nil, runJQ(true)),

		fn("diff", "Show what differs between two values",
			"Returns `{ added, removed, changed }`, each keyed by dotted path. `changed` entries are `{ from, to }`. List elements are compared by index.",
			[]function.Parameter{dynParam("a", "The original value."), dynParam("b", "The new value.")}, nil,
			func(_ context.Context, a *argReader) (any, *function.FuncError) {
				x, ferr := a.value(0)
				if ferr != nil {
					return nil, ferr
				}
				y, ferr := a.value(1)
				if ferr != nil {
					return nil, ferr
				}
				return diff(x, y), nil
			}),
	}
}
