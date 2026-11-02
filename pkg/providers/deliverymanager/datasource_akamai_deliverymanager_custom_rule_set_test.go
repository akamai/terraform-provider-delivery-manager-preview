// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const dsRuleSetPath = "/delivery-manager/v1/workspaces/test-workspace/environments/test-env/rule-sets/test-ruleset"

// TestDatasourceCustomRuleSet_AllFields verifies that all computed attributes returned
// by the API are correctly populated into state.
func TestDatasourceCustomRuleSet_AllFields(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, dsRuleSetPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"ruleSetName":        "test-ruleset",
				"displayName":        "Test Rule Set",
				"description":        "Test description",
				"tags":               []string{"tag1", "tag2"},
				"additionalGroupIds": []string{"group1", "group2"},
				"latestVersion":      3,
				"actions":            []string{"read", "write"},
			})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config: testutils.LoadFixtureString(t, "testdata/TestDatasourceCustomRuleSet/datasource.tf"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "rule_set_name", "test-ruleset"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "display_name", "Test Rule Set"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "description", "Test description"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "tags.0", "tag1"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "tags.1", "tag2"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "additional_group_ids.0", "group1"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "additional_group_ids.1", "group2"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "latest_version", "3"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "actions.0", "read"),
						resource.TestCheckResourceAttr("data.akamai_deliverymanager_custom_rule_set.test", "actions.1", "write"),
					),
				},
			},
		})
	})
}

// TestDatasourceCustomRuleSet_NotFound verifies that a 404 API response produces a clear
// error diagnostic rather than silently returning empty state.
func TestDatasourceCustomRuleSet_NotFound(t *testing.T) {
	handler := newMockHandler(t).
		On(http.MethodGet, dsRuleSetPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]any{"type": "not-found", "title": "Not Found"})
		})

	useMockServer(t, handler, func() {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
			Steps: []resource.TestStep{
				{
					Config:      testutils.LoadFixtureString(t, "testdata/TestDatasourceCustomRuleSet/datasource.tf"),
					ExpectError: regexp.MustCompile(`Resource not found`),
				},
			},
		})
	})
}
