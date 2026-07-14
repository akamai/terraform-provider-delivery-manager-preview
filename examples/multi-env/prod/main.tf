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

resource "akamai_deliverymanager_environment" "prod" {
  workspace_name   = module.shared.workspace_name
  environment_name = "prod"
  display_name     = "Production"
  profile = {
    use_case = "PRODUCTION"
  }
}

resource "akamai_deliverymanager_environment_version" "prod_version" {
  workspace_name   = module.shared.workspace_name
  environment_name = akamai_deliverymanager_environment.prod.environment_name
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
}

resource "akamai_deliverymanager_hostname_set" "prod" {
  workspace_name    = module.shared.workspace_name
  hostname_set_name = "prod"
}

resource "akamai_deliverymanager_hostname_set_version" "prod_version" {
  workspace_name    = module.shared.workspace_name
  hostname_set_name = akamai_deliverymanager_hostname_set.prod.hostname_set_name
  hostnames = [
    {
      hostname = "bar.example1.com"
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        edge_hostname      = "www.example.com.edgekey.net"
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

  target_environment = akamai_deliverymanager_environment.prod.environment_name
}

resource "akamai_deliverymanager_activation" "prod_activation" {
  workspace_name = module.shared.workspace_name
  network        = "AKAMAI_PRODUCTION"
  type           = "ACTIVATE_ENVIRONMENT_AND_HOSTNAME_SETS"
  hostname_sets = [
    {
      hostname_set_name = akamai_deliverymanager_hostname_set_version.prod_version.hostname_set_name
      version           = akamai_deliverymanager_hostname_set_version.prod_version.version
    }
  ]
  environment = {
    environment_name = akamai_deliverymanager_environment_version.prod_version.environment_name
    version          = akamai_deliverymanager_environment_version.prod_version.version
  }
}
