---
page_title: "index_by function - structs"
subcategory: ""
description: |-
  Turn a list of objects into a map keyed by an attribute.
---

# function: index_by

Turn a list of objects into a map keyed by an attribute.

## Signature

```text
index_by(list list(object), key string) object
```

## Example Usage

```terraform
variable "users" {
  default = [
    { name = "amy", team = "dev" },
    { name = "bob", team = "ops" },
  ]
}

resource "aws_iam_user" "this" {
  for_each = provider::structs::index_by(var.users, "name")
  name     = each.key
  tags     = { team = each.value.team }
}
```

Replaces `{ for u in var.users : u.name => u }`. `key` may be a dotted path such as `"meta.id"`; numbers and bools are converted to strings.
Duplicate keys are an error; use [`group_by`](group_by.md) to collect them.
