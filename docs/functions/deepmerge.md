---
page_title: "deepmerge function - structs"
subcategory: ""
description: |-
  Recursively merge objects and maps.
---

# function: deepmerge

Recursively merge objects and maps.

## Signature

```text
deepmerge(values list, options object?) object
```

## Example Usage

```terraform
locals {
  defaults = {
    app = { replicas = 2, env = { LOG_LEVEL = "info" }, ports = [80] }
  }
  prod = {
    app = { replicas = 5, env = { REGION = "eu-west-1" } }
  }

  config = provider::structs::deepmerge([local.defaults, local.prod])
}

# local.config = {
#   app = {
#     replicas = 5
#     env      = { LOG_LEVEL = "info", REGION = "eu-west-1" }
#     ports    = [80]
#   }
# }
```

Values are merged left to right and later values win. Nested objects are merged key by key; lists and other values are replaced.
The built-in `merge()` only merges the top level, so `merge(local.defaults, local.prod).app.env` would lose `LOG_LEVEL`.

If any value is not known until apply, the whole result is `(known after apply)`.

## Options

Pass an object as the second argument to change how values are merged:

| Option  | Values                | Effect                                                         |
|---------|-----------------------|----------------------------------------------------------------|
| `lists` | `replace` (default)   | The later list replaces the earlier one                        |
|         | `append`              | Lists are concatenated                                         |
|         | `unique`              | Lists are concatenated, duplicates removed                     |
| `nulls` | `overwrite` (default) | A later `null` replaces the earlier value, like `merge()`      |
|         | `skip`                | A later `null` is ignored, useful with `optional()` attributes |
| `empty` | `keep` (default)      | Result is returned as is                                       |
|         | `drop`                | Nulls, `""`, `[]` and `{}` are removed from the result         |

```terraform
variable "overrides" {
  type = object({
    replicas = optional(number)
    tags     = optional(list(string), [])
  })
}

locals {
  defaults = { replicas = 2, tags = ["managed"] }

  # replicas stays 2 when the variable leaves it null; tags are combined
  config = provider::structs::deepmerge(
    [local.defaults, var.overrides],
    { lists = "unique", nulls = "skip" },
  )
}
```

Remove empty values from a single object:

```terraform
provider::structs::deepmerge([{ a = null, b = "", c = [], d = { e = {} }, f = 1 }], { empty = "drop" })
# { f = 1 }
```
