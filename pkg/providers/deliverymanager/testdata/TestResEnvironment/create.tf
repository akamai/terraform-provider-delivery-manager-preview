provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_environment" "test" {
  workspace_name   = "test-workspace"
  environment_name = "test-env"
  profile = {
    use_case = "DEVELOPMENT"
  }
}
