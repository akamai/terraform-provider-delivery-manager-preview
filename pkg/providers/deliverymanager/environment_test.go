package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const envPath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env"

func envBody(withTestAccess bool) map[string]any {
	body := map[string]any{
		"environmentName": "test-env",
		"workspaceName":   "test-workspace",
		"profile":         map[string]any{"useCase": "DEVELOPMENT"},
	}
	if withTestAccess {
		body["developmentTestAccess"] = map[string]any{
			"expirationDate":  "2026-12-31T23:59:59Z",
			"testDnsHostname": "test.example.edgekey-staging.net",
			"token":           "jwt-token",
			"warnings":        []string{"hostname may be unreliable"},
		}
	}
	return body
}

func TestResEnvironment_DevelopmentTestAccess(t *testing.T) {
	for name, withAccess := range map[string]bool{"present": true, "absent": false} {
		t.Run(name, func(t *testing.T) {
			handler := newMockHandler(t).
				On(http.MethodPost, "/delivery-manager/v1/workspaces/test-workspace/environments", func(w http.ResponseWriter, r *http.Request) {
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					if _, sent := body["developmentTestAccess"]; sent {
						t.Errorf("computed developmentTestAccess must not be sent in the request body")
					}
					w.WriteHeader(http.StatusCreated)
					json.NewEncoder(w).Encode(envBody(false))
				}).
				On(http.MethodGet, envPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
					json.NewEncoder(w).Encode(envBody(withAccess))
				}).
				On(http.MethodDelete, envPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})

			const res = "akamai_deliverymanager_environment.test"
			checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(res, "environment_name", "test-env")}
			if withAccess {
				checks = append(checks,
					resource.TestCheckResourceAttr(res, "development_test_access.token", "jwt-token"),
					resource.TestCheckResourceAttr(res, "development_test_access.expiration_date", "2026-12-31T23:59:59Z"),
					resource.TestCheckResourceAttr(res, "development_test_access.test_dns_hostname", "test.example.edgekey-staging.net"),
					resource.TestCheckResourceAttr(res, "development_test_access.warnings.0", "hostname may be unreliable"),
				)
			} else {
				checks = append(checks, resource.TestCheckNoResourceAttr(res, "development_test_access.token"))
			}

			useMockServer(t, handler, func() {
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
					Steps: []resource.TestStep{{
						Config: testutils.LoadFixtureString(t, "testdata/TestResEnvironment/create.tf"),
						Check:  resource.ComposeAggregateTestCheckFunc(checks...),
					}},
				})
			})
		})
	}
}

func TestDatasourceEnvironment_DevelopmentTestAccess(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, envPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(envBody(true))
		})

	const ds = "data.akamai_deliverymanager_environment.test"
	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{{
				Config: testutils.LoadFixtureString(t, "testdata/TestDatasourceEnvironment/datasource.tf"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "development_test_access.token", "jwt-token"),
					resource.TestCheckResourceAttr(ds, "development_test_access.expiration_date", "2026-12-31T23:59:59Z"),
					resource.TestCheckResourceAttr(ds, "development_test_access.test_dns_hostname", "test.example.edgekey-staging.net"),
					resource.TestCheckResourceAttr(ds, "development_test_access.warnings.0", "hostname may be unreliable"),
				),
			}},
		})
	})
}
