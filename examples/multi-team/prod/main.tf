terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

data "akamai_deliverymanager_environment" "production" {
  workspace_name   = "multi-team"
  environment_name = "production"
}

data "akamai_deliverymanager_custom_rule_set" "team_a" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = "team-a"
}

data "akamai_deliverymanager_custom_rule_set" "team_b" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = "team-b"
}

resource "akamai_deliverymanager_environment_version" "production_version" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  origins = [
    {
      origin_name = "site-origin"
      options = {
        hostname  = "origin.example.com"
        base_path = ""
      }
    }
  ]
  default_rule_set = {
    default_settings = [
      {
        name = "cpCode",
        options = {
          value = {
            id = 7248
          }
        }
      },
      {
        name = "cachingTemplate"
        options = {
        }
      }
    ]
    rules = [
      {
        name = "custom rule"
        behaviors = [
          {
            name = "setOriginTemplate"
            options = {
              origin_name = "site-origin"
            }
          }
        ]
      }
    ]
  }
  rule_set_order = [
    {
      rule_set_name = "default-rule-set"
      namespace     = "INLINE_RULES"
      enabled       = true
    },
    {
      rule_set_name = data.akamai_deliverymanager_custom_rule_set.team_a.rule_set_name
      version       = data.akamai_deliverymanager_custom_rule_set.team_a.latest_version
      namespace     = "CUSTOM_RULES"
      enabled       = true
    },
    {
      rule_set_name = data.akamai_deliverymanager_custom_rule_set.team_b.rule_set_name
      version       = data.akamai_deliverymanager_custom_rule_set.team_b.latest_version
      namespace     = "CUSTOM_RULES"
      enabled       = true
    }
  ]
}
