package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_environment"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*environmentResource)(nil)
	_ resource.ResourceWithConfigure  = (*environmentResource)(nil)
	_ resource.ResourceWithModifyPlan = (*environmentResource)(nil)
)

type environmentResource struct {
	egClient *client.EdgegridClient
}

func NewEnvironmentResource() resource.Resource {
	return &environmentResource{}
}

func (r *environmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE environment")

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

func (r *environmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA environment")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "environment"
}

func (r *environmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_environment.EnvironmentResourceSchema(ctx)
}

func (r *environmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE environment")
	var data resource_environment.EnvironmentModel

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

	url := createEnvironmentCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString())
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

	// development_test_access is Computed and only present for an active DEVELOPMENT environment,
	// so the POST response never carries it. Null it out so state never holds an Unknown value;
	// the GET below populates it when the API returns it.
	data.DevelopmentTestAccess = resource_environment.NewDevelopmentTestAccessValueNull()

	// Save plan data into Terraform state first so required attributes are present
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Do a GET to populate all computed fields (e.g. active_versions) that the
	// POST response omits for a newly created environment.
	getUrl := createEnvironmentUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString())
	getResp, err := r.egClient.Get(getUrl)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read environment after create", fmt.Sprintf("Error: %s", err))
		return
	}
	getResponse := handleGetResponse(ctx, getResp, &resp.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if getResponse != nil {
		readSkip := []string{"workspace_name", "environment_name"}
		resp.Diagnostics.Append(loadDataIntoState(ctx, getResponse, &resp.State, readSkip)...)
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER CREATE state %+v", resp.State))
}

func (r *environmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ environment")
	var workspaceName string
	var environmentName string

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("environment_name"), &environmentName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createEnvironmentUrl(r.egClient.Host, workspaceName, environmentName)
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

	skip := []string{"workspace_name", "environment_name"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *environmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE environment")
	var data resource_environment.EnvironmentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "environment_name"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createEnvironmentUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString())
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

	// development_test_access is Computed and unknown in the plan; keep the prior value until the
	// next refresh instead of persisting an Unknown.
	var prior resource_environment.DevelopmentTestAccessValue
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("development_test_access"), &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.DevelopmentTestAccess = prior

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER UPDATE state %+v", resp.State))
}

func (r *environmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE environment")

	var data resource_environment.EnvironmentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createEnvironmentUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString())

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

func (r *environmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN environment")

	// force delete/re-create when these change.  they are read-only after CREATE operation.
	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("environment_name"))
}

const environmentUrlPattern = "/delivery-manager/v1/workspaces/%s/environments"

func createEnvironmentCollectionUrl(host string, workspaceName string) string {
	return host + fmt.Sprintf(environmentUrlPattern, workspaceName)
}

func createEnvironmentUrl(host string, workspaceName string, environmentName string) string {
	return host + fmt.Sprintf(environmentUrlPattern, workspaceName) + "/" + environmentName
}
