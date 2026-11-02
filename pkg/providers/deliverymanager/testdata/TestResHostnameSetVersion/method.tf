provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_hostname_set_version" "test" {
  workspace_name            = "test-workspace"
  hostname_set_name         = "test-hostnameset"
  validate_ownership_now    = true
  validate_ownership_method = "DNS_TXT"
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
