package deliverymanager

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

const activeStateAddress = "akamai_deliverymanager_active_state.test"

// TestResActiveState_ActivateAndDeactivate covers activating a version (create polls the active state until ACTIVE,
// then reads the confirmed deployment back) and the destroy path. Destroy sends DELETE, receives an activation ID and
// polls that activation through PENDING_DEACTIVATION until it reports DEACTIVATED.
func TestResActiveState_ActivateAndDeactivate(t *testing.T) {
	const (
		basePath       = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/active-state"
		activationPath = "/delivery-manager/v1/workspaces/test-workspace/activations/401"
	)
	var activationPolls atomic.Int32

	hostnameSets := []map[string]any{{"hostnameSetName": "test-hostnamesetname", "version": 1}}

	handler := newMockHandler(t).
		// PUT starts the activation. A PENDING response with a Location makes the provider poll the active state.
		On(http.MethodPut, basePath, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", basePath+"?network=AKAMAI_STAGING")
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusAccepted)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"status":             "PENDING",
				"latestActivationId": "400",
				"hostnameSets":       hostnameSets,
				"currentlyActive":    map[string]any{"hostnameSets": []any{}},
			}))
		}).
		// GET returns the confirmed deployment. Create polls it until ACTIVE, and refresh reads it.
		On(http.MethodGet, basePath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"status":             "ACTIVE",
				"latestActivationId": "400",
				"hostnameSets":       hostnameSets,
				"currentlyActive": map[string]any{
					"environmentVersion": 2,
					"hostnameSets":       hostnameSets,
				},
			}))
		}).
		// DELETE deactivates the deployment and returns the activation the destroy polls.
		On(http.MethodDelete, basePath, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusAccepted)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"activationId":     "401",
				"activationStatus": "PENDING_DEACTIVATION",
			}))
		}).
		// The first poll reports PENDING_DEACTIVATION (still in progress); the second reports DEACTIVATED.
		On(http.MethodGet, activationPath, func(w http.ResponseWriter, r *http.Request) {
			if activationPolls.Add(1) == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusOK)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"activationStatus": "PENDING_DEACTIVATION"}))
				return
			}
			w.WriteHeader(http.StatusOK)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"activationStatus": "DEACTIVATED"}))
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResActiveState/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(activeStateAddress, "workspace_name", "test-workspace"),
						resource.TestCheckResourceAttr(activeStateAddress, "environment_name", "test-env"),
						resource.TestCheckResourceAttr(activeStateAddress, "network", "AKAMAI_STAGING"),
						resource.TestCheckResourceAttr(activeStateAddress, "environment_version", "2"),
						resource.TestCheckResourceAttr(activeStateAddress, "hostname_sets.#", "1"),
						resource.TestCheckTypeSetElemNestedAttrs(activeStateAddress, "hostname_sets.*", map[string]string{
							"hostname_set_name": "test-hostnamesetname",
							"version":           "1",
						}),
					),
				},
			},
		})
	})

	// resource.UnitTest destroys the resource after the steps. The destroy must poll past PENDING_DEACTIVATION.
	if got := activationPolls.Load(); got != 2 {
		t.Errorf("expected 2 activation polls during destroy (PENDING_DEACTIVATION, then DEACTIVATED), got %d", got)
	}
	for _, want := range []string{
		"PUT " + basePath,
		"GET " + basePath,
		"DELETE " + basePath,
		"GET " + activationPath,
	} {
		if !slices.Contains(handler.Calls(), want) {
			t.Errorf("expected request %q, got calls %v", want, handler.Calls())
		}
	}
}
