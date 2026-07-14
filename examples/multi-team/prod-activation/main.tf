terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager"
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

resource "akamai_deliverymanager_activation" "production_activation" {
  workspace_name = data.akamai_deliverymanager_environment.production.workspace_name
  network        = "AKAMAI_PRODUCTION"
  type           = "ACTIVATE_ENVIRONMENT_AND_HOSTNAME_SETS"
  hostname_sets = [
    {
      hostname_set_name = data.akamai_deliverymanager_hostname_set.hosts.hostname_set_name
      version           = data.akamai_deliverymanager_hostname_set.hosts.latest_version
    }
  ]
  environment = {
    environment_name = data.akamai_deliverymanager_environment.production.environment_name
    version          = data.akamai_deliverymanager_environment.production.latest_version
  }
}
