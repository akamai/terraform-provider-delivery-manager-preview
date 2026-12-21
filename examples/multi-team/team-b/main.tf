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

resource "akamai_deliverymanager_custom_rule_set" "team_b" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = "team-b"
}

resource "akamai_deliverymanager_custom_rule_set_version" "team_b_version" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = akamai_deliverymanager_custom_rule_set.team_b.rule_set_name
  rules = [
    {
      name        = "team-b"
      description = "Team B rules"
      tags        = ["team-b"]
      behaviors = [
        {
          name = "caching"
          options = {
            ttl = "365d"
          }
        }
      ],
      criteria = [
        {
          name = "path"
          options = {
            values = [
              "/team-b"
            ]
          }
        }
      ]
    }
  ]
}
