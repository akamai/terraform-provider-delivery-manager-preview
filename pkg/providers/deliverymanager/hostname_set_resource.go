// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/resource_hostname_set"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*hostnameSetResource)(nil)
	_ resource.ResourceWithConfigure  = (*hostnameSetResource)(nil)
	_ resource.ResourceWithModifyPlan = (*hostnameSetResource)(nil)
)

type hostnameSetResource struct {
	egClient *client.EdgegridClient
}

func NewHostnameSetResource() resource.Resource {
	return &hostnameSetResource{}
}

func (r *hostnameSetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE hostname_set")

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

func (r *hostnameSetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA hostname_set")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "hostname_set"
}

func (r *hostnameSetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_hostname_set.HostnameSetResourceSchema(ctx)
}

func (r *hostnameSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE hostname_set")

	var data resource_hostname_set.HostnameSetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString())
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

func (r *hostnameSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ hostname_set")
	var workspaceName string
	var hostnameSetName string

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("hostname_set_name"), &hostnameSetName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetUrl(r.egClient.Host, workspaceName, hostnameSetName)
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

	skip := []string{"workspace_name", "hostname_set_name"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *hostnameSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE hostname_set")

	var data resource_hostname_set.HostnameSetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "hostname_set_name"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.HostnameSetName.ValueString())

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

func (r *hostnameSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE hostname_set")

	var data resource_hostname_set.HostnameSetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.HostnameSetName.ValueString())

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

func (r *hostnameSetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN hostname_set")

	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("hostname_set_name"))
}

const hostnameSetUrlPattern = "/delivery-manager/v1/workspaces/%s/hostname-sets"

func createHostnameSetCollectionUrl(host string, workspace string) string {
	return host + fmt.Sprintf(hostnameSetUrlPattern, workspace)
}

func createHostnameSetUrl(host string, workspace string, hostnameSet string) string {
	return host + fmt.Sprintf(hostnameSetUrlPattern, workspace) + fmt.Sprintf("/%s", hostnameSet)
}
