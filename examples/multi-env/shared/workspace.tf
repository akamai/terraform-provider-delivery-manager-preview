// read data from toplevel module

data "akamai_deliverymanager_workspace" "multi_env" {
  workspace_name = "multi-env"
}

output "workspace_name" {
  value = data.akamai_deliverymanager_workspace.multi_env.workspace_name
}

