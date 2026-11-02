package deliverymanager

import (
	"context"
	"fmt"
	"net/url"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_hostname_set_version"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*hostnameSetVersionResource)(nil)
	_ resource.ResourceWithConfigure  = (*hostnameSetVersionResource)(nil)
	_ resource.ResourceWithModifyPlan = (*hostnameSetVersionResource)(nil)
)

type hostnameSetVersionResource struct {
	egClient *client.EdgegridClient
}

func NewHostnameSetVersionResource() resource.Resource {
	return &hostnameSetVersionResource{}
}

func (r *hostnameSetVersionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE hostname_set_version")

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

func (r *hostnameSetVersionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA hostname_set_version")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "hostname_set_version"
}

func (r *hostnameSetVersionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_hostname_set_version.HostnameSetVersionResourceSchema(ctx)
}

func (r *hostnameSetVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE hostname_set_version")

	var data resource_hostname_set_version.HostnameSetVersionModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "hostname_set_name", "validate_ownership_now", "validate_ownership_method"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.HostnameSetName.ValueString()) + "?reuseVersions=true"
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

func (r *hostnameSetVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ hostname_set_version")

	var workspaceName string
	var hostnameSetName string
	var version int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("hostname_set_name"), &hostnameSetName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &version)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var validateNow types.Bool
	var validateMethod types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("validate_ownership_now"), &validateNow)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("validate_ownership_method"), &validateMethod)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := createHostnameSetVersionUrl(r.egClient.Host, workspaceName, hostnameSetName, version) + validateOwnershipQuery(validateNow, validateMethod)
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

	skip := []string{"workspace_name", "hostname_set_name", "validate_ownership_now", "validate_ownership_method"}
	d := loadDataIntoState(ctx, getResponse, &resp.State, skip)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("AFTER READ state %v", resp.State))
}

func (r *hostnameSetVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE hostname_set_version")

	var data resource_hostname_set_version.HostnameSetVersionModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "hostname_set_name", "validate_ownership_now", "validate_ownership_method"}
	requestDto, diags := createDtoFromPlan(ctx, req.Plan, skip)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// note: for update of versioned resource, we do a "create-a-new-version" operation by POSTing
	// to the versions resource.  reuseVersions=true ensures that if the content we are presenting
	// is already in a version, we'll just get a reference to the existing version instead of a
	// new version

	url := createHostnameSetVersionCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString(), data.HostnameSetName.ValueString()) + "?reuseVersions=true"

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

func (r *hostnameSetVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE hostname_set_version")
}

func (r *hostnameSetVersionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN hostname_set_version")

	resp.RequiresReplace.Append(path.Root("workspace_name"))
	resp.RequiresReplace.Append(path.Root("hostname_set_name"))
}

const hostnameSetVersionUrlPattern = "/delivery-manager/v1/workspaces/%s/hostname-sets/%s/versions"

func createHostnameSetVersionCollectionUrl(host string, workspace string, hostname_set string) string {
	return host + fmt.Sprintf(hostnameSetVersionUrlPattern, workspace, hostname_set)
}

func createHostnameSetVersionUrl(host string, workspace string, hostname_set string, version int64) string {
	return host + fmt.Sprintf(hostnameSetVersionUrlPattern, workspace, hostname_set) + fmt.Sprintf("/%d", version)
}

// validateOwnershipQuery builds the optional ownership-validation query string for the GET of a
// hostname set version, the only operation that accepts these parameters.
func validateOwnershipQuery(now types.Bool, method types.String) string {
	if now.IsNull() || now.IsUnknown() || !now.ValueBool() {
		return ""
	}
	query := "?validateOwnershipNow=true"
	if !method.IsNull() && !method.IsUnknown() && method.ValueString() != "" {
		query += "&validateOwnershipMethod=" + url.QueryEscape(method.ValueString())
	}
	return query
}
