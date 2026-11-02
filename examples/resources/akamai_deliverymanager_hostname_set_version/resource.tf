resource "akamai_deliverymanager_hostname_set_version" "example" {
  workspace_name    = "my-workspace"
  hostname_set_name = "my-hostname-set"
  hostnames = [
    {
      hostname = "www.example.com"
      certificate_configuration = {
        cert_provisioning_type = "DEFAULT"
      }
      edge_hostname_configuration = {
        edge_hostname_type = "STANDARD"
        edge_hostname      = "www.example.com.edgesuite.net"
      }
    }
  ]
  target_environment = "production"
  shared_settings = {
    certificate_configuration = {
      cert_provisioning_type = "DEFAULT"
    }
    secure_network = "STANDARD_TLS"
    edge_hostname_configuration = {
      edge_hostname_type  = "STANDARD"
      edge_hostname       = "www.example.com.edgesuite.net"
      ip_version_behavior = "IPV4"
      suffix              = "edgesuite.net"
    }
  }
}
