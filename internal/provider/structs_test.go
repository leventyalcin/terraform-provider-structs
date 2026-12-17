package provider

import (
	"math/big"
	"reflect"
	"strings"
	"testing"
)

func n(f float64) *big.Float { return big.NewFloat(f) }

type m = map[string]any
type l = []any

func assertEqual(t *testing.T, name string, got, want any) {
	t.Helper()
	if !equal(got, want) {
		t.Errorf("%s:\n got  %#v\n want %#v", name, got, want)
	}
}

func TestParseMergeOptions(t *testing.T) {
	o, err := parseMergeOptions(nil)
	if err != nil || o != defaultMergeOptions {
		t.Fatalf("nil options = %+v, %v", o, err)
	}
	o, err = parseMergeOptions(m{"lists": "unique", "nulls": "skip", "empty": "drop"})
	if err != nil || o != (mergeOptions{"unique", "skip", "drop"}) {
		t.Fatalf("got %+v, %v", o, err)
	}
	for _, bad := range []any{"x", m{"foo": "bar"}, m{"lists": "merge"}, m{"nulls": n(1)}} {
		if _, err := parseMergeOptions(bad); err == nil {
			t.Errorf("parseMergeOptions(%v) expected error", bad)
		}
	}
}

func TestDeepMerge(t *testing.T) {
	base := m{"a": m{"x": n(1), "list": l{"p"}, "keep": "k"}, "s": "base"}
	over := m{"a": m{"x": n(2), "list": l{"p", "q"}, "nul": nil}, "s": nil}

	assertEqual(t, "default", deepMerge(l{base, over}, defaultMergeOptions),
		m{"a": m{"x": n(2), "list": l{"p", "q"}, "keep": "k", "nul": nil}, "s": nil})

	assertEqual(t, "append+skip", deepMerge(l{base, over}, mergeOptions{"append", "skip", "keep"}),
		m{"a": m{"x": n(2), "list": l{"p", "p", "q"}, "keep": "k"}, "s": "base"})

	assertEqual(t, "unique", deepMerge(l{base, over}, mergeOptions{"unique", "skip", "keep"}),
		m{"a": m{"x": n(2), "list": l{"p", "q"}, "keep": "k"}, "s": "base"})

	assertEqual(t, "drop empty", deepMerge(l{m{"a": nil, "b": "", "c": l{}, "d": m{"e": m{}}, "f": n(1), "g": l{nil, "x"}}}, mergeOptions{"replace", "overwrite", "drop"}),
		m{"f": n(1), "g": l{"x"}})

	assertEqual(t, "all empty", deepMerge(l{m{"a": nil}}, mergeOptions{"replace", "overwrite", "drop"}), m{})
	assertEqual(t, "no args", deepMerge(nil, defaultMergeOptions), m{})
	assertEqual(t, "map replaces scalar", deepMerge(l{m{"a": "s"}, m{"a": m{"b": n(1)}}}, defaultMergeOptions), m{"a": m{"b": n(1)}})
	assertEqual(t, "scalar replaces map", deepMerge(l{m{"a": m{"b": n(1)}}, m{"a": "s"}}, defaultMergeOptions), m{"a": "s"})
	assertEqual(t, "list replaces scalar", deepMerge(l{m{"a": "s"}, m{"a": l{"x"}}}, mergeOptions{"append", "overwrite", "keep"}), m{"a": l{"x"}})
	assertEqual(t, "three way", deepMerge(l{m{"a": n(1)}, m{"b": n(2)}, m{"a": n(3)}}, defaultMergeOptions), m{"a": n(3), "b": n(2)})

	// inputs are not mutated
	assertEqual(t, "base untouched", base, m{"a": m{"x": n(1), "list": l{"p"}, "keep": "k"}, "s": "base"})
}

func TestFlattenUnflatten(t *testing.T) {
	in := m{"a": m{"b": n(1), "c": l{"x", m{"d": true}}}, "e": m{}, "f": l{}, "g": nil}
	flat, err := flattenKeys(in, ".")
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, "flatten", flat, m{"a.b": n(1), "a.c.0": "x", "a.c.1.d": true, "e": m{}, "f": l{}, "g": nil})

	back, err := unflattenKeys(flat, ".")
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, "roundtrip", back, in)

	flatSlash, _ := flattenKeys(m{"app": m{"db": "x"}}, "/")
	assertEqual(t, "slash", flatSlash, m{"app/db": "x"})

	topList, _ := flattenKeys(l{"a", "b"}, "_")
	assertEqual(t, "top list", topList, m{"0": "a", "1": "b"})

	notList, _ := unflattenKeys(m{"a.0": "x", "a.2": "y"}, ".")
	assertEqual(t, "gap stays map", notList, m{"a": m{"0": "x", "2": "y"}})

	padded, _ := unflattenKeys(m{"a.00": "x"}, ".")
	assertEqual(t, "padded index stays map", padded, m{"a": m{"00": "x"}})

	for _, c := range []struct {
		v   any
		sep string
	}{{"str", "."}, {m{}, ""}} {
		if _, err := flattenKeys(c.v, c.sep); err == nil {
			t.Errorf("flattenKeys(%v, %q) expected error", c.v, c.sep)
		}
	}
	for _, c := range []m{{"a": n(1), "a.b": n(2)}, {"a.b": n(2), "a.b.c": n(3)}} {
		if _, err := unflattenKeys(c, "."); err == nil {
			t.Errorf("unflattenKeys(%v) expected conflict error", c)
		}
	}
	if _, err := unflattenKeys(m{}, ""); err == nil {
		t.Error("expected empty separator error")
	}
}

var people = l{
	m{"name": "bob", "team": "ops", "age": n(40), "meta": m{"id": n(2)}},
	m{"name": "amy", "team": "dev", "age": n(30), "meta": m{"id": n(1)}},
	m{"name": "cat", "team": "ops", "age": n(35), "meta": m{"id": n(3)}},
}

func names(list []any) []string {
	out := []string{}
	for _, x := range list {
		out = append(out, x.(m)["name"].(string))
	}
	return out
}

func TestIndexGroupBy(t *testing.T) {
	idx, err := indexBy(people, "name")
	if err != nil || len(idx) != 3 || idx["amy"].(m)["team"] != "dev" {
		t.Fatalf("indexBy = %v, %v", idx, err)
	}
	byID, err := indexBy(people, "meta.id")
	if err != nil || byID["2"].(m)["name"] != "bob" {
		t.Fatalf("indexBy nested number = %v, %v", byID, err)
	}
	byBool, err := indexBy(l{m{"on": true}, m{"on": false}}, "on")
	if err != nil || len(byBool) != 2 || byBool["true"] == nil {
		t.Fatalf("indexBy bool = %v, %v", byBool, err)
	}
	if _, err := indexBy(people, "team"); err == nil || !strings.Contains(err.Error(), "group_by") {
		t.Errorf("expected duplicate error, got %v", err)
	}
	for _, bad := range []l{{m{"x": n(1)}}, {m{"name": nil}}, {m{"name": l{}}}, {"scalar"}} {
		if _, err := indexBy(bad, "name"); err == nil {
			t.Errorf("indexBy(%v) expected error", bad)
		}
	}

	g, err := groupBy(people, "team")
	if err != nil || !reflect.DeepEqual(names(g["ops"].([]any)), []string{"bob", "cat"}) || len(g["dev"].([]any)) != 1 {
		t.Fatalf("groupBy = %v, %v", g, err)
	}
	if _, err := groupBy(l{m{}}, "team"); err == nil {
		t.Error("groupBy expected missing key error")
	}
}

func TestOrderBy(t *testing.T) {
	cases := []struct {
		path, dir string
		want      []string
	}{
		{"age", "asc", []string{"amy", "cat", "bob"}},
		{"age", "desc", []string{"bob", "cat", "amy"}},
		{"name", "asc", []string{"amy", "bob", "cat"}},
		{"meta.id", "desc", []string{"cat", "bob", "amy"}},
		{"team", "asc", []string{"amy", "bob", "cat"}}, // stable within "ops"
	}
	for _, c := range cases {
		got, err := orderBy(people, c.path, c.dir)
		if err != nil || !reflect.DeepEqual(names(got), c.want) {
			t.Errorf("orderBy(%s,%s) = %v, %v; want %v", c.path, c.dir, names(got), err, c.want)
		}
	}

	withMissing := l{m{"name": "x"}, m{"name": "y", "p": n(2)}, m{"name": "z", "p": n(1)}}
	for _, dir := range []string{"asc", "desc"} {
		got, _ := orderBy(withMissing, "p", dir)
		if names(got)[2] != "x" {
			t.Errorf("missing key should sort last (%s): %v", dir, names(got))
		}
	}

	bools, _ := orderBy(l{m{"name": "t", "b": true}, m{"name": "f", "b": false}}, "b", "asc")
	if !reflect.DeepEqual(names(bools), []string{"f", "t"}) {
		t.Errorf("bool order = %v", names(bools))
	}

	for _, c := range []struct {
		list l
		dir  string
	}{
		{people, "up"},
		{l{m{"p": "a"}, m{"p": n(1)}}, "asc"},
		{l{m{"p": l{}}}, "asc"},
	} {
		if _, err := orderBy(c.list, "p", c.dir); err == nil {
			t.Errorf("orderBy(%v, %s) expected error", c.list, c.dir)
		}
	}
}

func TestPickOmit(t *testing.T) {
	v := m{"a": m{"b": n(1), "c": n(2)}, "d": "x", "e": l{n(1)}}
	assertEqual(t, "pick", pick(v, []string{"a.b", "d", "missing", "d.deeper", ""}), m{"a": m{"b": n(1)}, "d": "x"})
	assertEqual(t, "pick same parent", pick(v, []string{"a.b", "a.c"}), m{"a": m{"b": n(1), "c": n(2)}})
	assertEqual(t, "omit", omit(v, []string{"a.c", "e", "missing.path", ""}), m{"a": m{"b": n(1)}, "d": "x"})
	assertEqual(t, "omit untouched", v, m{"a": m{"b": n(1), "c": n(2)}, "d": "x", "e": l{n(1)}})

	assertEqual(t, "pick list", pick(people, []string{"name"}), l{m{"name": "bob"}, m{"name": "amy"}, m{"name": "cat"}})
	assertEqual(t, "omit list", omit(l{m{"a": n(1), "b": n(2)}}, []string{"b"}), l{m{"a": n(1)}})
	assertEqual(t, "pick scalar", pick("s", []string{"a"}), "s")
	assertEqual(t, "omit scalar", omit("s", []string{"a"}), "s")
}

func TestDiff(t *testing.T) {
	a := m{"name": "api", "replicas": n(2), "tags": m{"env": "dev"}, "ports": l{n(80), n(443)}, "old": true}
	b := m{"name": "api", "replicas": n(3), "tags": m{"env": "dev", "team": "x"}, "ports": l{n(8080)}, "new": nil}

	assertEqual(t, "diff", diff(a, b), m{
		"added":   m{"tags.team": "x", "new": nil},
		"removed": m{"old": true, "ports.1": n(443)},
		"changed": m{"replicas": m{"from": n(2), "to": n(3)}, "ports.0": m{"from": n(80), "to": n(8080)}},
	})
	assertEqual(t, "equal", diff(a, a), m{"added": m{}, "removed": m{}, "changed": m{}})
	assertEqual(t, "list grows", diff(l{n(1)}, l{n(1), n(2)}), m{"added": m{"1": n(2)}, "removed": m{}, "changed": m{}})
	assertEqual(t, "type change", diff(m{"a": m{"b": n(1)}}, m{"a": "s"}),
		m{"added": m{}, "removed": m{}, "changed": m{"a": m{"from": m{"b": n(1)}, "to": "s"}}})
	assertEqual(t, "root scalar", diff("x", "y"), m{"added": m{}, "removed": m{}, "changed": m{"": m{"from": "x", "to": "y"}}})
}

func TestEqual(t *testing.T) {
	trues := [][2]any{{nil, nil}, {"a", "a"}, {n(1), n(1)}, {true, true}, {l{n(1)}, l{n(1)}}, {m{"a": nil}, m{"a": nil}}}
	falses := [][2]any{{nil, "a"}, {n(1), "1"}, {n(1), n(2)}, {l{n(1)}, l{n(1), n(2)}}, {l{n(1)}, l{n(2)}}, {m{"a": n(1)}, m{"b": n(1)}}, {m{}, l{}}, {l{}, m{}}}
	for _, c := range trues {
		if !equal(c[0], c[1]) {
			t.Errorf("equal(%v, %v) = false", c[0], c[1])
		}
	}
	for _, c := range falses {
		if equal(c[0], c[1]) {
			t.Errorf("equal(%v, %v) = true", c[0], c[1])
		}
	}
}
