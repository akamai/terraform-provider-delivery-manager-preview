package deliverymanager

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestResHostnameSetVersion_ValidateHostnames verifies that validate_hostnames is sent only as the
// validateHostnames query parameter of the POST that creates the version - never in the POST body
// and never on the GET - and that its value is kept from configuration rather than loaded from the
// API response. includeEhnStatus is a request-only flag as well: it must never be sent in the POST
// body, and the API never returns it, so the mock must not echo it back.
//
// Since release 26.11 validate_ownership_now no longer exists on the resource (it was replaced by
// validate_hostnames), so the former ownership-validation test cases were removed.
func TestResHostnameSetVersion_ValidateHostnames(t *testing.T) {
	const (
		versionsPath = "/delivery-manager/v1/workspaces/test-workspace/hostname-sets/test-hostnameset/versions"
		versionPath  = versionsPath + "/1"
	)
	tests := map[string]struct {
		config        string
		wantPostQuery url.Values
		attrs         map[string]string
	}{
		"default": {
			config:        "testdata/TestResHostnameSetVersion/basic.tf",
			wantPostQuery: url.Values{"reuseVersions": {"true"}},
			attrs:         map[string]string{"validate_hostnames": "false"},
		},
		"validate hostnames": {
			config:        "testdata/TestResHostnameSetVersion/validate_hostnames.tf",
			wantPostQuery: url.Values{"reuseVersions": {"true"}, "validateHostnames": {"true"}},
			attrs:         map[string]string{"validate_hostnames": "true"},
		},
	}

	// Query parameters and body keys that only ever apply to the POST (validateHostnames) or that
	// are not supported any more (ownership flags) and must therefore not be seen elsewhere.
	queryOnlyKeys := []string{"validateHostnames", "validateOwnershipNow", "validateOwnershipMethod"}
	bodyForbiddenKeys := []string{
		"validateHostnames", "validate_hostnames",
		"validateOwnershipNow", "validate_ownership_now",
		"validateOwnershipMethod", "validate_ownership_method",
		"includeEhnStatus", "include_ehn_status",
	}
	// Request-only flags: the POST may carry them, but the real API never echoes them back.
	requestOnlyFlags := map[string]bool{"includeEhnStatus": true}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var postQueries, getQueries []url.Values
			var postBodies []map[string]any
			var lastBody map[string]any

			handler := newMockHandler(t).
				On(http.MethodPost, versionsPath, func(w http.ResponseWriter, r *http.Request) {
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					mu.Lock()
					postQueries = append(postQueries, r.URL.Query())
					postBodies = append(postBodies, body)
					lastBody = body
					mu.Unlock()
					w.WriteHeader(http.StatusCreated)
					writeMockJSON(t, w, map[string]any{"version": 1})
				}).
				On(http.MethodGet, versionPath, func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					getQueries = append(getQueries, r.URL.Query())
					defer mu.Unlock()
					w.WriteHeader(http.StatusOK)
					// Echo the stored version (as the real API does), plus a stray flag that is only
					// meaningful as a request query parameter and must not reach state. Request-only
					// flags are not echoed by the real API either; echoing includeEhnStatus hid the
					// include_ehn_status drift.
					resp := map[string]any{"version": 1, "validateHostnames": false}
					for k, v := range lastBody {
						if requestOnlyFlags[k] {
							continue
						}
						resp[k] = v
					}
					writeMockJSON(t, w, resp)
				})

			const res = "akamai_deliverymanager_hostname_set_version.test"
			checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(res, "version", "1")}
			for k, v := range tc.attrs {
				checks = append(checks, resource.TestCheckResourceAttr(res, k, v))
			}

			useMockServer(t, handler, func() {
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
					Steps: []resource.TestStep{{
						Config: testutils.LoadFixtureString(t, tc.config),
						Check:  resource.ComposeAggregateTestCheckFunc(checks...),
					}},
				})
			})

			mu.Lock()
			defer mu.Unlock()
			if len(postQueries) == 0 {
				t.Fatal("expected at least one POST")
			}
			for _, q := range postQueries {
				if q.Encode() != tc.wantPostQuery.Encode() {
					t.Errorf("POST query = %q, want %q", q.Encode(), tc.wantPostQuery.Encode())
				}
			}
			for _, b := range postBodies {
				for _, k := range bodyForbiddenKeys {
					if _, ok := b[k]; ok {
						t.Errorf("%s must not be sent in the POST body", k)
					}
				}
			}
			if len(getQueries) == 0 {
				t.Fatal("expected at least one GET")
			}
			for _, q := range getQueries {
				for _, key := range queryOnlyKeys {
					if q.Has(key) {
						t.Errorf("%s must not be sent on the GET (query %v)", key, q)
					}
				}
			}
		})
	}
}
