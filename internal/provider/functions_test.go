package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"structs": providerserver.NewProtocol6WithError(New("test")()),
}

const testLocals = `
locals {
  base  = { app = { replicas = 2, tags = ["a"], env = { LOG = "info" } }, keep = "x" }
  over  = { app = { replicas = 3, tags = ["b"], env = { DEBUG = "1" } } }
  users = [
    { name = "bob", team = "ops", age = 40 },
    { name = "amy", team = "dev", age = 30 },
    { name = "cat", team = "ops", age = 35 },
  ]
}
`

func testCase(steps ...resource.TestStep) resource.TestCase {
	return resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	}
}

func str(s string) knownvalue.Check { return knownvalue.StringExact(s) }
func num(i int64) knownvalue.Check  { return knownvalue.Int64Exact(i) }
func strs(s ...string) knownvalue.Check {
	c := make([]knownvalue.Check, len(s))
	for i, x := range s {
		c[i] = str(x)
	}
	return knownvalue.ListExact(c)
}

func TestAccFunctions(t *testing.T) {
	resource.UnitTest(t, testCase(resource.TestStep{
		Config: testLocals + `
output "merge"      { value = provider::structs::deepmerge([local.base, local.over]) }
output "merge_with" { value = provider::structs::deepmerge([local.base, local.over], { lists = "append" }).app.tags }
output "compact"    { value = provider::structs::deepmerge([{ a = null, b = "", c = [], f = 1 }], { empty = "drop" }) }
output "flat"       { value = provider::structs::flatten_keys(local.base, "/") }
output "unflat"     { value = provider::structs::unflatten_keys({ "a.b" = 1, "a.c.0" = "x" }, ".") }
output "index"      { value = keys(provider::structs::index_by(local.users, "name")) }
output "group"      { value = length(provider::structs::group_by(local.users, "team").ops) }
output "order"      { value = [for u in provider::structs::order_by(local.users, "age") : u.name] }
output "order_desc" { value = [for u in provider::structs::order_by(local.users, "age", "desc") : u.name] }
output "pick"       { value = provider::structs::pick(local.users, ["name"])[0] }
output "omit"       { value = provider::structs::omit(local.base, ["app", "missing"]) }
output "jq"         { value = provider::structs::jq(local.users, "[.[] | select(.team == \"ops\") | .name]") }
output "jq_all"     { value = provider::structs::jq_all(local.users, ".[].age") }
output "diff"       { value = provider::structs::diff(local.base, provider::structs::deepmerge([local.base, local.over])) }
`,
		ConfigStateChecks: []statecheck.StateCheck{
			statecheck.ExpectKnownOutputValue("merge", knownvalue.ObjectExact(map[string]knownvalue.Check{
				"keep": str("x"),
				"app": knownvalue.ObjectExact(map[string]knownvalue.Check{
					"replicas": num(3),
					"tags":     strs("b"),
					"env":      knownvalue.ObjectExact(map[string]knownvalue.Check{"LOG": str("info"), "DEBUG": str("1")}),
				}),
			})),
			statecheck.ExpectKnownOutputValue("merge_with", strs("a", "b")),
			statecheck.ExpectKnownOutputValue("compact", knownvalue.ObjectExact(map[string]knownvalue.Check{"f": num(1)})),
			statecheck.ExpectKnownOutputValue("flat", knownvalue.ObjectExact(map[string]knownvalue.Check{
				"app/replicas": num(2), "app/tags/0": str("a"), "app/env/LOG": str("info"), "keep": str("x"),
			})),
			statecheck.ExpectKnownOutputValue("unflat", knownvalue.ObjectExact(map[string]knownvalue.Check{
				"a": knownvalue.ObjectExact(map[string]knownvalue.Check{"b": num(1), "c": strs("x")}),
			})),
			statecheck.ExpectKnownOutputValue("index", strs("amy", "bob", "cat")),
			statecheck.ExpectKnownOutputValue("group", num(2)),
			statecheck.ExpectKnownOutputValue("order", strs("amy", "cat", "bob")),
			statecheck.ExpectKnownOutputValue("order_desc", strs("bob", "cat", "amy")),
			statecheck.ExpectKnownOutputValue("pick", knownvalue.ObjectExact(map[string]knownvalue.Check{"name": str("bob")})),
			statecheck.ExpectKnownOutputValue("omit", knownvalue.ObjectExact(map[string]knownvalue.Check{"keep": str("x")})),
			statecheck.ExpectKnownOutputValue("jq", strs("bob", "cat")),
			statecheck.ExpectKnownOutputValue("jq_all", knownvalue.ListExact([]knownvalue.Check{num(40), num(30), num(35)})),
			statecheck.ExpectKnownOutputValue("diff", knownvalue.ObjectExact(map[string]knownvalue.Check{
				"added":   knownvalue.ObjectExact(map[string]knownvalue.Check{"app.env.DEBUG": str("1")}),
				"removed": knownvalue.ObjectExact(map[string]knownvalue.Check{}),
				"changed": knownvalue.ObjectExact(map[string]knownvalue.Check{
					"app.replicas": knownvalue.ObjectExact(map[string]knownvalue.Check{"from": num(2), "to": num(3)}),
					"app.tags.0":   knownvalue.ObjectExact(map[string]knownvalue.Check{"from": str("a"), "to": str("b")}),
				}),
			})),
		},
	}))
}

func TestAccFunctions_errors(t *testing.T) {
	cases := map[string]string{
		`provider::structs::deepmerge([{}], { lists = "zip" })`:          `must\s+be\s+one\s+of`,
		`provider::structs::deepmerge([{}], "nope")`:                     `must\s+be\s+an\s+object`,
		`provider::structs::deepmerge([{}], {}, {})`:                     `at\s+most\s+one`,
		`provider::structs::deepmerge({ a = 1 }, {})`:                    `must\s+be\s+a\s+list`,
		`provider::structs::flatten_keys("scalar", ".")`:                 `must\s+be\s+an\s+object`,
		`provider::structs::unflatten_keys(["x"], ".")`:                  `must\s+be\s+a\s+map`,
		`provider::structs::unflatten_keys({ "a" = 1, "a.b" = 2 }, ".")`: `conflicts`,
		`provider::structs::index_by([{ n = "a" }, { n = "a" }], "n")`:   `duplicate\s+key`,
		`provider::structs::index_by("nope", "n")`:                       `must\s+be\s+a\s+list`,
		`provider::structs::group_by([{ x = 1 }], "n")`:                  `has\s+no`,
		`provider::structs::order_by([{ n = 1 }], "n", "sideways")`:      `direction`,
		`provider::structs::order_by([{ n = 1 }], "n", "asc", "desc")`:   `at\s+most\s+one`,
		`provider::structs::order_by([{ n = 1 }, { n = "a" }], "n")`:     `others\s+are`,
		`provider::structs::jq({}, ".[")`:                                `invalid\s+jq\s+query`,
		`provider::structs::jq([1, 2], ".[]")`:                           `jq_all`,
		`provider::structs::jq({}, "now")`:                               `not\s+allowed`,
		`provider::structs::flatten_keys({ a = 1 }, "")`:                 `separator`,
	}
	for expr, pattern := range cases {
		t.Run(expr, func(t *testing.T) {
			resource.UnitTest(t, testCase(resource.TestStep{
				Config:      `output "x" { value = ` + expr + ` }`,
				ExpectError: regexp.MustCompile(pattern),
			}))
		})
	}
}
