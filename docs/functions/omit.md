---
page_title: "omit function - structs"
subcategory: ""
description: |-
  Remove the given keys.
---

# function: omit

Remove the given keys.

## Signature

```text
omit(value any, paths list(string)) any
```

## Example Usage

```terraform
locals {
  user = { name = "amy", password = "secret", meta = { id = 1, internal = true } }
}

provider::structs::omit(local.user, ["password", "meta.internal"])
# { name = "amy", meta = { id = 1 } }
```

Paths that do not exist are ignored. On a list of objects it applies to every element. Opposite of [`pick`](pick.md).
