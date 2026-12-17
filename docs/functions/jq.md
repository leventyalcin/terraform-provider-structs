---
page_title: "jq function - structs"
subcategory: ""
description: |-
  Run a jq query and return its single result.
---

# function: jq

Run a jq query and return its single result.

## Signature

```text
jq(value any, query string) any
```

## Example Usage

```terraform
locals {
  users = [
    { name = "amy", team = "dev", active = true },
    { name = "bob", team = "ops", active = false },
    { name = "cat", team = "ops", active = true },
  ]
}

provider::structs::jq(local.users, "[.[] | select(.active and .team == \"ops\") | .name]")
# ["cat"]

provider::structs::jq(jsondecode(file("${path.module}/config.json")), ".services | keys")
```

Returns `null` when the query produces nothing. A query that produces several results is an error: wrap it in `[ ... ]`
or use [`jq_all`](jq_all.md).

`now`, `input`, `debug` and similar functions are rejected and `$ENV` is empty, so results never change between plan and apply.
Queries time out after 5 seconds. Uses [gojq](https://github.com/itchyny/gojq).
