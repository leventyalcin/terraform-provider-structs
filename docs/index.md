---
page_title: "structs Provider"
subcategory: ""
description: |-
  Functions for merging, reshaping, querying and comparing complex data structures in Terraform and OpenTofu.
---

# structs Provider

Functions for merging, reshaping, querying and comparing complex data structures that the built-in functions don't cover.

Requires Terraform 1.8+ or OpenTofu 1.7+. Call as `provider::structs::<name>(...)`.

## Example Usage

```terraform
terraform {
  required_providers {
    structs = {
      source = "leventyalcin/structs"
    }
  }
}

locals {
  config = provider::structs::deepmerge([local.defaults, local.overrides])
}
```

The provider has no configuration and no resources.

## Functions

- [`deepmerge`](functions/deepmerge.md)
- [`flatten_keys`](functions/flatten_keys.md)
- [`unflatten_keys`](functions/unflatten_keys.md)
- [`index_by`](functions/index_by.md)
- [`group_by`](functions/group_by.md)
- [`order_by`](functions/order_by.md)
- [`pick`](functions/pick.md)
- [`omit`](functions/omit.md)
- [`jq`](functions/jq.md)
- [`jq_all`](functions/jq_all.md)
- [`diff`](functions/diff.md)
