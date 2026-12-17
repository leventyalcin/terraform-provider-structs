package provider

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

// ---- deepmerge ----

type mergeOptions struct {
	Lists string // replace | append | unique
	Nulls string // overwrite | skip
	Empty string // keep | drop
}

var defaultMergeOptions = mergeOptions{Lists: "replace", Nulls: "overwrite", Empty: "keep"}

var mergeOptionValues = map[string][]string{
	"lists": {"replace", "append", "unique"},
	"nulls": {"overwrite", "skip"},
	"empty": {"keep", "drop"},
}

func parseMergeOptions(v any) (mergeOptions, error) {
	o := defaultMergeOptions
	if v == nil {
		return o, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return o, fmt.Errorf("options must be an object, e.g. { lists = \"append\" }")
	}
	for _, k := range sortedKeys(m) {
		allowed, known := mergeOptionValues[k]
		if !known {
			return o, fmt.Errorf("unknown option %q (valid: lists, nulls, empty)", k)
		}
		s, ok := m[k].(string)
		if !ok || !contains(allowed, s) {
			return o, fmt.Errorf("option %q must be one of %s", k, strings.Join(allowed, ", "))
		}
		switch k {
		case "lists":
			o.Lists = s
		case "nulls":
			o.Nulls = s
		case "empty":
			o.Empty = s
		}
	}
	return o, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// deepMerge merges values left to right; later values win.
func deepMerge(values []any, o mergeOptions) any {
	var out any = map[string]any{}
	for i, v := range values {
		if i == 0 {
			out = deepCopy(v)
			continue
		}
		out = mergeTwo(out, v, o)
	}
	if o.Empty == "drop" {
		out, _ = compact(out)
		if out == nil {
			out = map[string]any{}
		}
	}
	return out
}

func mergeTwo(a, b any, o mergeOptions) any {
	if b == nil {
		if o.Nulls == "skip" {
			return a
		}
		return nil
	}
	switch bv := b.(type) {
	case map[string]any:
		am, ok := a.(map[string]any)
		if !ok {
			return deepCopy(b)
		}
		out := make(map[string]any, len(am)+len(bv))
		for k, x := range am {
			out[k] = x
		}
		for k, y := range bv {
			if x, exists := out[k]; exists {
				out[k] = mergeTwo(x, y, o)
			} else if y != nil || o.Nulls != "skip" {
				out[k] = deepCopy(y)
			}
		}
		return out
	case []any:
		al, ok := a.([]any)
		if !ok || o.Lists == "replace" {
			return deepCopy(b)
		}
		out := append(append([]any{}, al...), bv...)
		if o.Lists == "unique" {
			uniq := []any{}
			for _, x := range out {
				dup := false
				for _, u := range uniq {
					if equal(x, u) {
						dup = true
						break
					}
				}
				if !dup {
					uniq = append(uniq, x)
				}
			}
			out = uniq
		}
		return out
	}
	return b
}

// compact removes nulls, empty strings, empty lists and empty maps recursively.
// It returns (nil, true) when the value itself is empty.
func compact(v any) (any, bool) {
	switch tv := v.(type) {
	case nil:
		return nil, true
	case string:
		return tv, tv == ""
	case map[string]any:
		out := map[string]any{}
		for k, x := range tv {
			if c, empty := compact(x); !empty {
				out[k] = c
			}
		}
		return out, len(out) == 0
	case []any:
		out := []any{}
		for _, x := range tv {
			if c, empty := compact(x); !empty {
				out = append(out, c)
			}
		}
		return out, len(out) == 0
	}
	return v, false
}

func deepCopy(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, x := range tv {
			out[k] = deepCopy(x)
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, x := range tv {
			out[i] = deepCopy(x)
		}
		return out
	}
	return v
}

// ---- flatten_keys / unflatten_keys ----

func flattenKeys(v any, sep string) (map[string]any, error) {
	if sep == "" {
		return nil, fmt.Errorf("separator must not be empty")
	}
	switch v.(type) {
	case map[string]any, []any:
	default:
		return nil, fmt.Errorf("input must be an object, map or list")
	}
	out := map[string]any{}
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		join := func(k string) string {
			if prefix == "" {
				return k
			}
			return prefix + sep + k
		}
		switch tv := v.(type) {
		case map[string]any:
			if len(tv) == 0 && prefix != "" {
				out[prefix] = tv
			}
			for k, x := range tv {
				walk(join(k), x)
			}
		case []any:
			if len(tv) == 0 && prefix != "" {
				out[prefix] = tv
			}
			for i, x := range tv {
				walk(join(strconv.Itoa(i)), x)
			}
		default:
			out[prefix] = v
		}
	}
	walk("", v)
	return out, nil
}

func unflattenKeys(in map[string]any, sep string) (any, error) {
	if sep == "" {
		return nil, fmt.Errorf("separator must not be empty")
	}
	root := map[string]any{}
	for _, key := range sortedKeys(in) {
		segs := strings.Split(key, sep)
		node := root
		for i, s := range segs {
			if i == len(segs)-1 {
				if _, exists := node[s]; exists {
					return nil, fmt.Errorf("key %q conflicts with another key", key)
				}
				node[s] = deepCopy(in[key])
				break
			}
			next, exists := node[s]
			if !exists {
				child := map[string]any{}
				node[s] = child
				node = child
				continue
			}
			child, ok := next.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("key %q conflicts with key %q", key, strings.Join(segs[:i+1], sep))
			}
			node = child
		}
	}
	return listify(root), nil
}

// listify turns maps whose keys are exactly 0..n-1 into lists.
func listify(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	for k, x := range m {
		m[k] = listify(x)
	}
	if len(m) == 0 {
		return m
	}
	list := make([]any, len(m))
	for k, x := range m {
		i, err := strconv.Atoi(k)
		if err != nil || i < 0 || i >= len(m) || strconv.Itoa(i) != k {
			return m
		}
		list[i] = x
	}
	return list
}

// ---- paths ----

func splitPath(p string) []string {
	if p == "" {
		return nil
	}
	return strings.Split(p, ".")
}

func getPath(v any, segs []string) (any, bool) {
	for _, s := range segs {
		switch tv := v.(type) {
		case map[string]any:
			x, ok := tv[s]
			if !ok {
				return nil, false
			}
			v = x
		case []any:
			i, err := strconv.Atoi(s)
			if err != nil || i < 0 || i >= len(tv) {
				return nil, false
			}
			v = tv[i]
		default:
			return nil, false
		}
	}
	return v, true
}

// ---- index_by / group_by ----

func keyString(v any) (string, error) {
	switch tv := v.(type) {
	case string:
		return tv, nil
	case bool:
		return strconv.FormatBool(tv), nil
	case *big.Float:
		return tv.Text('f', -1), nil
	case nil:
		return "", fmt.Errorf("is null")
	}
	return "", fmt.Errorf("must be a string, number or bool")
}

func itemKey(item any, i int, path string) (string, error) {
	v, ok := getPath(item, splitPath(path))
	if !ok {
		return "", fmt.Errorf("element %d has no %q", i, path)
	}
	k, err := keyString(v)
	if err != nil {
		return "", fmt.Errorf("element %d: %q %v", i, path, err)
	}
	return k, nil
}

func indexBy(list []any, path string) (map[string]any, error) {
	out := map[string]any{}
	for i, item := range list {
		k, err := itemKey(item, i, path)
		if err != nil {
			return nil, err
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("duplicate key %q at element %d (use group_by to collect duplicates)", k, i)
		}
		out[k] = item
	}
	return out, nil
}

func groupBy(list []any, path string) (map[string]any, error) {
	out := map[string]any{}
	for i, item := range list {
		k, err := itemKey(item, i, path)
		if err != nil {
			return nil, err
		}
		g, _ := out[k].([]any)
		out[k] = append(g, item)
	}
	return out, nil
}

// ---- order_by ----

func orderBy(list []any, path, direction string) ([]any, error) {
	if direction != "asc" && direction != "desc" {
		return nil, fmt.Errorf("direction must be \"asc\" or \"desc\", got %q", direction)
	}
	segs := splitPath(path)
	keys := make([]any, len(list))
	kind := ""
	for i, item := range list {
		v, _ := getPath(item, segs)
		k := ""
		switch v.(type) {
		case nil:
		case string:
			k = "string"
		case *big.Float:
			k = "number"
		case bool:
			k = "bool"
		default:
			return nil, fmt.Errorf("element %d: %q must be a string, number or bool", i, path)
		}
		if k != "" && kind != "" && k != kind {
			return nil, fmt.Errorf("element %d: %q is a %s, others are %s", i, path, k, kind)
		}
		if k != "" {
			kind = k
		}
		keys[i] = v
	}
	idx := make([]int, len(list))
	for i := range idx {
		idx[i] = i
	}
	less := func(a, b any) bool {
		switch av := a.(type) {
		case string:
			return av < b.(string)
		case *big.Float:
			return av.Cmp(b.(*big.Float)) < 0
		case bool:
			return !av && b.(bool)
		}
		return false
	}
	sort.SliceStable(idx, func(i, j int) bool {
		a, b := keys[idx[i]], keys[idx[j]]
		if a == nil || b == nil {
			return a != nil // nulls/missing always last
		}
		if direction == "desc" {
			return less(b, a)
		}
		return less(a, b)
	})
	out := make([]any, len(list))
	for i, j := range idx {
		out[i] = list[j]
	}
	return out, nil
}

// ---- pick / omit ----

// pick keeps only the given paths. Lists are handled element-wise.
func pick(v any, paths []string) any {
	if l, ok := v.([]any); ok {
		out := make([]any, len(l))
		for i, x := range l {
			out[i] = pick(x, paths)
		}
		return out
	}
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := map[string]any{}
	for _, p := range paths {
		segs := splitPath(p)
		x, ok := getPath(m, segs)
		if !ok || len(segs) == 0 {
			continue
		}
		node := out
		for _, s := range segs[:len(segs)-1] {
			child, ok := node[s].(map[string]any)
			if !ok {
				child = map[string]any{}
				node[s] = child
			}
			node = child
		}
		node[segs[len(segs)-1]] = deepCopy(x)
	}
	return out
}

// omit removes the given paths. Lists are handled element-wise.
func omit(v any, paths []string) any {
	if l, ok := v.([]any); ok {
		out := make([]any, len(l))
		for i, x := range l {
			out[i] = omit(x, paths)
		}
		return out
	}
	out := deepCopy(v)
	m, ok := out.(map[string]any)
	if !ok {
		return out
	}
	for _, p := range paths {
		segs := splitPath(p)
		if len(segs) == 0 {
			continue
		}
		parent, ok := getPath(m, segs[:len(segs)-1])
		if pm, isMap := parent.(map[string]any); ok && isMap {
			delete(pm, segs[len(segs)-1])
		}
	}
	return m
}

// ---- diff ----

func diff(a, b any) map[string]any {
	added, removed, changed := map[string]any{}, map[string]any{}, map[string]any{}
	join := func(prefix, k string) string {
		if prefix == "" {
			return k
		}
		return prefix + "." + k
	}
	var walk func(path string, a, b any)
	walk = func(path string, a, b any) {
		am, aIsMap := a.(map[string]any)
		bm, bIsMap := b.(map[string]any)
		if aIsMap && bIsMap {
			for k, x := range am {
				if y, ok := bm[k]; ok {
					walk(join(path, k), x, y)
				} else {
					removed[join(path, k)] = x
				}
			}
			for k, y := range bm {
				if _, ok := am[k]; !ok {
					added[join(path, k)] = y
				}
			}
			return
		}
		al, aIsList := a.([]any)
		bl, bIsList := b.([]any)
		if aIsList && bIsList {
			for i := 0; i < len(al) || i < len(bl); i++ {
				p := join(path, strconv.Itoa(i))
				switch {
				case i >= len(bl):
					removed[p] = al[i]
				case i >= len(al):
					added[p] = bl[i]
				default:
					walk(p, al[i], bl[i])
				}
			}
			return
		}
		if !equal(a, b) {
			changed[path] = map[string]any{"from": a, "to": b}
		}
	}
	walk("", a, b)
	return map[string]any{"added": added, "removed": removed, "changed": changed}
}
