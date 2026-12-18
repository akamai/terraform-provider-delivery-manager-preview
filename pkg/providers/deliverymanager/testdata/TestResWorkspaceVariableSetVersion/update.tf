provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_workspace_variable_set_version" "test" {
  workspace_name = "test-workspacename"
  variable_set = [
    {
      variable_name  = "MY_VAR"
      variable_type  = "BUILD_TIME"
      data_type      = "STRING"
      description    = "updated description"
      variable_value = "my_value"
      security_level = "VISIBLE"
    }
  ]
}
