resource "akamai_deliverymanager_workspace_variable_set_version" "example" {
  workspace_name = "my-workspace"
  variable_set = [
    {
      variable_name  = "ORIGIN_HOSTNAME"
      variable_type  = "BUILD_TIME"
      data_type      = "STRING"
      security_level = "VISIBLE"
      description    = "Hostname of the origin server"
      variable_value = "origin.example.com"
    }
  ]
}
