// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/providers/deliverymanager/resource_activation"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource               = (*activationResource)(nil)
	_ resource.ResourceWithConfigure  = (*activationResource)(nil)
	_ resource.ResourceWithModifyPlan = (*activationResource)(nil)
)

type activationResource struct {
	egClient *client.EdgegridClient
}

func NewActivationResource() resource.Resource {
	return &activationResource{}
}

func (r *activationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE activation")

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

func (r *activationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA activation")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "activation"
}

func (r *activationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_activation.ActivationResourceSchema(ctx)
}

func (r *activationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE activation")
	performActivation(r, ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *activationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ activation")

	var workspaceName string
	var activationId string

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_name"), &workspaceName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("activation_id"), &activationId)...)

	if resp.Diagnostics.HasError() {
		return
	}

	url := createActivationUrl(r.egClient.Host, workspaceName, activationId)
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

func (r *activationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE activation")
	performActivation(r, ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *activationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE activation")

	// TODO: what should delete do? is this how we want to deactivate?
}

func (r *activationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	tflog.Info(ctx, "MODIFY PLAN activation")
	resp.RequiresReplace.Append(path.Root("workspace_name"))
}

const activationUrlPattern = "/delivery-manager/v1/workspaces/%s/activations"

func createActivationCollectionUrl(host string, workspace string) string {
	return host + fmt.Sprintf(activationUrlPattern, workspace)
}

func createActivationUrl(host string, workspace string, activation_id string) string {
	return host + fmt.Sprintf(activationUrlPattern, workspace) + fmt.Sprintf("/%s", activation_id)
}

func isActivationPending(status string) bool {
	var result = false

	switch status {
	case "ACCEPTED", "PENDING", "PENDING_VALIDATION", "STAGED", "PENDING_FULL_ROLLOUT", "PENDING_MONITORING":
		result = true
	default:
		result = false
	}

	return result
}

/*
 * Creates a new activation resource for each call
 */
func performActivation(r *activationResource, ctx context.Context, reqPlan tfsdk.Plan, respState *tfsdk.State, respDiagnostics *diag.Diagnostics) {
	var data resource_activation.ActivationModel

	respDiagnostics.Append(reqPlan.Get(ctx, &data)...)
	if respDiagnostics.HasError() {
		return
	}

	skip := []string{"workspace_name", "activation_status", "activation_id"}
	requestDto, diags := createDtoFromPlan(ctx, reqPlan, skip)
	respDiagnostics.Append(diags...)
	if respDiagnostics.HasError() {
		return
	}

	url := createActivationCollectionUrl(r.egClient.Host, data.WorkspaceName.ValueString())
	tflog.Info(ctx, fmt.Sprintf("Configuring url to %s", url))

	httpResp, err := r.egClient.Post(url, requestDto)
	if err != nil {
		respDiagnostics.AddError(
			"Unable to execute POST",
			fmt.Sprintf("Error: %s", err),
		)
		return
	}

	responseDto := handlePostResponse(ctx, httpResp, respDiagnostics)
	if respDiagnostics.HasError() {
		return
	}

	activationId, ok := responseDto["activationId"].(string)
	if !ok {
		respDiagnostics.AddError(
			"Unable to parse 'activationId'",
			"'activationId' is expected to be a string type",
		)
		return
	}

	data.ActivationId = types.StringValue(activationId)

	activationStatus, ok := responseDto["activationStatus"].(string)
	if !ok {
		respDiagnostics.AddError(
			"Unable to parse 'activationStatus'",
			"'activationStatus' missing",
		)
		return
	}

	pollUrl := createActivationUrl(r.egClient.Host, data.WorkspaceName.ValueString(), activationId)

	// always request validation results when polling so we can surface errors/warnings
	if strings.Contains(pollUrl, "?") {
		pollUrl = pollUrl + "&includeValidationResults=true"
	} else {
		pollUrl = pollUrl + "?includeValidationResults=true"
	}

	tflog.Info(ctx, fmt.Sprintf("Configuring poll url to %s", pollUrl))

	// retain the most recent response DTO (POST may already include validation results)
	finalResponseDto := responseDto

	// poll status until activated or failed
	for as := activationStatus; isActivationPending(as); {
		pollResp, err := r.egClient.Get(pollUrl)
		if err != nil {
			respDiagnostics.AddError(
				"Unable to execute GET",
				fmt.Sprintf("Error: %s", err),
			)
			return
		}
		pollResponseDto := handlePostResponse(ctx, pollResp, respDiagnostics)
		if respDiagnostics.HasError() {
			return
		}

		// update activation status from poll response and retain the DTO
		as, ok = pollResponseDto["activationStatus"].(string)
		if !ok {
			respDiagnostics.AddError(
				"Unable to parse 'activationStatus'",
				"'activationStatus' missing",
			)
			return
		}
		activationStatus = as

		finalResponseDto = pollResponseDto

		tflog.Info(ctx, fmt.Sprintf("activationStatus is now %s", activationStatus))

		retryAfter, err := strconv.Atoi(pollResp.Header.Get("Retry-After"))
		if err == nil {
			tflog.Info(ctx, fmt.Sprintf("waiting %d before next poll", retryAfter))
			time.Sleep(time.Duration(retryAfter) * time.Second)
		}
	}

	if activationStatus != "ACTIVE" {
		// attempt to surface useful diagnostic information when activation fails
		var details strings.Builder

		if finalResponseDto != nil {
			// If the activation ended with an ERROR status, surface top-level error fields
			if activationStatus == "ERROR" {
				if m, ok := finalResponseDto["message"].(string); ok && m != "" {
					details.WriteString(fmt.Sprintf("message: %s\n", m))
				}
				if d, ok := finalResponseDto["detail"].(string); ok && d != "" {
					details.WriteString(fmt.Sprintf("detail: %s\n", d))
				}
				if e, ok := finalResponseDto["error"].(string); ok && e != "" {
					details.WriteString(fmt.Sprintf("error: %s\n", e))
				}
				if av, ok := finalResponseDto["availableActions"]; ok {
					details.WriteString(fmt.Sprintf("availableActions: %v\n", av))
				}
			}

			// include any validation results (errors/warnings) if present
			if vr, ok := finalResponseDto["validationResults"].(map[string]interface{}); ok {
				if errs, ok := vr["errors"].([]interface{}); ok && len(errs) > 0 {
					details.WriteString("Errors:\n")
					for _, e := range errs {
						if em, ok := e.(map[string]interface{}); ok {
							title, _ := em["title"].(string)
							det, _ := em["detail"].(string)
							typ, _ := em["type"].(string)
							details.WriteString(fmt.Sprintf("- %s: %s (%s)\n", title, det, typ))
						} else {
							details.WriteString(fmt.Sprintf("- %v\n", e))
						}
					}
				}

				if warns, ok := vr["warnings"].([]interface{}); ok && len(warns) > 0 {
					details.WriteString("Warnings:\n")
					for _, w := range warns {
						if wm, ok := w.(map[string]interface{}); ok {
							title, _ := wm["title"].(string)
							det, _ := wm["detail"].(string)
							typ, _ := wm["type"].(string)
							details.WriteString(fmt.Sprintf("- %s: %s (%s)\n", title, det, typ))
						} else {
							details.WriteString(fmt.Sprintf("- %v\n", w))
						}
					}
				}
			}
		}

		if details.Len() > 0 {
			title := "Activation pre-validation failed"
			if activationStatus == "ERROR" {
				title = "Activation failed with ERROR"
			}
			respDiagnostics.AddError(title,
				fmt.Sprintf("activation %s status=%s\n%s", activationId, activationStatus, details.String()))
			return
		}

		respDiagnostics.AddError("Activation was not successful",
			"Please try again")
		return
	}

	data.ActivationStatus = types.StringValue(activationStatus)

	// Save data into Terraform state
	respDiagnostics.Append(respState.Set(ctx, &data)...)

	if respDiagnostics.HasError() {
		return
	}
	tflog.Info(ctx, fmt.Sprintf("AFTER CREATE state %+v", respState))

}
