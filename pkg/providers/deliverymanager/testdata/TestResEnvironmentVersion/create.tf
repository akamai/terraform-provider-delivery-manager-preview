terraform {
  required_version = ">= 1.2"
}

provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_environment_version" "test" {
  workspace_name   = "test-workspace"
  environment_name = "test-env"
  display_name     = "v1"
  description      = "Initial test version"

  origins = [
    {
      origin_name = "test-origin"
      options = {
        hostname    = "origin.example.com"
        base_path   = "/"
        origin_type = "CUSTOMER"
      }
    }
  ]

  default_rule_set = {
    default_settings_enabled = true
    default_settings = [
      {
        name = "setOriginTemplate"
        options = {
          origin_name = "test-origin"
        }
      }
    ]
    rules = [
      {
        name = "Default Rule"
        behaviors = [
          {
            name = "caching"
            options = {
              behavior = "MAX_AGE"
              ttl      = "1d"
            }
          }
        ]
      }
    ]
  }

  rule_set_order = [
    {
      enabled       = true
      namespace     = "INLINE_RULES"
      rule_set_name = "default-rule-set"
    }
  ]

  variable_overrides = [
    {
      variable_name  = "ORIGIN_HOSTNAME"
      variable_value = "prod-origin.example.com"
    }
  ]
}
