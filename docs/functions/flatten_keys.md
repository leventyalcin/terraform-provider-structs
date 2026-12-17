---
page_title: "flatten_keys function - structs"
subcategory: ""
description: |-
  Flatten a nested object into single-level keys.
---

# function: flatten_keys

Flatten a nested object into single-level keys.

## Signature

```text
flatten_keys(value any, separator string) object
```

## Example Usage

```terraform
locals {
  app = {
    db    = { host = "db.internal", port = 5432 }
    hosts = ["a", "b"]
  }
}

provider::structs::flatten_keys(local.app, ".")
# {
#   "db.host" = "db.internal"
#   "db.port" = 5432
#   "hosts.0" = "a"
#   "hosts.1" = "b"
# }
```

One SSM parameter per setting:

```terraform
resource "aws_ssm_parameter" "app" {
  for_each = provider::structs::flatten_keys(local.app, "/")
  name     = "/app/${each.key}"
  type     = "String"
  value    = tostring(each.value)
}
```

List elements use their index as a key segment. Empty objects and lists are kept as values. Reverse with [`unflatten_keys`](unflatten_keys.md).
