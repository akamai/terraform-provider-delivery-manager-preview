package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_environment_version"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                   = (*environmentVersionResource)(nil)
	_ resource.ResourceWithConfigure      = (*environmentVersionResource)(nil)
	_ resource.ResourceWithModifyPlan     = (*environmentVersionResource)(nil)
	_ resource.ResourceWithValidateConfig = (*environmentVersionResource)(nil)
)

type environmentVersionResource struct {
	egClient *client.EdgegridClient
}

func NewEnvironmentVersionResource() resource.Resource {
	return &environmentVersionResource{}
}

func (r *environmentVersionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE environment_version")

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

func (r *environmentVersionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA environment_version")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "environment_version"
}

func (r *environmentVersionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_environment_version.EnvironmentVersionResourceSchema(ctx)
}

func (r *environmentVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE environment_version")
	var data resource_environment_version.EnvironmentVersionModel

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

	url := createEnvironmentVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString()) + "?reuseVersions=true"
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := r.egClient.Post(url, requestDto)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute POST",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	responseDto := handlePostResponse(ctx, httpResp, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	newVersion, err := parseVersion(responseDto["version"])
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to parse 'version'",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}
	data.Version = types.Int64Value(newVersion)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER CREATE state %+v", resp.State))
}

func (r *environmentVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ environment_version")

	var workspaceName string
	var environmentName string
	var version int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("environment_name"), &environmentName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &version)...)

	if resp.Diagnostics.HasError() {
		return
	}

	url := createEnvironmentVersionUrl(r.egClient.Host, workspaceName, environmentName, version)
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

func (r *environmentVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE environment_version")
	var data resource_environment_version.EnvironmentVersionModel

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

	// note: for update of versioned resource, we do a "create-a-new-version" operation by POSTing
	// to the versions resource.  reuseVersions=true ensures that if the content we are presenting
	// is already in a version, we'll just get a reference to the existing version instead of a
	// new version

	url := createEnvironmentVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString()) + "?reuseVersions=true"

	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))
	httpResp, err := r.egClient.Post(url, requestDto)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to execute POST",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}
	responseDto := handlePostResponse(ctx, httpResp, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	newVersion, err := parseVersion(responseDto["version"])
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to parse 'version'",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}
	data.Version = types.Int64Value(newVersion)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER UPDATE state %+v", resp.State))
}

func (r *environmentVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE environment_version")
}

func (r *environmentVersionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN environment_version")

	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("environment_name"))
}

func (r *environmentVersionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	tflog.Info(ctx, "VALIDATE CONFIG environment version")
	var data resource_environment_version.EnvironmentVersionModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// check that object keys in "origins" and "default_rule_set" only contain snake_case identifiers

	if !data.Origins.IsNull() && !data.Origins.IsUnknown() {
		originData := data.Origins.UnderlyingValue()
		if !originData.IsUnknown() {
			validateDynamicValue(path.Root("origins"), originData, "origins", &resp.Diagnostics)
		}
	}

	if !data.DefaultRuleSet.IsNull() && !data.DefaultRuleSet.IsUnknown() {
		defaultRuleSetData := data.DefaultRuleSet.UnderlyingValue()
		if !defaultRuleSetData.IsUnknown() {
			validateDynamicValue(path.Root("default_rule_set"), defaultRuleSetData, "default_rule_set", &resp.Diagnostics)
		}
	}
}

const environmentVersionUrlPattern = "/delivery-manager/v1/workspaces/%s/environments/%s/versions"

func createEnvironmentVersionCollectionUrl(host string, workspace string, environment string) string {
	return host + fmt.Sprintf(environmentVersionUrlPattern, workspace, environment)
}

func createEnvironmentVersionUrl(host string, workspace string, environment string, version int64) string {
	return host + fmt.Sprintf(environmentVersionUrlPattern, workspace, environment) + fmt.Sprintf("/%d", version)
}
