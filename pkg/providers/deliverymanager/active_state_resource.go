package deliverymanager

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/resource_active_state"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = (*activeStateResource)(nil)
	_ resource.ResourceWithConfigure   = (*activeStateResource)(nil)
	_ resource.ResourceWithImportState = (*activeStateResource)(nil)
)

const (
	activeStateTimeout      = 60 * time.Minute
	activeStatePollInterval = 5 * time.Second
	activeStateDeleteKey    = "active_state_delete"
	activeStateConsent      = "deactivate_removed_hostname_sets"
	activeStateSets         = "hostname_sets"
	stagingNetwork          = "AKAMAI_STAGING"
	productionNetwork       = "AKAMAI_PRODUCTION"
)

type activeStateResource struct {
	egClient *client.EdgegridClient
}

func NewActiveStateResource() resource.Resource {
	return &activeStateResource{}
}

func (r *activeStateResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "CONFIGURE active state")
	if req.ProviderData == nil {
		return
	}
	metaConfig, ok := req.ProviderData.(meta.Meta)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected meta.Meta, got %T.", req.ProviderData))
		return
	}
	r.egClient = client.New(metaConfig)
}

func (r *activeStateResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Info(ctx, "METADATA active state")
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "active_state"
}

func (r *activeStateResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resource_active_state.ActiveStateResourceSchema(ctx)
	attributes := resp.Schema.Attributes
	for _, key := range []string{"workspace_name", "environment_name", "network"} {
		field := attributes[key].(schema.StringAttribute)
		field.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
		if key == "network" {
			field.Validators = []validator.String{stringvalidator.OneOf(stagingNetwork, productionNetwork)}
		} else {
			field.Required, field.Optional = true, false
		}
		attributes[key] = field
	}

	// The API accepts an array. Terraform compares the routed hostname sets without ordering.
	sets := attributes[activeStateSets].(schema.ListNestedAttribute)
	attributes[activeStateSets] = schema.SetNestedAttribute{
		NestedObject: sets.NestedObject, Required: sets.Required,
		Description: sets.Description, MarkdownDescription: sets.MarkdownDescription,
	}

	consent := attributes[activeStateConsent].(schema.BoolAttribute)
	consent.WriteOnly, consent.Computed, consent.Default = true, false, nil
	attributes[activeStateConsent] = consent
}

func (r *activeStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "CREATE active state")
	performActiveState(r, ctx, req.Plan, req.Config, &resp.State, &resp.Diagnostics)
}

func (r *activeStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "READ active state")
	record, diagnostics := req.Private.GetKey(ctx, activeStateDeleteKey)
	resp.Diagnostics.Append(diagnostics...)
	// Only the recorded deactivation can resolve a pending destroy. Aggregate state may describe a newer deployment.
	if resp.Diagnostics.HasError() || len(record) > 0 {
		return
	}
	_, endpoint := r.createActiveStateUrl(ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	httpResp, err := r.egClient.Get(endpoint)
	if err != nil {
		resp.Diagnostics.AddError("Unable to execute GET", err.Error())
		return
	}
	getResponse := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if getResponse == nil {
		return
	}
	resp.Diagnostics.Append(loadConfirmedActiveState(ctx, getResponse, &resp.State)...)
}

func (r *activeStateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "UPDATE active state")
	record, diagnostics := req.Private.GetKey(ctx, activeStateDeleteKey)
	resp.Diagnostics.Append(diagnostics...)
	// Terraform can plan against the current configuration before planning a destroy.
	if len(record) > 0 {
		resp.Diagnostics.AddError("Unresolved Active State Destroy",
			"Finish or reconcile the previous destroy before managing this deployment again.")
	}
	if !resp.Diagnostics.HasError() {
		performActiveState(r, ctx, req.Plan, req.Config, &resp.State, &resp.Diagnostics)
	}
}

func (r *activeStateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if (len(parts) != 2 && len(parts) != 3) || parts[0] == "" || parts[1] == "" ||
		(len(parts) == 3 && parts[2] != stagingNetwork && parts[2] != productionNetwork) {
		resp.Diagnostics.AddError("Invalid Active State Import ID",
			"Use workspace/environment for development, or workspace/environment/AKAMAI_STAGING or workspace/environment/AKAMAI_PRODUCTION.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("environment_name"), parts[1])...)
	if len(parts) == 3 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("network"), parts[2])...)
	}
}

func (r *activeStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "DELETE active state")
	record, diagnostics := req.Private.GetKey(ctx, activeStateDeleteKey)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspace, endpoint := r.createActiveStateUrl(ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, activeStateTimeout)
	defer cancel()
	receipt := map[string]string{}
	retryAfter := "0"
	if len(record) > 0 {
		// A destroy retry must follow the original activation even if a newer version is active.
		if err := json.Unmarshal(record, &receipt); err != nil || receipt["activationId"] == "" {
			resp.Diagnostics.AddError("Unknown Active State Destroy Outcome", activeStateReconcile)
			return
		}
	} else {
		httpResp, err := r.egClient.Delete(endpoint)
		if err != nil {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, activeStateDeleteKey, []byte("{}"))...)
			resp.Diagnostics.AddError("Unable to execute DELETE", err.Error()+". "+activeStateReconcile)
			return
		}
		if httpResp.StatusCode == http.StatusNoContent {
			handleDeleteResponse(httpResp, &resp.Diagnostics)
			return
		}
		responseDto := handlePutResponse(ctx, httpResp, &resp.Diagnostics)
		if httpResp.StatusCode != http.StatusAccepted {
			if httpResp.StatusCode < 400 || httpResp.StatusCode >= 500 || httpResp.StatusCode == http.StatusRequestTimeout {
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, activeStateDeleteKey, []byte("{}"))...)
				resp.Diagnostics.AddError("Unknown Active State Destroy Outcome", activeStateReconcile)
			}
			return
		}
		activationId, _ := responseDto["activationId"].(string)
		if activationId == "" {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, activeStateDeleteKey, []byte("{}"))...)
			resp.Diagnostics.AddError("Missing deactivation ID", activeStateReconcile)
			return
		}
		receipt["activationId"] = activationId
		value, _ := json.Marshal(receipt)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, activeStateDeleteKey, value)...)
		if resp.Diagnostics.HasError() {
			return
		}
		retryAfter = httpResp.Header.Get("Retry-After")
	}

	activationId := receipt["activationId"]
	pollUrl := r.createActivationUrl(workspace, activationId) + "?includeValidationResults=true"
	progress := "Deactivation " + activationId
	for {
		if err := waitForActiveStatePoll(ctx, retryAfter); err != nil {
			resp.Diagnostics.AddError("Unable to confirm deactivation", progress+": "+err.Error())
			return
		}
		httpResp, err := r.egClient.Get(pollUrl)
		if err != nil {
			resp.Diagnostics.AddError("Unable to execute GET", progress+": "+err.Error())
			return
		}
		pollResponseDto := handlePutResponse(ctx, httpResp, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Unable to confirm deactivation", progress+". Retrying destroy checks this activation.")
			return
		}
		status, _ := pollResponseDto["activationStatus"].(string)
		if status == "DEACTIVATED" {
			return
		}
		progress = fmt.Sprintf("Deactivation %s returned activationStatus %q.", activationId, status)
		retryAfter = httpResp.Header.Get("Retry-After")
		// Activation GET sends Retry-After while work is in flight. STAGED can still proceed.
		if status != "" && (retryAfter != "" || status == "STAGED") {
			continue
		}
		results, _ := pollResponseDto["validationResults"].(map[string]interface{})
		for _, kind := range []string{"errors", "warnings"} {
			problems, _ := results[kind].([]interface{})
			for _, entry := range problems {
				problem, _ := entry.(map[string]interface{})
				title, _ := problem["title"].(string)
				detail, _ := problem["detail"].(string)
				progress += fmt.Sprintf("\n%s: %s %s", kind, title, detail)
			}
		}
		resp.Diagnostics.AddError("Deactivation did not complete", progress)
		return
	}
}

func performActiveState(r *activeStateResource, ctx context.Context, reqPlan tfsdk.Plan, reqConfig tfsdk.Config, respState *tfsdk.State, respDiagnostics *diag.Diagnostics) {
	confirmed := tfsdk.State(reqPlan)
	workspace, url := r.createActiveStateUrl(ctx, confirmed, respDiagnostics)
	var consent types.Bool
	respDiagnostics.Append(reqConfig.GetAttribute(ctx, path.Root(activeStateConsent), &consent)...)
	if respDiagnostics.HasError() {
		return
	}
	if !reqPlan.Raw.IsFullyKnown() || consent.IsUnknown() {
		respDiagnostics.AddError("Incomplete active-state target", "The environment version, hostname sets and any configured removal consent must be known at apply.")
		return
	}
	skip := []string{"workspace_name", "environment_name", "network"}
	requestDto, diags := createDtoFromPlan(ctx, reqPlan, skip)
	respDiagnostics.Append(diags...)
	if respDiagnostics.HasError() {
		return
	}
	if consent.ValueBool() {
		requestDto["deactivateRemovedHostnameSets"] = true
	}
	ctx, cancel := context.WithTimeout(ctx, activeStateTimeout)
	defer cancel()
	httpResp, err := r.egClient.Put(url, requestDto)
	if err != nil {
		respDiagnostics.AddError("Unable to execute PUT", err.Error())
		return
	}
	responseDto := handlePutResponse(ctx, httpResp, respDiagnostics)
	if respDiagnostics.HasError() {
		return
	}
	if location, err := httpResp.Location(); err == nil {
		url = strings.TrimRight(r.egClient.Host, "/") + location.RequestURI()
	}
	for responseDto["status"] == "PENDING" {
		if err := waitForActiveStatePoll(ctx, httpResp.Header.Get("Retry-After")); err != nil {
			respDiagnostics.AddError("Unable to confirm active state", fmt.Sprintf("Last status PENDING, latest activation %v: %s", responseDto["latestActivationId"], err))
			return
		}
		httpResp, err = r.egClient.Get(url)
		if err != nil {
			respDiagnostics.AddError("Unable to execute GET", err.Error())
			return
		}
		responseDto = handlePutResponse(ctx, httpResp, respDiagnostics)
		if respDiagnostics.HasError() {
			return
		}
	}
	switch responseDto["status"] {
	case "ACTIVE":
		respDiagnostics.Append(loadConfirmedActiveState(ctx, responseDto, &confirmed)...)
		if respDiagnostics.HasError() {
			return
		}
		if !confirmed.Raw.Equal(reqPlan.Raw) {
			respDiagnostics.AddError("Unexpected active versions", "The versions in currentlyActive do not match the requested environment and hostname set versions.")
			return
		}
	case "FAILED":
		activationId, _ := responseDto["latestActivationId"].(string)
		if activationId == "" {
			respDiagnostics.AddError("Active state FAILED", "Delivery Manager did not return a latestActivationId.")
			return
		}
		pollUrl := r.createActivationUrl(workspace, activationId) + "?includeValidationResults=true"
		httpResp, err := r.egClient.Get(pollUrl)
		if err != nil {
			respDiagnostics.AddError("Active state FAILED", "Unable to read activation "+activationId+": "+err.Error())
			return
		}
		activation := handlePutResponse(ctx, httpResp, respDiagnostics)
		if respDiagnostics.HasError() {
			return
		}
		body, _ := json.Marshal(activation)
		respDiagnostics.AddError("Active state FAILED", fmt.Sprintf("Activation %s\n%s", activationId, body))
		return
	default:
		respDiagnostics.AddError("Active state did not reach ACTIVE", fmt.Sprintf("Status %v, latest activation %v.", responseDto["status"], responseDto["latestActivationId"]))
		return
	}
	respState.Raw = reqPlan.Raw
}

const activeStateReconcile = "The service may have accepted the DELETE. Check activation history and confirmed active state before detaching or reimporting this deployment. Terraform will not send another DELETE for it."

func (r *activeStateResource) createActiveStateUrl(ctx context.Context, state tfsdk.State, diags *diag.Diagnostics) (string, string) {
	var workspace, environment, network types.String
	diags.Append(state.GetAttribute(ctx, path.Root("workspace_name"), &workspace)...)
	diags.Append(state.GetAttribute(ctx, path.Root("environment_name"), &environment)...)
	diags.Append(state.GetAttribute(ctx, path.Root("network"), &network)...)
	endpoint := strings.TrimRight(r.egClient.Host, "/") + "/delivery-manager/v1/workspaces/" + url.PathEscape(workspace.ValueString()) +
		"/environments/" + url.PathEscape(environment.ValueString()) + "/active-state"
	if network.ValueString() != "" {
		endpoint += "?" + url.Values{"network": {network.ValueString()}}.Encode()
	}
	return workspace.ValueString(), endpoint
}

func (r *activeStateResource) createActivationUrl(workspace, activationID string) string {
	return strings.TrimRight(r.egClient.Host, "/") + "/delivery-manager/v1/workspaces/" + url.PathEscape(workspace) +
		"/activations/" + url.PathEscape(activationID)
}

func loadConfirmedActiveState(ctx context.Context, response map[string]interface{}, state *tfsdk.State) diag.Diagnostics {
	currentlyActive, _ := response["currentlyActive"].(map[string]interface{})
	if currentlyActive["environmentVersion"] == nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("No confirmed deployment", "Delivery Manager did not return a currently active environment version.")}
	}
	skip := []string{"workspace_name", "environment_name", "network", activeStateConsent}
	return loadDataIntoState(ctx, currentlyActive, state, skip)
}

func waitForActiveStatePoll(ctx context.Context, retryAfter string) error {
	delay := activeStatePollInterval
	if seconds, err := strconv.ParseUint(retryAfter, 10, 32); err == nil {
		delay = time.Duration(seconds) * time.Second
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
