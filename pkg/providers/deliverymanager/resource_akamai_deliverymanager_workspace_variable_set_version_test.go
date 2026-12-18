package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const wsvsvResource = "akamai_deliverymanager_workspace_variable_set_version.test"

// wsvsvBody builds a variable-set version API response.
//
// variableSet[*].variable_value is added manually to the generated schema.
// The OpenAPI spec models it as a oneOf, which tfplugingen-openapi cannot process,
// so generator_config excludes it and a sync overwrites this field. The mock
// returns the value passed to the API.
func wsvsvBody(version int, description string) map[string]any {
	return map[string]any{
		"version": version,
		"variableSet": []map[string]any{
			{
				"variableName":   "MY_VAR",
				"variableType":   "BUILD_TIME",
				"dataType":       "STRING",
				"description":    description,
				"variableValue":  "my_value",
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
			writeMockJSON(t, w, wsvsvBody(1, "initial description"))
		}).
		On(http.MethodGet, readPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, wsvsvBody(1, "initial description"))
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
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_name", "MY_VAR"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_value", "my_value"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.description", "initial description"),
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
			version, description := 1, "initial description"
			if vs, ok := body["variableSet"].([]any); ok && len(vs) > 0 {
				if d, ok := vs[0].(map[string]any)["description"].(string); ok && d == "updated description" {
					version, description = 2, "updated description"
				}
			}
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, wsvsvBody(version, description))
		}).
		On(http.MethodGet, basePath+"/1", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, wsvsvBody(1, "initial description"))
		}).
		On(http.MethodGet, basePath+"/2", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, wsvsvBody(2, "updated description"))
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
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.variable_value", "my_value"),
						resource.TestCheckResourceAttr(wsvsvResource, "variable_set.0.description", "updated description"),
					),
				},
			},
		})
	})
}
