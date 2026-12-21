terraform {
  required_providers {
    akamai = {
      source = "akamai/delivery-manager-preview"
    }
  }
}

resource "akamai_deliverymanager_workspace" "workspace_test" {
  workspace_name   = "workspace"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "Example Workspace"
}
