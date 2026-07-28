provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_custom_rule_set" "test" {
  workspace_name       = "test-workspace"
  environment_name     = "test-env"
  rule_set_name        = "test-ruleset"
  display_name         = "Test Rule Set"
  description          = "Test description"
  tags                 = ["tag1", "tag2"]
  additional_group_ids = ["group1", "group2"]
}
