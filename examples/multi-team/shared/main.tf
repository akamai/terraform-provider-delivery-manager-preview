terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

resource "akamai_deliverymanager_workspace" "multi_team" {
  workspace_name   = "multi-team"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example to demonstrate multiple teams contributing to a workspace"
  display_name     = "Multiple Team Example"
}

resource "akamai_deliverymanager_environment" "production" {
  workspace_name   = akamai_deliverymanager_workspace.multi_team.workspace_name
  environment_name = "production"
  profile = {
    use_case = "PRODUCTION"
  }
}

resource "akamai_deliverymanager_hostname_set" "hosts" {
  workspace_name    = akamai_deliverymanager_workspace.multi_team.workspace_name
  hostname_set_name = "hosts"
}

resource "akamai_deliverymanager_hostname_set_version" "hosts_version" {
  workspace_name    = akamai_deliverymanager_workspace.multi_team.workspace_name
  hostname_set_name = akamai_deliverymanager_hostname_set.hosts.hostname_set_name
  hostnames = [
    {
      hostname = "bar.example1.com"
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        edge_hostname      = "www.example.com.edgekey.net"
      }
    }
  ]
  shared_settings = {
    certificate_configuration = {
      cert_provisioning_type = "CPS_MANAGED"
    }
    secure_network = "ENHANCED_TLS"
    edge_hostname_configuration = {
      edge_hostname_type    = "STANDARD"
      edge_hostname         = "www.example.com.edgekey.net"
      https_service_binding = "H2"
      ip_version_behavior   = "IPV4"
      suffix                = "edgekey.net"
    }
  }
  target_environment = akamai_deliverymanager_environment.production.environment_name
}
