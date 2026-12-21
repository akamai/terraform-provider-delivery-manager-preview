terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

resource "akamai_deliverymanager_workspace" "ruleset" {
  workspace_name   = "ruleset"
  product_id       = "Web_App_Accel"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example Service to test custom ruleset"
}

resource "akamai_deliverymanager_environment" "sqa2" {
  workspace_name   = akamai_deliverymanager_workspace.ruleset.workspace_name
  environment_name = "sqa2"
  profile = {
    use_case = "PRODUCTION"
  }
}

resource "akamai_deliverymanager_custom_rule_set" "team_a" {
  workspace_name   = akamai_deliverymanager_workspace.ruleset.workspace_name
  environment_name = akamai_deliverymanager_environment.sqa2.environment_name
  rule_set_name    = "team-a"
  display_name     = "Team A"
  description      = "The A-Team"
  tags             = ["a-team"]
}

resource "akamai_deliverymanager_custom_rule_set_version" "team_a_version" {
  workspace_name   = akamai_deliverymanager_workspace.ruleset.workspace_name
  environment_name = akamai_deliverymanager_custom_rule_set.team_a.environment_name
  rule_set_name    = akamai_deliverymanager_custom_rule_set.team_a.rule_set_name
  rules = [
    {
      name        = "custom rules"
      description = "custom rules"
      tags        = ["caching"]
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
