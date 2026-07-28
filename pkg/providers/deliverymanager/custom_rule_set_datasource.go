// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/datasource_custom_rule_set"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*customRuleSetDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*customRuleSetDataSource)(nil)
)

type customRuleSetDataSource struct {
	egClient *client.EdgegridClient
}

func NewCustomRuleSetDataSource() datasource.DataSource {
	return &customRuleSetDataSource{}
}

func (d *customRuleSetDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE DATASOURCE custom_rule_set")

	if req.ProviderData == nil {
		return
	}

	metaConfig, ok := req.ProviderData.(meta.Meta)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected meta.Meta, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.egClient = client.New(metaConfig)
}

func (d *customRuleSetDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "custom_rule_set"
}

func (d *customRuleSetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_custom_rule_set.CustomRuleSetDataSourceSchema(ctx)
}

func (d *customRuleSetDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "READ DATASOURCE custom_rule_set")

	var workspaceName string
	var environmentName string
	var ruleSetName string

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("environment_name"), &environmentName)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("rule_set_name"), &ruleSetName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetUrl(d.egClient.Host, workspaceName, environmentName, ruleSetName)
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := d.egClient.Get(url)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute GET",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	getResponse := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if getResponse == nil {
		resp.Diagnostics.AddError(
			"Resource not found",
			fmt.Sprintf("Error: unable to locate workspace_name=%s environment_name=%s rule_set_name=%s", workspaceName, environmentName, ruleSetName),
		)
		return
	}

	skip := []string{"workspace_name", "environment_name", "rule_set_name"}
	diags := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}
