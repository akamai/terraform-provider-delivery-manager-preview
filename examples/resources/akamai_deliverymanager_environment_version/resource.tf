resource "akamai_deliverymanager_environment_version" "example" {
  workspace_name   = "my-workspace"
  environment_name = "production"
  display_name     = "v1"
  description      = "Initial environment version"
  default_rule_set = {
    default_settings = [
      {
        name = "originTemplate"
        options = {
          hostname = "origin.example.com"
        }
      }
    ]
  }
  origins = [
    {
      origin_name = "main"
      options = {
        hostname  = "origin.example.com"
        base_path = ""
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
