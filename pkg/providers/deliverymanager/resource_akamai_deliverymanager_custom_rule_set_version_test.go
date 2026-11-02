// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

const (
	rsvCollectionPath    = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset/versions"
	rsvPath1             = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset/versions/1"
	rsvPath2             = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset/versions/2"
	rsvNewCollectionPath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset-new/versions"
	rsvNewPath1          = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset-new/versions/1"
)

// TestResCustomRuleSetVersion_BasicLifecycle verifies that create POSTs to the versions
// collection, that version is computed from the API response, and that delete is a no-op.
func TestResCustomRuleSetVersion_BasicLifecycle(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		})
	// Note: no DELETE handler registered — delete is a no-op and must not call the API

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "rule_set_name", "test-ruleset"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "workspace_name", "test-workspace"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "environment_name", "test-env"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "version", "1"),
					),
				},
				{
					// Plan stability: version number and rules must not cause drift
					// when content is unchanged.
					Config:   testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					PlanOnly: true,
				},
			},
		})
	})
}

// TestResCustomRuleSetVersion_DeleteIsNoOp verifies that destroying the resource makes
// no DELETE request to the API.
func TestResCustomRuleSetVersion_DeleteIsNoOp(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
				},
			},
		})
	})

	// Verify no DELETE was ever issued to any version URL
	for _, call := range handler.Calls() {
		assert.False(t, strings.HasPrefix(call, "DELETE") && strings.Contains(call, "/versions/"),
			"unexpected DELETE to version endpoint: %s — version delete must be a no-op", call)
	}
}

// TestResCustomRuleSetVersion_UpdateCreatesNewVersion verifies that updating rules issues
// another POST (not PUT) and stores the new version number returned by the API.
func TestResCustomRuleSetVersion_UpdateCreatesNewVersion(t *testing.T) {
	postCallCount := 0

	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			postCallCount++
			version := postCallCount // version 1 on create, version 2 on update
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": version})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		}).
		On(http.MethodGet, rsvPath2, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 2,
				"rules":   []any{map[string]any{"name": "updated"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "version", "1"),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/update.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "version", "2"),
				},
				{
					// Plan stability after update: version 2 with updated rules must produce
					// zero changes when the same config is re-planned.
					Config:   testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/update.tf"),
					PlanOnly: true,
				},
			},
		})
	})

	// Verify update used POST (not PUT)
	putCalls := 0
	for _, call := range handler.Calls() {
		if strings.HasPrefix(call, "PUT") {
			putCalls++
		}
	}
	assert.Equal(t, 2, postCallCount, "expected two POSTs: initial create + update")
	assert.Equal(t, 0, putCalls, "update must use POST not PUT")
}

// TestResCustomRuleSetVersion_ReuseVersions verifies that applying identical rules returns
// the same version number and Terraform detects no diff (reuseVersions=true behaviour).
func TestResCustomRuleSetVersion_ReuseVersions(t *testing.T) {
	postCallCount := 0

	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			postCallCount++
			// API always returns version 1 for identical rules (reuseVersions semantics)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "version", "1"),
				},
				{
					// Same config applied again — API returns same version (content deduplication)
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "version", "1"),
				},
			},
		})
	})

	// Terraform detects no diff between step 1 and step 2 (same config), so Update is
	// not called — only the initial create POST is made. The key assertion is that
	// version stays at 1, which the Check functions above confirm.
	assert.Equal(t, 1, postCallCount, "expected one POST (create only — no update when rules are unchanged)")
}

// TestResCustomRuleSetVersion_ForceReplace verifies that changing rule_set_name triggers
// destroy+recreate since rule_set_name is immutable.
func TestResCustomRuleSetVersion_ForceReplace(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		}).
		On(http.MethodPost, rsvNewCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvNewPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "rule_set_name", "test-ruleset"),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create_force_replace.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set_version.test", "rule_set_name", "test-ruleset-new"),
				},
			},
		})
	})

	postCalls := 0
	for _, call := range handler.Calls() {
		if strings.HasPrefix(call, "POST") {
			postCalls++
		}
	}
	assert.Equal(t, 2, postCalls, "expected two POSTs: initial create + recreate after force-replace")
}

// TestResCustomRuleSetVersion_PostBodyExcludesPathParams verifies that workspace_name,
// environment_name, and rule_set_name are NOT included in the POST body.
func TestResCustomRuleSetVersion_PostBodyExcludesPathParams(t *testing.T) {
	var capturedBody map[string]any

	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			bodyBytes, _ := io.ReadAll(r.Body)
			json.Unmarshal(bodyBytes, &capturedBody)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": 1})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf")},
			},
		})
	})

	assert.NotContains(t, capturedBody, "workspaceName", "POST body must not contain workspaceName")
	assert.NotContains(t, capturedBody, "environmentName", "POST body must not contain environmentName")
	assert.NotContains(t, capturedBody, "ruleSetName", "POST body must not contain ruleSetName")
	assert.Contains(t, capturedBody, "rules", "POST body must contain rules")
}

// TestResCustomRuleSetVersion_UpdatePostContainsReuseVersionsParam verifies that the POST
// to the versions collection always includes the reuseVersions=true query parameter.
func TestResCustomRuleSetVersion_UpdatePostContainsReuseVersionsParam(t *testing.T) {
	var capturedRequestURI string
	postCallCount := 0

	handler := newMockHandler(t).
		On(http.MethodPost, rsvCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			capturedRequestURI = r.URL.RequestURI()
			postCallCount++
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"version": postCallCount})
		}).
		On(http.MethodGet, rsvPath1, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 1,
				"rules":   []any{map[string]any{"name": "cache"}},
			})
		}).
		On(http.MethodGet, rsvPath2, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"version": 2,
				"rules":   []any{map[string]any{"name": "updated"}},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/create.tf")},
				{Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSetVersion/update.tf")},
			},
		})
	})

	assert.Contains(t, capturedRequestURI, "reuseVersions=true",
		"POST to versions collection must always include reuseVersions=true")
}
