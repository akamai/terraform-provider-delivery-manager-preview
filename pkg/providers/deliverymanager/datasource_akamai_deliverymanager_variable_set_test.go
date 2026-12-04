package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDatasourceVariableSetDataTypes(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, "/delivery-manager/v1/variable-set/data-types", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"dataTypes": []string{"STRING", "NUMBER", "BOOLEAN"}})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{{
				Config: testutils.LoadFixtureString(t, "testdata/TestDatasourceVariableSet/data_types.tf"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_data_types.test", "data_types.#", "3"),
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_data_types.test", "data_types.0", "STRING"),
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_data_types.test", "data_types.2", "BOOLEAN"),
				),
			}},
		})
	})
}

func TestDatasourceVariableSetAkamaiVariables(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, "/delivery-manager/v1/variable-set/akamai-variables", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"variables": []map[string]any{
				{"variableName": "AKA_CLIENT_IP", "description": "Client IP address"},
				{"variableName": "AKA_REQUEST_HOST", "description": "Request host"},
			}})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{{
				Config: testutils.LoadFixtureString(t, "testdata/TestDatasourceVariableSet/akamai_variables.tf"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_akamai_variables.test", "variables.#", "2"),
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_akamai_variables.test", "variables.0.variable_name", "AKA_CLIENT_IP"),
					resource.TestCheckResourceAttr("data.akamai_deliverymanager_variable_set_akamai_variables.test", "variables.1.description", "Request host"),
				),
			}},
		})
	})
}
