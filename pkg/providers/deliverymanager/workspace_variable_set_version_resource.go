package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_workspace_variable_set_version"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*workspaceVariableSetVersionResource)(nil)
	_ resource.ResourceWithConfigure  = (*workspaceVariableSetVersionResource)(nil)
	_ resource.ResourceWithModifyPlan = (*workspaceVariableSetVersionResource)(nil)
)

type workspaceVariableSetVersionResource struct {
	egClient *client.EdgegridClient
}

func NewWorkspaceVariableSetVersionResource() resource.Resource {
	return &workspaceVariableSetVersionResource{}
}

func (r *workspaceVariableSetVersionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE workspace_variable_set_version")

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

func (r *workspaceVariableSetVersionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA workspace_variable_set_version")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "workspace_variable_set_version"
}

func (r *workspaceVariableSetVersionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_workspace_variable_set_version.WorkspaceVariableSetVersionResourceSchema(ctx)
}

func (r *workspaceVariableSetVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE workspace_variable_set_version")

	var data resource_workspace_variable_set_version.WorkspaceVariableSetVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.createVersion(ctx, req.Plan, data.WorkspaceName.ValueString(), &data.Version, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *workspaceVariableSetVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ workspace_variable_set_version")

	var workspaceName string
	var version int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &version)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createWorkspaceVariableSetVersionURL(r.egClient.Host, workspaceName, version)
	httpResp, err := r.egClient.Get(url)
	if err != nil {
		resp.Diagnostics.AddError("Unable to execute GET", fmt.Sprintf("Error: %s", err))
		return
	}

	response := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if response == nil {
		return
	}

	resp.Diagnostics.Append(loadDataIntoState(ctx, response, &resp.State, []string{"workspace_name"})...)
}

func (r *workspaceVariableSetVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE workspace_variable_set_version")

	var data resource_workspace_variable_set_version.WorkspaceVariableSetVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.createVersion(ctx, req.Plan, data.WorkspaceName.ValueString(), &data.Version, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *workspaceVariableSetVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE workspace_variable_set_version")
}

func (r *workspaceVariableSetVersionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.RequiresReplace.Append(path.Root("workspace_name"))
}

func (r *workspaceVariableSetVersionResource) createVersion(ctx context.Context, plan tfsdk.Plan, workspaceName string, version *types.Int64, diags *diag.Diagnostics) {
	requestDTO, requestDiags := createDtoFromPlan(ctx, plan, []string{"workspace_name"})
	diags.Append(requestDiags...)
	if diags.HasError() {
		return
	}

	url := createWorkspaceVariableSetVersionsURL(r.egClient.Host, workspaceName) + "?reuseVersions=true"
	httpResp, err := r.egClient.Post(url, requestDTO)
	if err != nil {
		diags.AddError("Unable to execute POST", fmt.Sprintf("Error: %s", err))
		return
	}

	response := handlePostResponse(ctx, httpResp, diags)
	if diags.HasError() {
		return
	}

	newVersion, err := parseVersion(response["version"])
	if err != nil {
		diags.AddError("Unable to parse 'version'", fmt.Sprintf("Error: %s", err))
		return
	}
	*version = types.Int64Value(newVersion)
}

const workspaceVariableSetVersionsURLPattern = "/delivery-manager/v1/workspaces/%s/variable-set/versions"

func createWorkspaceVariableSetVersionsURL(host string, workspaceName string) string {
	return host + fmt.Sprintf(workspaceVariableSetVersionsURLPattern, workspaceName)
}

func createWorkspaceVariableSetVersionURL(host string, workspaceName string, version int64) string {
	return createWorkspaceVariableSetVersionsURL(host, workspaceName) + fmt.Sprintf("/%d", version)
}
