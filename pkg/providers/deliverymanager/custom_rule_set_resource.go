// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/resource_custom_rule_set"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*customRuleSetResource)(nil)
	_ resource.ResourceWithConfigure  = (*customRuleSetResource)(nil)
	_ resource.ResourceWithModifyPlan = (*customRuleSetResource)(nil)
)

type customRuleSetResource struct {
	egClient *client.EdgegridClient
}

func NewCustomRuleSetResource() resource.Resource {
	return &customRuleSetResource{}
}

func (r *customRuleSetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE custom_rule_set")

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

	r.egClient = client.New(metaConfig)
}

func (r *customRuleSetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA custom_rule_set")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "custom_rule_set"
}

func (r *customRuleSetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_custom_rule_set.CustomRuleSetResourceSchema(ctx)
}

func (r *customRuleSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE custom_rule_set")
	var data resource_custom_rule_set.CustomRuleSetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// workspace_name and environment_name are path-only params; the create body
	// schema only accepts ruleSetName/additionalGroupIds/tags/displayName/description.
	skip := []string{"workspace_name", "environment_name"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString())
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := r.egClient.Post(url, requestDto)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute POST",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	handlePostResponse(ctx, httpResp, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER CREATE state %+v", resp.State))
}

func (r *customRuleSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ custom_rule_set")
	var workspaceName string
	var environmentName string
	var ruleSetName string

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("environment_name"), &environmentName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("rule_set_name"), &ruleSetName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetUrl(r.egClient.Host, workspaceName, environmentName, ruleSetName)
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := r.egClient.Get(url)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute GET",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	getResponse := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if getResponse == nil {
		return
	}

	skip := []string{"workspace_name", "environment_name", "rule_set_name"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *customRuleSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE custom_rule_set")

	var data resource_custom_rule_set.CustomRuleSetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "environment_name", "rule_set_name"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString(), data.RuleSetName.ValueString())
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := r.egClient.Put(url, requestDto)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute PUT",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	handlePutResponse(ctx, httpResp, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER UPDATE state %+v", resp.State))
}

func (r *customRuleSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE custom_rule_set")

	var data resource_custom_rule_set.CustomRuleSetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString(), data.RuleSetName.ValueString())

	httpResp, err := r.egClient.Delete(url)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute DELETE",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}
	handleDeleteResponse(httpResp, &resp.Diagnostics)
}

func (r *customRuleSetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN custom_rule_set")

	// force delete/re-create when these change.  they are read-only after CREATE operation.
	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("environment_name"))
	resp.RequiresReplace.Append(path.Root("rule_set_name"))
}

const customRuleUrlPattern = "/delivery-manager/v1/workspaces/%s/environments/%s/rule-sets"

func createCustomRuleSetCollectionUrl(host string, workspace string, environment string) string {
	return host + fmt.Sprintf(customRuleUrlPattern, workspace, environment)
}

func createCustomRuleSetUrl(host string, workspace string, environment string, ruleset string) string {
	return host + fmt.Sprintf(customRuleUrlPattern, workspace, environment) + "/" + ruleset
}
