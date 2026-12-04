provider "akamai" {
  edgerc = "../../common/testutils/edgerc"
}

data "akamai_deliverymanager_variable_set_akamai_variables" "test" {}
