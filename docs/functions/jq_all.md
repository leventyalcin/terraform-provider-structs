---
page_title: "jq_all function - structs"
subcategory: ""
description: |-
  Run a jq query and return every result as a list.
---

# function: jq_all

Run a jq query and return every result as a list.

## Signature

```text
jq_all(value any, query string) list
```

## Example Usage

```terraform
provider::structs::jq_all([{ age = 40 }, { age = 30 }], ".[].age")
# [40, 30]
```

Same rules as [`jq`](jq.md), but always returns a list, empty when the query produces nothing.
