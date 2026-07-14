provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

resource "akamai_deliverymanager_hostname_set" "test" {
  workspace_name    = "test-workspacename"
  hostname_set_name = "test-hostnamesetname"
  workspace_name    = "test-workspacename"
}
