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
		"environmentName":         "test-env",
		"workspaceName":           "test-workspace",
		"profile":                 map[string]any{"useCase": "DEVELOPMENT"},
		"environmentFileId":       "8888",
		"purgeCacheTag":           "akamai-environment-8888",
		"defaultEnhancedDebugKey": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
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

// TestResEnvironment_DevelopmentTestAccess verifies the behaviour of the managed
// environment resource with regard to developmentTestAccess.
//
// Since release 26.11 development_test_access is no longer part of the
// akamai_deliverymanager_environment resource schema (it is still exposed by the
// data source, see TestDatasourceEnvironment_DevelopmentTestAccess). The resource must
// therefore never send it to the API and must tolerate the API returning it, without
// storing it in state.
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
					writeMockJSON(t, w, envBody(false))
				}).
				On(http.MethodGet, envPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
					writeMockJSON(t, w, envBody(withAccess))
				}).
				On(http.MethodDelete, envPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})

			const res = "akamai_deliverymanager_environment.test"
			// development_test_access is not part of the resource schema anymore, so it must
			// never show up in state, whether or not the API returns it.
			checks := []resource.TestCheckFunc{
				resource.TestCheckResourceAttr(res, "environment_name", "test-env"),
				// Computed-only fields are populated by the GET that follows the POST.
				resource.TestCheckResourceAttr(res, "environment_file_id", "8888"),
				resource.TestCheckResourceAttr(res, "purge_cache_tag", "akamai-environment-8888"),
				resource.TestCheckResourceAttr(res, "default_enhanced_debug_key", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
				resource.TestCheckNoResourceAttr(res, "development_test_access.token"),
				resource.TestCheckNoResourceAttr(res, "development_test_access.expiration_date"),
				resource.TestCheckNoResourceAttr(res, "development_test_access.test_dns_hostname"),
				resource.TestCheckNoResourceAttr(res, "development_test_access.warnings.0"),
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
			writeMockJSON(t, w, envBody(true))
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

// TestDatasourceEnvironment_DevelopmentTestAccessAbsent covers the API omitting
// developmentTestAccess (environment without dev test access).
func TestDatasourceEnvironment_DevelopmentTestAccessAbsent(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, envPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, envBody(false))
		})

	const ds = "data.akamai_deliverymanager_environment.test"
	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{{
				Config: testutils.LoadFixtureString(t, "testdata/TestDatasourceEnvironment/datasource.tf"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "environment_name", "test-env"),
					resource.TestCheckNoResourceAttr(ds, "development_test_access.token"),
				),
			}},
		})
	})
}
