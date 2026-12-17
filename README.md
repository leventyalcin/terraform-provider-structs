# terraform-provider-structs

Terraform / OpenTofu provider with functions for complex data structures that the built-in functions don't cover.

Requires Terraform 1.8+ or OpenTofu 1.7+.

## Functions

- [`deepmerge`](docs/functions/deepmerge.md): recursive merge, with options for lists, nulls and empty values
- [`flatten_keys`](docs/functions/flatten_keys.md) / [`unflatten_keys`](docs/functions/unflatten_keys.md): `{ a = { b = 1 } }` ↔ `{ "a.b" = 1 }`
- [`index_by`](docs/functions/index_by.md) / [`group_by`](docs/functions/group_by.md): list of objects → map keyed by an attribute, ready for `for_each`
- [`order_by`](docs/functions/order_by.md): sort a list of objects by an attribute
- [`pick`](docs/functions/pick.md) / [`omit`](docs/functions/omit.md): keep or remove keys, including nested paths
- [`jq`](docs/functions/jq.md) / [`jq_all`](docs/functions/jq_all.md): run jq queries
- [`diff`](docs/functions/diff.md): what was added, removed or changed between two values

## Usage

```hcl
terraform {
  required_providers {
    structs = {
      source = "leventyalcin/structs"
    }
  }
}

locals {
  config = provider::structs::deepmerge([
    { app = { replicas = 2, env = { LOG_LEVEL = "info" } } },
    { app = { replicas = 5, env = { REGION = "eu-west-1" } } },
  ])
  # { app = { replicas = 5, env = { LOG_LEVEL = "info", REGION = "eu-west-1" } } }
}
```

See [docs/](docs/) for every function.

## Development

```sh
make test      # unit + function tests
make cover     # fails below 90% coverage
make lint-md   # markdownlint
```

## Releasing

Push a `v*` tag. GoReleaser builds, signs and publishes a GitHub release.

## License

MPL-2.0
