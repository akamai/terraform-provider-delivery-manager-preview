terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

# main terraform file has the resources that are shared between the environment subdirectories

resource "akamai_deliverymanager_workspace" "multi_env" {
  workspace_name   = "multi-env"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example to demonstrate multiple environment use with git-ops workflow."
  display_name     = "Multiple Environment"
}
