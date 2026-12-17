---
page_title: "order_by function - structs"
subcategory: ""
description: |-
  Sort a list of objects by an attribute.
---

# function: order_by

Sort a list of objects by an attribute.

## Signature

```text
order_by(list list(object), key string, direction string?) list
```

## Example Usage

```terraform
locals {
  rules = [
    { name = "allow-web", priority = 200 },
    { name = "deny-all", priority = 4096 },
    { name = "allow-ssh", priority = 100 },
  ]
}

provider::structs::order_by(local.rules, "priority")
# [allow-ssh (100), allow-web (200), deny-all (4096)]

provider::structs::order_by(local.rules, "priority", "desc")
# [deny-all (4096), allow-web (200), allow-ssh (100)]
```

`direction` is `"asc"` (default) or `"desc"`. Numbers sort numerically and strings lexically; mixing them is an error.
Elements without the key go last. The sort is stable. `key` may be a dotted path.
