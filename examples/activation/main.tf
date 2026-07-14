terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager"
    }
  }
}

resource "akamai_deliverymanager_workspace" "activation" {
  workspace_name   = "activation"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example Service to test custom ruleset"
  display_name     = "Activation Demo"
}

resource "akamai_deliverymanager_environment" "sqa2" {
  workspace_name   = akamai_deliverymanager_workspace.activation.workspace_name
  environment_name = "sqa2"
  profile = {
    use_case = "PRODUCTION"
  }
  display_name = "Shared QA 2"
}

resource "akamai_deliverymanager_environment_version" "sqa2_version" {
  workspace_name   = akamai_deliverymanager_workspace.activation.workspace_name
  environment_name = akamai_deliverymanager_environment.sqa2.environment_name
  default_rule_set = {
    default_settings = [
      {
        name = "cpCode",
        options = {
          value = {
            id = 7248
          }
        }
      },
      {
        name = "cachingTemplate"
        options = {
        }
      }
    ],
    rules = [
      {
        name = "custom"
        behaviors = [
          {
            name = "setOriginTemplate"
            options = {
              origin_name = "main"
            }
          }
        ]
      }
    ]
  }
  origins = [
    {
      origin_name = "main"
      options = {
        hostname  = "origin.example.com"
        base_path = ""
      }
    }
  ]
  rule_set_order = [
    {
      rule_set_name = "default-rule-set"
      enabled       = true
      namespace     = "INLINE_RULES"
    }
  ]
}

resource "akamai_deliverymanager_hostname_set" "hosts" {
  workspace_name    = akamai_deliverymanager_workspace.activation.workspace_name
  hostname_set_name = "hosts"
}

resource "akamai_deliverymanager_hostname_set_version" "hosts_version" {
  workspace_name    = akamai_deliverymanager_workspace.activation.workspace_name
  hostname_set_name = akamai_deliverymanager_hostname_set.hosts.hostname_set_name
  hostnames = [
    {
      hostname = "bar.example1.com"
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        edge_hostname      = "bar.example1.com.edgekey.net"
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
  target_environment = akamai_deliverymanager_environment.sqa2.environment_name
}

resource "akamai_deliverymanager_activation" "activation" {
  workspace_name = akamai_deliverymanager_workspace.activation.workspace_name
  network        = "AKAMAI_STAGING"
  type           = "ACTIVATE_ENVIRONMENT_AND_HOSTNAME_SETS"
  hostname_sets = [
    {
      hostname_set_name = akamai_deliverymanager_hostname_set_version.hosts_version.hostname_set_name
      version           = akamai_deliverymanager_hostname_set_version.hosts_version.version
    }
  ]
  environment = {
    environment_name = akamai_deliverymanager_environment_version.sqa2_version.environment_name
    version          = akamai_deliverymanager_environment_version.sqa2_version.version
  }
}
