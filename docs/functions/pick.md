---
page_title: "pick function - structs"
subcategory: ""
description: |-
  Keep only the given keys.
---

# function: pick

Keep only the given keys.

## Signature

```text
pick(value any, paths list(string)) any
```

## Example Usage

```terraform
locals {
  user = { name = "amy", email = "amy@example.com", meta = { id = 1, internal = true } }
}

provider::structs::pick(local.user, ["name", "meta.id"])
# { name = "amy", meta = { id = 1 } }

# On a list of objects it applies to every element
provider::structs::pick([local.user], ["name"])
# [{ name = "amy" }]
```

Paths that do not exist are ignored. Opposite of [`omit`](omit.md).
