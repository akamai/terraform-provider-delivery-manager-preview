provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_custom_rule_set" "test" {
  workspace_name   = "test-workspace"
  environment_name = "test-env"
  rule_set_name    = "test-ruleset-new"
}
