// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"
	"net/url"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/resource_edge_hostname"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*edgeHostnameResource)(nil)
	_ resource.ResourceWithConfigure  = (*edgeHostnameResource)(nil)
	_ resource.ResourceWithModifyPlan = (*edgeHostnameResource)(nil)
)

type edgeHostnameResource struct {
	egClient *client.EdgegridClient
}

func NewEdgeHostnameResource() resource.Resource {
	return &edgeHostnameResource{}
}

func (r *edgeHostnameResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE edge_hostname")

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

func (r *edgeHostnameResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA edge_hostname")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "edge_hostname"
}

func (r *edgeHostnameResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	generated := resource_edge_hostname.EdgeHostnameResourceSchema(ctx)

	// group_id and contract_id are required query parameters on the POST endpoint.
	// The code generator only handles request body fields, so we inject them manually here.
	generated.Attributes["group_id"] = schema.StringAttribute{
		Required:    true,
		Description: "A single group identifier. Corresponds to groupId query parameter on POST /edge-hostnames.",
	}
	generated.Attributes["contract_id"] = schema.StringAttribute{
		Required:    true,
		Description: "A single contract identifier. Corresponds to contractId query parameter on POST /edge-hostnames.",
	}

	resp.Schema = generated
}

func (r *edgeHostnameResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE edge_hostname")

	// Read group_id and contract_id (query params, not in generated model) directly from plan
	var groupId, contractId string
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("group_id"), &groupId)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("contract_id"), &contractId)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// group_id and contract_id are query params — exclude from the POST request body
	skip := []string{"group_id", "contract_id"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createEdgeHostnameCollectionUrl(r.egClient.Host, groupId, contractId)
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

	// Read edge_hostname from plan to use as the GET path key
	var edgeHostname string
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("edge_hostname"), &edgeHostname)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Fetch the created resource via GET to resolve all computed fields into known values.
	// This avoids Terraform errors about unknown values remaining after apply.
	getUrl := createEdgeHostnameUrl(r.egClient.Host, edgeHostname)
	getHttpResp, err := r.egClient.Get(getUrl)
	if err != nil {
		resp.Diagnostics.AddError("Unable to execute GET after create", fmt.Sprintf("Error: %s", err))
		return
	}

	getResponse := handleGetResponse(ctx, getHttpResp, &resp.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() || getResponse == nil {
		return
	}

	// Populate all API-returned fields; skip group_id and contract_id (query params only,
	// not present in GET response — preserve from plan instead).
	readSkip := []string{"edge_hostname", "group_id", "contract_id"}
	resp.Diagnostics.Append(loadDataIntoState(ctx, getResponse, &resp.State, readSkip)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Restore group_id, contract_id and edge_hostname from plan into state —
	// these are either query params or path keys not returned by GET.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("edge_hostname"), edgeHostname)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), groupId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("contract_id"), contractId)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER CREATE state %+v", resp.State))
}

func (r *edgeHostnameResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ edge_hostname")

	var edgeHostname string

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("edge_hostname"), &edgeHostname)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createEdgeHostnameUrl(r.egClient.Host, edgeHostname)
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

	// edge_hostname is the path key; group_id and contract_id are write-only query params.
	// ip_version_behavior is generated as computed_optional (it has a server-side default) so
	// the API value from GET correctly populates state without causing drift.
	skip := []string{"edge_hostname", "group_id", "contract_id"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *edgeHostnameResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Edge hostnames are immutable after creation — any change in key fields forces replacement
	// via ModifyPlan. This method is present only to satisfy the resource.Resource interface.
	tflog.Info(ctx, "UPDATE edge_hostname (no-op — replacement enforced by ModifyPlan)")
}

func (r *edgeHostnameResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Edge hostnames cannot be deleted via the DM API; removal from state is a no-op.
	tflog.Info(ctx, "DELETE edge_hostname (no-op — edge hostnames are not deleted via API)")
}

func (r *edgeHostnameResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN edge_hostname")

	// All fields that define the edge hostname identity force a replace on change,
	// since the DM API does not support updating an existing edge hostname in-place.
	resp.RequiresReplace.Append(path.Root("edge_hostname"))
	resp.RequiresReplace.Append(path.Root("product_id"))
	resp.RequiresReplace.Append(path.Root("group_id"))
	resp.RequiresReplace.Append(path.Root("contract_id"))
}

// URL helpers

const edgeHostnameUrlPath = "/delivery-manager/v1/edge-hostnames"

// createEdgeHostnameCollectionUrl builds the POST URL with required query parameters.
// pauseBeforeActivating is not sent — DM defaults it to false server-side.
// groupId and contractId are encoded via url.Values to prevent query parameter injection.
func createEdgeHostnameCollectionUrl(host, groupId, contractId string) string {
	params := url.Values{}
	params.Set("groupId", groupId)
	params.Set("contractId", contractId)
	return host + edgeHostnameUrlPath + "?" + params.Encode()
}

// createEdgeHostnameUrl builds the GET URL for a single edge hostname.
// edgeHostname is path-escaped to prevent path injection from hostnames containing / or ?.
func createEdgeHostnameUrl(host, edgeHostname string) string {
	return host + edgeHostnameUrlPath + "/" + url.PathEscape(edgeHostname)
}
