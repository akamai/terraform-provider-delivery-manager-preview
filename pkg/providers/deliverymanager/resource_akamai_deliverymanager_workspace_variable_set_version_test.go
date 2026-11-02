package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const wsvsvResource = "akamai_deliverymanager_workspace_variable_set_version.test"

func wsvsvBody(version int, value string) map[string]any {
	return map[string]any{
		"version": version,
		"variableSet": []map[string]any{
			{
				"variableName":   "my_var",
				"variableType":   "BUILD_TIME",
				"dataType":       "STRING",
				"variableValue":  value,
				"securityLevel":  "VISIBLE",
				"variableSource": "INTERNAL",
			},
		},
	}
}

func TestResWorkspaceVariableSetVersion(t *testing.T) {
	const (
		basePath = "/delivery-manager/v1/workspaces/test-workspacename/variable-set/versions"
		readPath = basePath + "/1"
	)

	handler := newMockHandler(t).
		On(http.MethodPost, basePath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(wsvsvBody(1, "value1"))
		}).
		On(http.MethodGet, readPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(wsvsvBody(1, "value1"))
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResWorkspaceVariableSetVersion/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(wsvsvResource, "version", "1"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.#", "1"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_name", "my_var"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_value", "value1"),
					),
				},
			},
		})
	})
}

func TestResWorkspaceVariableSetVersion_Update(t *testing.T) {
	const basePath = "/delivery-manager/v1/workspaces/test-workspacename/variable-set/versions"

	handler := newMockHandler(t).
		On(http.MethodPost, basePath, func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			version, value := 1, "value1"
			if vs, ok := body["variableSet"].([]any); ok && len(vs) > 0 {
				if v, ok := vs[0].(map[string]any)["variableValue"].(string); ok && v == "value2" {
					version, value = 2, "value2"
				}
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(wsvsvBody(version, value))
		}).
		On(http.MethodGet, basePath+"/1", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(wsvsvBody(1, "value1"))
		}).
		On(http.MethodGet, basePath+"/2", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(wsvsvBody(2, "value2"))
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResWorkspaceVariableSetVersion/create.tf"),
					Check:  resource.TestCheckResourceAttr(wsvsvResource, "version", "1"),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResWorkspaceVariableSetVersion/update.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(wsvsvResource, "version", "2"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_value", "value2"),
					),
				},
			},
		})
	})
}
