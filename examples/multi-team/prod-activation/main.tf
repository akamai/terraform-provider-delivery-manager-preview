terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

data "akamai_deliverymanager_environment" "production" {
  workspace_name   = "multi-team"
  environment_name = "production"
}

data "akamai_deliverymanager_hostname_set" "hosts" {
  workspace_name    = "multi-team"
  hostname_set_name = "hosts"
}

resource "akamai_deliverymanager_active_state" "production_activation" {
  workspace_name      = data.akamai_deliverymanager_environment.production.workspace_name
  environment_name    = data.akamai_deliverymanager_environment.production.environment_name
  environment_version = data.akamai_deliverymanager_environment.production.latest_version
  network             = "AKAMAI_PRODUCTION"
  hostname_sets = [
    {
      hostname_set_name = data.akamai_deliverymanager_hostname_set.hosts.hostname_set_name
      version           = data.akamai_deliverymanager_hostname_set.hosts.latest_version
    }
  ]
}
