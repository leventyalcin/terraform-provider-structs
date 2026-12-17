package provider

import (
	"context"
	"math/big"
	"strings"
	"testing"
)

func TestJQ(t *testing.T) {
	ctx := context.Background()

	got, err := jqOne(ctx, people, `[.[] | select(.team == "ops") | .name]`)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, "select", got, l{"bob", "cat"})

	got, _ = jqOne(ctx, m{"a": n(1.5), "b": n(2)}, `.a + .b`)
	assertEqual(t, "float math", got, n(3.5))

	big1, _ := new(big.Float).SetString("123456789012345678901234567890")
	got, _ = jqOne(ctx, m{"x": big1}, `.x`)
	assertEqual(t, "big int roundtrip", got, new(big.Float).SetInt(func() *big.Int { i, _ := big1.Int(nil); return i }()))

	got, _ = jqOne(ctx, m{"a": n(1)}, `empty`)
	assertEqual(t, "empty is null", got, nil)

	got, _ = jqOne(ctx, m{"a": m{"b": true}}, `{x: .a.b, y: null}`)
	assertEqual(t, "object result", got, m{"x": true, "y": nil})

	all, err := jqRun(ctx, people, `.[].age`)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, "all", l(all), l{n(40), n(30), n(35)})

	if _, err := jqOne(ctx, people, `.[].age`); err == nil || !strings.Contains(err.Error(), "jq_all") {
		t.Errorf("expected multiple-results error, got %v", err)
	}

	errCases := map[string]string{
		`.[`:             "invalid jq query",
		`unknownfn`:      "invalid jq query",
		`error("boo")`:   "boo",
		`now`:            "not allowed",
		`[1] | map(now)`: "not allowed",
		`debug`:          "not allowed",
		`$ENV.HOME`:      "",
		`env.HOME`:       "",
		`input`:          "not allowed",
	}
	for q, want := range errCases {
		v, err := jqOne(ctx, m{}, q)
		if q == `$ENV.HOME` || q == `env.HOME` {
			if err != nil || v != nil {
				t.Errorf("$ENV must be empty, got %v, %v", v, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("jq(%q) err = %v, want containing %q", q, err, want)
		}
	}
}

func TestJQTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := jqRun(ctx, m{}, `def f: f; f`); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout error, got %v", err)
	}
}
