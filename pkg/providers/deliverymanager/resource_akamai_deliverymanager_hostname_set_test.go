// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/common/testutils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestResHostnameSet(t *testing.T) {
	tests := map[string]struct {
		configPath  string
		checkCreate resource.TestCheckFunc
	}{
		"basic lifecycle": {
			configPath: "testdata/TestResHostnameSet/create.tf",
			checkCreate: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("akamai_deliverymanager_hostname_set.test", "hostname_set_name", "test-hostnamesetname"),
			),
		},
	}

	const (
		createPath = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets"
		readPath   = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets/test-hostnamesetname"
		deletePath = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets/test-hostnamesetname"
	)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			handler := newMockHandler(t).
				On(http.MethodPost, createPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusCreated)
					json.NewEncoder(w).Encode(map[string]any{
						"hostnameSetName": "test-hostnamesetname",
					})
				}).
				On(http.MethodGet, readPath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
					json.NewEncoder(w).Encode(map[string]any{
						"hostnameSetName": "test-hostnamesetname",
					})
				}).
				On(http.MethodDelete, deletePath, func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})

			useMockServer(t, handler, func() {
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
					Steps: []resource.TestStep{
						{
							Config: testutils.LoadFixtureString(t, tc.configPath),
							Check:  tc.checkCreate,
						},
					},
				})
			})
		})
	}
}

func TestResHostnameSet_Update(t *testing.T) {
	const (
		createPath = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets"
		readPath   = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets/test-hostnamesetname"
		updatePath = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets/test-hostnamesetname"
		deletePath = "/delivery-manager/v1/workspaces/test-workspacename/hostname-sets/test-hostnamesetname"
	)

	t.Run("update test", func(t *testing.T) {
		handler := newMockHandler(t).
			On(http.MethodPost, createPath, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
				json.NewEncoder(w).Encode(map[string]any{
					"hostnameSetName": "test-hostnamesetname",
				})
			}).
			On(http.MethodGet, readPath, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]any{
					"hostnameSetName": "test-hostnamesetname",
				})
			}).
			On(http.MethodPut, updatePath, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]any{
					"hostnameSetName": "test-hostnamesetname",
				})
			}).
			On(http.MethodDelete, deletePath, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})

		useMockServer(t, handler, func() {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testutils.NewProtoV6ProviderFactory(NewSubprovider()),
				Steps: []resource.TestStep{
					{
						Config: testutils.LoadFixtureString(t, "testdata/TestResHostnameSet/create.tf"),
					},
					{
						Config: testutils.LoadFixtureString(t, "testdata/TestResHostnameSet/update.tf"),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("akamai_deliverymanager_hostname_set.test", "hostname_set_name", "test-hostnamesetname"),
						),
					},
				},
			})
		})
	})
}
