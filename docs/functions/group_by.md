---
page_title: "group_by function - structs"
subcategory: ""
description: |-
  Group a list of objects by an attribute.
---

# function: group_by

Group a list of objects by an attribute.

## Signature

```text
group_by(list list(object), key string) object
```

## Example Usage

```terraform
locals {
  users = [
    { name = "amy", team = "dev" },
    { name = "bob", team = "ops" },
    { name = "cat", team = "ops" },
  ]
}

provider::structs::group_by(local.users, "team")
# {
#   dev = [{ name = "amy", team = "dev" }]
#   ops = [{ name = "bob", team = "ops" }, { name = "cat", team = "ops" }]
# }
```

Elements keep their original order inside each group. `key` may be a dotted path. Use [`index_by`](index_by.md) when keys are unique.
