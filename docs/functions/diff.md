---
page_title: "diff function - structs"
subcategory: ""
description: |-
  Show what differs between two values.
---

# function: diff

Show what differs between two values.

## Signature

```text
diff(a any, b any) object
```

## Example Usage

Another team owns a feature-flags JSON in AWS SSM. Warn on every `plan` when it no longer matches what this module expects:

```terraform
data "aws_ssm_parameter" "flags" {
  name = "/app/feature-flags"
}

locals {
  expected = { payments = true, new_ui = false, region = "eu-west-1" }
  actual   = jsondecode(data.aws_ssm_parameter.flags.value)
  drift    = provider::structs::diff(local.expected, local.actual)
}

check "feature_flags" {
  assert {
    condition     = length(local.drift.changed) == 0 && length(local.drift.removed) == 0
    error_message = "Flags differ from expected: ${jsonencode(local.drift)}"
  }
}
```

Plan output when someone changed them:

```text
Warning: Check block assertion failed
Flags differ from expected: {"added":{},"changed":{"new_ui":{"from":false,"to":true}},"removed":{"region":"eu-west-1"}}
```

## Result

| Key       | Contains                                               |
|-----------|--------------------------------------------------------|
| `added`   | Paths only in `b`, with their value                    |
| `removed` | Paths only in `a`, with their value                    |
| `changed` | Paths in both with different values, as `{ from, to }` |

Paths are dotted, such as `"tags.team"`. List elements are compared by index, such as `"ports.0"`.
