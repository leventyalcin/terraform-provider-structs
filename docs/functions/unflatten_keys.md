---
page_title: "unflatten_keys function - structs"
subcategory: ""
description: |-
  Turn single-level keys back into a nested object.
---

# function: unflatten_keys

Turn single-level keys back into a nested object.

## Signature

```text
unflatten_keys(value map, separator string) object
```

## Example Usage

```terraform
provider::structs::unflatten_keys({
  "db.host" = "db.internal"
  "db.port" = 5432
  "hosts.0" = "a"
  "hosts.1" = "b"
}, ".")
# {
#   db    = { host = "db.internal", port = 5432 }
#   hosts = ["a", "b"]
# }
```

A level whose keys are exactly `0` to `n-1` becomes a list. Keys that collide, such as `"a"` and `"a.b"`, are an error.
Reverse of [`flatten_keys`](flatten_keys.md).
