terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager"
    }
  }
}

resource "akamai_deliverymanager_workspace" "multi_env_activation" {
  workspace_name   = "customrules10-test-batch-2"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Custom ruleset batch test workspace"
  display_name     = "customrules10 test batch 1"
}

resource "akamai_deliverymanager_environment" "prod" {
  workspace_name   = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  environment_name = "customrules10-test-batch-2-env"
  display_name     = "PRODUCTION Environment"
  description      = "PRODUCTION"
  profile = {
    use_case = "PRODUCTION"
  }
}

resource "akamai_deliverymanager_custom_rule_set" "prod_team_a" {
  workspace_name   = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  environment_name = akamai_deliverymanager_environment.prod.environment_name
  rule_set_name    = "team-a-customrules10"
  display_name     = "Team A"
  description      = "This ruleset contains rules needed by the A-team."
}

resource "akamai_deliverymanager_custom_rule_set_version" "prod_team_a_version" {
  workspace_name   = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  environment_name = akamai_deliverymanager_environment.prod.environment_name
  rule_set_name    = akamai_deliverymanager_custom_rule_set.prod_team_a.rule_set_name
  rules = [
    {
      name        = "Custom Rule"
      description = "Do not cache /team-a"
      tags        = ["custom"]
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

data "akamai_deliverymanager_custom_rule_set" "prod_team_a" {
  workspace_name   = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  environment_name = akamai_deliverymanager_environment.prod.environment_name
  rule_set_name    = akamai_deliverymanager_custom_rule_set.prod_team_a.rule_set_name

  depends_on = [akamai_deliverymanager_custom_rule_set_version.prod_team_a_version]
}

resource "akamai_deliverymanager_environment_version" "prod_version" {
  workspace_name   = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  environment_name = akamai_deliverymanager_environment.prod.environment_name
  display_name     = "my env test May"
  description      = "Environment test description"
  default_rule_set = {
    default_settings = [
      {
        name = "setOriginTemplate"
        options = {
          origin_name = "main"
        }
      }
    ]
    rules = [
      {
        name = "Required defaults"
        behaviors = [
          {
            name = "cpCode"
            options = {
              value = {
                id = 1211414
              }
              enable_default_content_provider_code = false
            }
          },
          {
            name = "caching"
            options = {
              behavior = "MAX_AGE"
              ttl      = "600s"
            }
          }
        ]
      }
    ]
  }
  origins = [
    {
      origin_name = "main"
      options = {
        hostname  = "origin.example.com"
        base_path = "/a/b/c/"
      }
    }
  ]
  rule_set_order = [
    {
      rule_set_name = "default-rule-set"
      enabled       = true
      namespace     = "INLINE_RULES"
    },
    {
      rule_set_name = data.akamai_deliverymanager_custom_rule_set.prod_team_a.rule_set_name
      version       = data.akamai_deliverymanager_custom_rule_set.prod_team_a.latest_version
      enabled       = true
      namespace     = "CUSTOM_RULES"
    }
  ]
}

resource "akamai_deliverymanager_activation" "prod_activation" {
  workspace_name = akamai_deliverymanager_workspace.multi_env_activation.workspace_name
  network        = "AKAMAI_STAGING"
  type           = "ACTIVATE_ENVIRONMENT"
  environment = {
    environment_name = akamai_deliverymanager_environment_version.prod_version.environment_name
    version          = akamai_deliverymanager_environment_version.prod_version.version
  }
}
