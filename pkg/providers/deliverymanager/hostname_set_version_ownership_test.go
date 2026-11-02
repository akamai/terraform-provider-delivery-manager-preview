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

// TestResHostnameSetVersion_ValidateOwnership verifies that validate_ownership_now and
// validate_ownership_method are sent only as query parameters on the GET of the version, never on
// the POST (query or body), and are kept from configuration rather than loaded from the API response.
func TestResHostnameSetVersion_ValidateOwnership(t *testing.T) {
	const (
		versionsPath = "/delivery-manager/v1/workspaces/test-workspace/hostname-sets/test-hostnameset/versions"
		versionPath  = versionsPath + "/1"
	)
	tests := map[string]struct {
		config    string
		wantQuery url.Values
		attrs     map[string]string
	}{
		"no ownership validation": {
			config:    "testdata/TestResHostnameSetVersion/basic.tf",
			wantQuery: url.Values{},
			attrs:     map[string]string{"validate_ownership_now": "false"},
		},
		"now only": {
			config:    "testdata/TestResHostnameSetVersion/now.tf",
			wantQuery: url.Values{"validateOwnershipNow": {"true"}},
			attrs:     map[string]string{"validate_ownership_now": "true"},
		},
		"now with method": {
			config:    "testdata/TestResHostnameSetVersion/method.tf",
			wantQuery: url.Values{"validateOwnershipNow": {"true"}, "validateOwnershipMethod": {"DNS_TXT"}},
			attrs:     map[string]string{"validate_ownership_now": "true", "validate_ownership_method": "DNS_TXT"},
		},
	}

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
					json.NewEncoder(w).Encode(map[string]any{"version": 1})
				}).
				On(http.MethodGet, versionPath, func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					getQueries = append(getQueries, r.URL.Query())
					defer mu.Unlock()
					w.WriteHeader(http.StatusOK)
					// Echo the stored version (as the real API does), plus stray query-only flags that
					// must not reach state.
					resp := map[string]any{"version": 1, "validateOwnershipNow": false, "validateOwnershipMethod": "HTTP"}
					for k, v := range lastBody {
						resp[k] = v
					}
					json.NewEncoder(w).Encode(resp)
				})

			checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr("akamai_deliverymanager_hostname_set_version.test", "version", "1")}
			for k, v := range tc.attrs {
				checks = append(checks, resource.TestCheckResourceAttr("akamai_deliverymanager_hostname_set_version.test", k, v))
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
				if q.Get("reuseVersions") != "true" || q.Has("validateOwnershipNow") || q.Has("validateOwnershipMethod") {
					t.Errorf("unexpected POST query %v", q)
				}
			}
			for _, b := range postBodies {
				for _, k := range []string{"validateOwnershipNow", "validateOwnershipMethod", "validate_ownership_now", "validate_ownership_method"} {
					if _, ok := b[k]; ok {
						t.Errorf("%s must not be sent in the POST body", k)
					}
				}
			}
			if len(getQueries) == 0 {
				t.Fatal("expected at least one GET")
			}
			for _, q := range getQueries {
				for _, key := range []string{"validateOwnershipNow", "validateOwnershipMethod"} {
					if q.Get(key) != tc.wantQuery.Get(key) {
						t.Errorf("GET query %s = %q, want %q (query %v)", key, q.Get(key), tc.wantQuery.Get(key), q)
					}
				}
			}
		})
	}
}
