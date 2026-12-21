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

resource "akamai_deliverymanager_custom_rule_set" "team_a" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = "team-a"
}

resource "akamai_deliverymanager_custom_rule_set_version" "team_a_version" {
  workspace_name   = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name = data.akamai_deliverymanager_environment.production.environment_name
  rule_set_name    = akamai_deliverymanager_custom_rule_set.team_a.rule_set_name
  rules = [
    {
      name        = "team-a"
      description = "Team A rules"
      tags        = ["team-a"]
      criteria = [
        {
          name = "path"
          options = {
            values = ["/team-a"]
          }
        }
      ]
      behaviors = [
        {
          name = "caching"
          options = {
            behavior = "NO_STORE"
          }
        }
      ]
    }
  ]
}
