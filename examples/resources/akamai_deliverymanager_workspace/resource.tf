resource "akamai_deliverymanager_workspace" "example" {
  workspace_name   = "my-workspace"
  product_id       = "Fresca"
  contract_id      = "1-ABCDEF"
  default_group_id = "12345"
  description      = "My Delivery Manager workspace"
  display_name     = "My Workspace"
}
