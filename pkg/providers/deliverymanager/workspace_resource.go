// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/resource_workspace"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*workspaceResource)(nil)
	_ resource.ResourceWithConfigure  = (*workspaceResource)(nil)
	_ resource.ResourceWithModifyPlan = (*workspaceResource)(nil)
)

type workspaceResource struct {
	egClient *client.EdgegridClient
}

func NewWorkspaceResource() resource.Resource {
	return &workspaceResource{}
}

func (r *workspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE workspace")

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

func (r *workspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA workspace")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "workspace"
}

func (r *workspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_workspace.WorkspaceResourceSchema(ctx)
}

func (r *workspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE workspace")
	var data resource_workspace.WorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createWorkspaceCollectionUrl(r.egClient.Host)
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

func (r *workspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ workspace")

	var workspaceName string
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createWorkspaceUrl(r.egClient.Host, workspaceName)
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

	skip := []string{"workspace_name"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *workspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE workspace")

	var data resource_workspace.WorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "contract_id", "product_id"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createWorkspaceUrl(r.egClient.Host, data.WorkspaceName.ValueString())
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

func (r *workspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE workspace")

	var data resource_workspace.WorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createWorkspaceUrl(r.egClient.Host, data.WorkspaceName.ValueString())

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

func (r *workspaceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN workspace")
	// force delete/re-create when these change.  they are read-only after CREATE operation.
	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("contract_id"))
	resp.RequiresReplace.Append(path.Root("product_id"))
}

const workspaceUrl = "/delivery-manager/v1/workspaces"

func createWorkspaceCollectionUrl(host string) string {
	return host + workspaceUrl
}

func createWorkspaceUrl(host string, workspace string) string {
	return host + workspaceUrl + "/" + workspace
}
