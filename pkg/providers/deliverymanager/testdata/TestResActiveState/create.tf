terraform {
  required_version = ">= 1.2"
}

provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_active_state" "test" {
  workspace_name      = "test-workspace"
  environment_name    = "test-env"
  network             = "AKAMAI_STAGING"
  environment_version = 2

  hostname_sets = [
    {
      hostname_set_name = "test-hostnamesetname"
      version           = 1
    }
  ]
}
