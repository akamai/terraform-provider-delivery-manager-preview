resource "akamai_deliverymanager_active_state" "example" {
  workspace_name      = "my-workspace"
  environment_name    = "production"
  environment_version = 1
  network             = "AKAMAI_STAGING"
  hostname_sets = [
    {
      hostname_set_name = "my-hostname-set"
      version           = 1
    }
  ]
}
