// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

const (
	rsCollectionPath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets"
	rsPath           = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset"
	rsNewPath        = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset-new"
)

// TestResCustomRuleSet_BasicLifecycle verifies create/read/delete with required fields only.
func TestResCustomRuleSet_BasicLifecycle(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "workspace_name", "test-workspace"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "environment_name", "test-env"),
					),
				},
				{
					// Plan stability: re-planning the same config must produce zero changes.
					Config:   testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
					PlanOnly: true,
				},
			},
		})
	})
}

// TestResCustomRuleSet_AllOptionalFields verifies that optional fields returned by the API
// are loaded correctly into state.
func TestResCustomRuleSet_AllOptionalFields(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{
				"ruleSetName":        "test-ruleset",
				"displayName":        "Test Rule Set",
				"description":        "Test description",
				"tags":               []string{"tag1", "tag2"},
				"additionalGroupIds": []string{"group1", "group2"},
			})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create_all_fields.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "display_name", "Test Rule Set"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "description", "Test description"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "tags.0", "tag1"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "tags.1", "tag2"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "additional_group_ids.0", "group1"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "additional_group_ids.1", "group2"),
					),
				},
				{
					// Plan stability: optional fields (tags, additional_group_ids, display_name,
					// description) must not cause drift when content is unchanged.
					Config:   testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create_all_fields.tf"),
					PlanOnly: true,
				},
			},
		})
	})
}

// TestResCustomRuleSet_Update verifies that updating mutable fields (display_name, description,
// tags) issues a PUT and does not trigger destroy+recreate.
func TestResCustomRuleSet_Update(t *testing.T) {
	currentDisplayName := "Test Rule Set"
	currentDescription := "Test description"
	currentTags := []string{"tag1", "tag2"}
	currentAdditionalGroupIds := []string{"group1", "group2"}

	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{
				"ruleSetName":        "test-ruleset",
				"displayName":        currentDisplayName,
				"description":        currentDescription,
				"tags":               currentTags,
				"additionalGroupIds": currentAdditionalGroupIds,
			})
		}).
		On(http.MethodPut, rsPath, func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&body)) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if v, ok := body["displayName"]; ok {
				currentDisplayName = v.(string)
			}
			if v, ok := body["description"]; ok {
				currentDescription = v.(string)
			}
			if v, ok := body["tags"]; ok {
				raw := v.([]interface{})
				currentTags = make([]string, len(raw))
				for i, s := range raw {
					currentTags[i] = s.(string)
				}
			}
			currentAdditionalGroupIds = []string{}
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create_all_fields.tf"),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/update.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "display_name", "Updated Rule Set"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "description", "Updated description"),
						resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "tags.0", "updated-tag"),
					),
				},
				{
					// Plan stability after update: the post-update state must be stable.
					Config:   testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/update.tf"),
					PlanOnly: true,
				},
			},
		})
	})

	// Verify PUT was issued (not a second POST which would indicate recreate)
	putCalls := 0
	postCalls := 0
	for _, call := range handler.Calls() {
		if strings.HasPrefix(call, "PUT") {
			putCalls++
		}
		if strings.HasPrefix(call, "POST") {
			postCalls++
		}
	}
	assert.Equal(t, 1, putCalls, "expected exactly one PUT for the update")
	assert.Equal(t, 1, postCalls, "expected exactly one POST (create only, not recreate)")
}

// TestResCustomRuleSet_ForceReplace verifies that changing rule_set_name destroys the old
// resource and creates a new one (no in-place update).
func TestResCustomRuleSet_ForceReplace(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}).
		On(http.MethodGet, rsNewPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset-new"})
		}).
		On(http.MethodDelete, rsNewPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
				},
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create_force_replace.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset-new"),
				},
			},
		})
	})

	// Verify the old resource was deleted and a new one was created (two POSTs, two DELETEs)
	postCalls := 0
	deleteCalls := 0
	for _, call := range handler.Calls() {
		if strings.HasPrefix(call, "POST") {
			postCalls++
		}
		if strings.HasPrefix(call, "DELETE") {
			deleteCalls++
		}
	}
	assert.Equal(t, 2, postCalls, "expected two POSTs: initial create + recreate after force-replace")
	assert.Equal(t, 2, deleteCalls, "expected two DELETEs: old resource destroy + cleanup")
}

// TestResCustomRuleSet_CreateBodyExcludesPathParams verifies that workspace_name and
// environment_name are NOT sent in the POST body (they are path-only parameters).
func TestResCustomRuleSet_CreateBodyExcludesPathParams(t *testing.T) {
	var capturedBody map[string]any

	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&capturedBody)) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
				},
			},
		})
	})

	assert.NotContains(t, capturedBody, "workspaceName", "POST body must not contain workspaceName (path-only param)")
	assert.NotContains(t, capturedBody, "environmentName", "POST body must not contain environmentName (path-only param)")
	assert.Contains(t, capturedBody, "ruleSetName", "POST body must contain ruleSetName")
}

// TestResCustomRuleSet_UpdateBodyExcludesImmutableParams verifies that workspace_name,
// environment_name, and rule_set_name are NOT sent in the PUT body.
func TestResCustomRuleSet_UpdateBodyExcludesImmutableParams(t *testing.T) {
	var capturedUpdateBody map[string]any
	currentDisplayName := "Test Rule Set"
	currentDescription := "Test description"
	currentTags := []string{"tag1", "tag2"}
	currentAdditionalGroupIds := []string{"group1", "group2"}

	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{
				"ruleSetName":        "test-ruleset",
				"displayName":        currentDisplayName,
				"description":        currentDescription,
				"tags":               currentTags,
				"additionalGroupIds": currentAdditionalGroupIds,
			})
		}).
		On(http.MethodPut, rsPath, func(w http.ResponseWriter, r *http.Request) {
			if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&capturedUpdateBody)) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			currentDisplayName = "Updated Rule Set"
			currentDescription = "Updated description"
			currentTags = []string{"updated-tag"}
			currentAdditionalGroupIds = []string{}
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create_all_fields.tf")},
				{Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/update.tf")},
			},
		})
	})

	assert.NotContains(t, capturedUpdateBody, "workspaceName", "PUT body must not contain workspaceName")
	assert.NotContains(t, capturedUpdateBody, "environmentName", "PUT body must not contain environmentName")
	assert.NotContains(t, capturedUpdateBody, "ruleSetName", "PUT body must not contain ruleSetName")
}

// TestResCustomRuleSet_EmptyLists verifies that empty tags and additional_group_ids lists
// do not produce errors (additional_group_ids has SizeAtLeast(0) validator).
func TestResCustomRuleSet_EmptyLists(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			// Return empty arrays (not absent keys) so loadDataIntoState does not null them out
			writeMockJSON(t, w, map[string]any{
				"ruleSetName":        "test-ruleset",
				"tags":               []string{},
				"additionalGroupIds": []string{},
			})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: `
						provider "akamai" { edgerc = "../../common/testutils/edgerc" }
						resource "akamai_deliverymanager_custom_rule_set" "test" {
						  workspace_name       = "test-workspace"
						  environment_name     = "test-env"
						  rule_set_name        = "test-ruleset"
						  tags                 = []
						  additional_group_ids = []
						}`,
					Check: resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
				},
			},
		})
	})
}

// TestResCustomRuleSet_404OnRead verifies that a 404 from the API during refresh causes
// Terraform to detect drift and plan recreation of the resource.
func TestResCustomRuleSet_404OnRead(t *testing.T) {
	getCallCount := 0

	handler := newMockHandler(t).
		On(http.MethodPost, rsCollectionPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodGet, rsPath, func(w http.ResponseWriter, r *http.Request) {
			getCallCount++
			if getCallCount > 1 {
				// Simulate the resource disappearing after initial create
				w.WriteHeader(http.StatusNotFound)
				writeMockJSON(t, w, map[string]any{"type": "not-found", "title": "Not Found"})
				return
			}
			w.WriteHeader(http.StatusOK)
			writeMockJSON(t, w, map[string]any{"ruleSetName": "test-ruleset"})
		}).
		On(http.MethodDelete, rsPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
					Check:  resource.TestCheckResourceAttr("akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
				},
				{
					// Second step: GET returns 404, Terraform should detect drift and plan recreation
					Config:             testutils.LoadFixtureString(t, "testdata/TestResCustomRuleSet/create.tf"),
					ExpectNonEmptyPlan: true,
				},
			},
		})
	})
}
