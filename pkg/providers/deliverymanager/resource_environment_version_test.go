package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const envVerResource = "akamai_deliverymanager_environment_version.test"

// envVerBody builds a minimal environment-version API response for testing.
// Includes basic origins, default_rule_set with minimal settings, and variable_overrides.
func envVerBody(version int, description string) map[string]any {
	return map[string]any{
		"version":     version,
		"displayName": "v1",
		"description": description,
		"origins": []map[string]any{
			{
				"originName": "test-origin",
				"options": map[string]any{
					"hostname":   "origin.example.com",
					"basePath":   "/",
					"originType": "CUSTOMER",
				},
			},
		},
		"defaultRuleSet": map[string]any{
			"defaultSettingsEnabled": true,
			"defaultSettings": []map[string]any{
				{
					"name": "setOriginTemplate",
					"options": map[string]any{
						"originName": "test-origin",
					},
				},
			},
			"rules": []map[string]any{
				{
					"name": "Default Rule",
					"behaviors": []map[string]any{
						{
							"name": "caching",
							"options": map[string]any{
								"behavior": "MAX_AGE",
								"ttl":      "1d",
							},
						},
					},
				},
			},
		},
		"ruleSetOrder": []map[string]any{
			{
				"enabled":     true,
				"namespace":   "INLINE_RULES",
				"ruleSetName": "default-rule-set",
			},
		},
		"variableOverrides": []map[string]any{
			{
				"variableName":  "ORIGIN_HOSTNAME",
				"variableValue": "prod-origin.example.com",
			},
		},
	}
}

func TestResEnvironmentVersion(t *testing.T) {
	const (
		basePath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/versions"
		readPath = basePath + "/1"
	)

	handler := newMockHandler(t).
		On(http.MethodPost, basePath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, envVerBody(1, "Initial test version"))
		}).
		On(http.MethodGet, readPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, envVerBody(1, "Initial test version"))
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResEnvironmentVersion/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(envVerResource, "version", "1"),
						resource.TestCheckResourceAttr(envVerResource, "display_name", "v1"),
						resource.TestCheckResourceAttr(envVerResource, "description", "Initial test version"),
						resource.TestCheckResourceAttr(envVerResource, "origins.#", "1"),
						resource.TestCheckResourceAttr(envVerResource, "origins.0.origin_name", "test-origin"),
						resource.TestCheckResourceAttr(envVerResource, "variable_overrides.#", "1"),
						resource.TestCheckResourceAttr(envVerResource, "variable_overrides.0.variable_name", "ORIGIN_HOSTNAME"),
						resource.TestCheckResourceAttr(envVerResource, "variable_overrides.0.variable_value", "prod-origin.example.com"),
					),
				},
			},
		})
	})
}

func TestResEnvironmentVersion_Update(t *testing.T) {
	const basePath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/versions"

	handler := newMockHandler(t).
		On(http.MethodPost, basePath, func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			version, description := 1, "Initial test version"
			if desc, ok := body["description"].(string); ok && desc == "Updated test version" {
				version, description = 2, "Updated test version"
			}
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, envVerBody(version, description))
		}).
		On(http.MethodGet, basePath+"/1", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, envVerBody(1, "Initial test version"))
		}).
		On(http.MethodGet, basePath+"/2", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, envVerBody(2, "Updated test version"))
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResEnvironmentVersion/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(envVerResource, "version", "1"),
						resource.TestCheckResourceAttr(envVerResource, "variable_overrides.0.variable_value", "prod-origin.example.com"),
					),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResEnvironmentVersion/update.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(envVerResource, "version", "2"),
						resource.TestCheckResourceAttr(envVerResource, "description", "Updated test version"),
						resource.TestCheckResourceAttr(envVerResource, "variable_overrides.0.variable_value", "prod-origin.example.com"),
					),
				},
			},
		})
	})
}
