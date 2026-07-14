resource "akamai_deliverymanager_custom_rule_set" "example" {
  workspace_name   = "my-workspace"
  environment_name = "production"
  rule_set_name    = "my-rules"
  display_name     = "My Rules"
  description      = "Custom rule set for team A"
  tags             = ["team-a"]
}
