terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}


resource "akamai_deliverymanager_workspace" "environment" {
  workspace_name   = "environment"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example Service to test environment"
}

resource "akamai_deliverymanager_environment" "sqa2" {
  workspace_name   = akamai_deliverymanager_workspace.environment.workspace_name
  environment_name = "sqa2"
  profile = {
    use_case = "PRODUCTION"
  }
  display_name = "Sqa2"
  description  = "This is the SQA2 environment that we know and love"
  tags = [
    "qa"
  ]
}

resource "akamai_deliverymanager_environment_version" "sqa2_version" {
  workspace_name   = akamai_deliverymanager_workspace.environment.workspace_name
  environment_name = akamai_deliverymanager_environment.sqa2.environment_name
  display_name     = "sqa2 rules"
  description      = "making rules for sqa2 environment"
  default_rule_set = {
    default_settings = [
      {
        name = "originTemplate"
        options = {
          hostname = "origin.example.com"
        }
      },
      {
        name = "Custom caching"
        behaviors = [
          {
            name = "caching"
            options = {
              behavior = "NO_STORE"
            }
          }
        ]
        children = []
      }
    ]
  }
  origins = [
    {
      origin_name = "example-origin"
      options = {
        hostname = "www.example.com"
      }
    }
  ]
  rule_set_order = [
    {
      rule_set_name = "default-rule-set"
      namespace     = "INLINE_RULES"
      enabled       = true
    }
  ]
}
