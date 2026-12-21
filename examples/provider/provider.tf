terraform {
  required_providers {
    akamai = {
      source  = "akamai/delivery-manager-preview"
      version = "~> 1.0"
    }
  }
}

provider "akamai" {
  edgerc         = "~/.edgerc"
  config_section = "default"
}
