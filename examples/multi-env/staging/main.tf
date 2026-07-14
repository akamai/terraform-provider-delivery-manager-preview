terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager"
    }
  }
}

module "shared" {
  source = "../shared"
}

resource "akamai_deliverymanager_environment" "staging" {
  workspace_name   = module.shared.workspace_name
  environment_name = "staging"
  display_name     = "Staging"
  profile = {
    use_case = "PRODUCTION"
  }
}

resource "akamai_deliverymanager_environment_version" "staging_version" {
  workspace_name   = module.shared.workspace_name
  environment_name = akamai_deliverymanager_environment.staging.environment_name
  default_rule_set = {
    rules = module.shared.rules
  }
  rule_set_order = [
    {
      rule_set_name = "default-rule-set"
      enabled       = true
      namespace     = "INLINE_RULES"
    }
  ]
  origins = []
}

resource "akamai_deliverymanager_hostname_set" "staging" {
  workspace_name    = module.shared.workspace_name
  hostname_set_name = "staging"
}

resource "akamai_deliverymanager_hostname_set_version" "staging_version" {
  workspace_name    = module.shared.workspace_name
  hostname_set_name = akamai_deliverymanager_hostname_set.staging.hostname_set_name
  hostnames = [
    {
      hostname = "bar.example1.com"
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        edge_hostname      = "www-staging.example.com.edgekey.net"
      }
    }
  ]
  default_settings = {
    certificate_configuration = {
      cert_provisioning_type = "DEFAULT"
    }
    edge_hostname_configuration = {
      edge_hostname_type = "STANDARD"
      edge_hostname      = "www.example.com.edgesuite.net"
    }
    secure_network = "STANDARD_TLS"
  }
  target_environment = akamai_deliverymanager_environment.staging.environment_name
}

resource "akamai_deliverymanager_activation" "staging_activation" {
  workspace_name = module.shared.workspace_name
  network        = "AKAMAI_STAGING"
  type           = "ACTIVATE_ENVIRONMENT_AND_HOSTNAME_SETS"
  hostname_sets = [
    {
      hostname_set_name = akamai_deliverymanager_hostname_set_version.staging_version.hostname_set_name
      version           = akamai_deliverymanager_hostname_set_version.staging_version.version
    }
  ]
  environment = {
    environment_name = akamai_deliverymanager_environment_version.staging_version.environment_name
    version          = akamai_deliverymanager_environment_version.staging_version.version
  }
}
