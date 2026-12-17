terraform {
  required_providers {
    structs = {
      source = "leventyalcin/structs"
    }
  }
}

locals {
  defaults = { app = { replicas = 2, env = { LOG_LEVEL = "info" } } }
  prod     = { app = { replicas = 5, env = { REGION = "eu-west-1" } } }
}

output "config" {
  value = provider::structs::deepmerge([local.defaults, local.prod])
}
