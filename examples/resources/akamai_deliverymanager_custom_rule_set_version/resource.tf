resource "akamai_deliverymanager_custom_rule_set_version" "example" {
  workspace_name   = "my-workspace"
  environment_name = "production"
  rule_set_name    = "my-rules"
  rules = [
    {
      name        = "caching-rules"
      description = "Custom caching configuration"
      tags        = ["caching"]
      behaviors = [
        {
          name = "caching"
          options = {
            ttl = "5m"
          }
        }
      ]
    }
  ]
}
