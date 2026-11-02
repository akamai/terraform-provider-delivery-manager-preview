resource "akamai_deliverymanager_workspace_variable_set_version" "example" {
  workspace_name = "my-workspace"
  variable_set = [
    {
      variable_name  = "origin_hostname"
      variable_type  = "BUILD_TIME"
      data_type      = "STRING"
      variable_value = "origin.example.com"
      security_level = "VISIBLE"
      description    = "Hostname of the origin server"
    }
  ]
}
