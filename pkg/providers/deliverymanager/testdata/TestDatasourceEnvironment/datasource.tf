provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

data "akamai_deliverymanager_environment" "test" {
  workspace_name   = "test-workspace"
  environment_name = "test-env"
}
