terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager"
    }
  }
}

# 1. Create a workspace
resource "akamai_deliverymanager_workspace" "example" {
  workspace_name   = "edge-hostname-example"
  product_id       = "Web_App_Accel"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example workspace for edge hostname creation"
}

# 2. Create a hostname set
resource "akamai_deliverymanager_hostname_set" "example" {
  workspace_name    = akamai_deliverymanager_workspace.example.workspace_name
  hostname_set_name = "my-hostname-set"
}

# 3. Create the edge hostname via POST /delivery-manager/v1/edge-hostnames
#    The `edge_hostname` attribute is the exported identifier consumed by
#    akamai_deliverymanager_hostname_set_version below.
resource "akamai_deliverymanager_edge_hostname" "example" {
  edge_hostname = "www.example.com.edgesuite.net"
  product_id    = "Web_App_Accel"

  # Optional — defaults to IPV6_IPV4_DUALSTACK server-side if omitted
  # ip_version_behavior = "IPV6_IPV4_DUALSTACK"

  # Required query parameters
  group_id    = "12345"
  contract_id = "1-ABCDEF"
}

# 4. Link the edge hostname to a hostname-set-version.
#    akamai_deliverymanager_edge_hostname.example.edge_hostname exports the
#    CNAME string (e.g. "www.example.com.edgesuite.net") which is exactly what
#    edge_hostname_configuration.edge_hostname expects.
resource "akamai_deliverymanager_hostname_set_version" "example" {
  workspace_name    = akamai_deliverymanager_workspace.example.workspace_name
  hostname_set_name = akamai_deliverymanager_hostname_set.example.hostname_set_name

  hostnames = [
    {
      hostname = "www.example.com"
      certificate_configuration = {
        cert_provisioning_type = "DEFAULT"
      }
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        # Exported directly from the edge hostname resource — no hardcoding required
        edge_hostname = akamai_deliverymanager_edge_hostname.example.edge_hostname
      }
    }
  ]

  target_environment = "production"

  default_settings = {
    certificate_configuration = {
      cert_provisioning_type = "DEFAULT"
    }
    secure_network = "STANDARD_TLS"
    edge_hostname_configuration = {
      edge_hostname_type = "STANDARD"
      edge_hostname      = akamai_deliverymanager_edge_hostname.example.edge_hostname
      ipv6               = false
      suffix             = "edgesuite.net"
    }
  }

  depends_on = [akamai_deliverymanager_edge_hostname.example]
}
