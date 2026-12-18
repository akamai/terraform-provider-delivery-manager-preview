package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_custom_rule_set_version"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*customRuleSetVersionResource)(nil)
	_ resource.ResourceWithConfigure  = (*customRuleSetVersionResource)(nil)
	_ resource.ResourceWithModifyPlan = (*customRuleSetVersionResource)(nil)
)

type customRuleSetVersionResource struct {
	egClient *client.EdgegridClient
}

func NewCustomRuleSetVersionResource() resource.Resource {
	return &customRuleSetVersionResource{}
}

func (r *customRuleSetVersionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE custom_rule_set_version")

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

func (r *customRuleSetVersionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA custom_rule_set_version")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "custom_rule_set_version"
}

func (r *customRuleSetVersionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_custom_rule_set_version.CustomRuleSetVersionResourceSchema(ctx)
}

func (r *customRuleSetVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE custom_rule_set_version")

	var data resource_custom_rule_set_version.CustomRuleSetVersionModel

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

	url := createCustomRuleSetVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString(), data.RuleSetName.ValueString()) + "?reuseVersions=true"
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

func (r *customRuleSetVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ custom_rule_set_version")

	var workspaceName string
	var environmentName string
	var ruleSetName string
	var version int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("environment_name"), &environmentName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("rule_set_name"), &ruleSetName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &version)...)

	if resp.Diagnostics.HasError() {
		return
	}

	url := createCustomRuleSetVersionUrl(r.egClient.Host, workspaceName, environmentName, ruleSetName, version)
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

func (r *customRuleSetVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE custom_rule_set_version")
	var data resource_custom_rule_set_version.CustomRuleSetVersionModel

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

	// note: for update of versioned resource, we do a "create-a-new-version" operation by POSTing
	// to the versions resource.  reuseVersions=true ensures that if the content we are presenting
	// is already in a version, we'll just get a reference to the existing version instead of a
	// new version

	url := createCustomRuleSetVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.EnvironmentName.ValueString(), data.RuleSetName.ValueString()) + "?reuseVersions=true"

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

func (r *customRuleSetVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE custom_rule_set_version")
}

func (r *customRuleSetVersionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN custom_rule_set_version")

	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("environment_name"))
	resp.RequiresReplace.Append(path.Root("rule_set_name"))
}

func (r *customRuleSetVersionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	tflog.Info(ctx, "VALIDATE CONFIG custom_rule_set_version")
	var data resource_custom_rule_set_version.CustomRuleSetVersionModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// check that object keys in "rules" only contain snake_case identifiers

	if !data.Rules.IsNull() && !data.Rules.IsUnknown() {
		rulesData := data.Rules.UnderlyingValue()
		if !rulesData.IsUnknown() {
			validateDynamicValue(path.Root("rules"), rulesData, "rules", &resp.Diagnostics)
		}
	}
}

const customRuleSetVersionUrlPattern = "/delivery-manager/v1/workspaces/%s/environments/%s/rule-sets/%s/versions"

func createCustomRuleSetVersionCollectionUrl(host string, workspace string, environment string, rule_set string) string {
	return host + fmt.Sprintf(customRuleSetVersionUrlPattern, workspace, environment, rule_set)
}

func createCustomRuleSetVersionUrl(host string, workspace string, environment string, rule_set string, version int64) string {
	return host + fmt.Sprintf(customRuleSetVersionUrlPattern, workspace, environment, rule_set) + fmt.Sprintf("/%d", version)
}
