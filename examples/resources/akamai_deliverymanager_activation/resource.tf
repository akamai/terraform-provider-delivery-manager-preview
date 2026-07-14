resource "akamai_deliverymanager_activation" "example" {
  workspace_name = "my-workspace"
  network        = "AKAMAI_STAGING"
  type           = "ACTIVATE_ENVIRONMENT_AND_HOSTNAME_SETS"
  hostname_sets = [
    {
      hostname_set_name = "my-hostname-set"
      version           = 1
    }
  ]
  environment = {
    environment_name = "production"
    version          = 1
  }
}
