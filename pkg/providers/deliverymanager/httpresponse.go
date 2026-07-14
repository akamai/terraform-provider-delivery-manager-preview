// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

/*
 * Performs error handling on the response from the POST request (create operation)
 */
func handlePostResponse(ctx context.Context, httpResp *http.Response, diags *diag.Diagnostics) map[string]interface{} {
	// currently the same as the PUT response
	return handlePutResponse(ctx, httpResp, diags)
}

/*
 * Performs error handling on the response from the PUT request (modify operation)
 */
func handlePutResponse(ctx context.Context, httpResp *http.Response, diags *diag.Diagnostics) map[string]interface{} {
	defer httpResp.Body.Close()
	if httpResp.StatusCode >= 400 {

		body, err := ioutil.ReadAll(httpResp.Body)
		if err != nil {
			diags.AddError(
				"Unable to read response body",
				fmt.Sprintf("error: %s", err),
			)
			return nil
		}
		diags.AddError(
			"REST API returned error status",
			fmt.Sprintf("%d %s", httpResp.StatusCode, body),
		)
		return nil
	}

	var putResponse map[string]interface{}
	decoder := json.NewDecoder(httpResp.Body)
	decoder.UseNumber()
	for {
		err := decoder.Decode(&putResponse)
		if err == io.EOF {
			break
		}
		if err != nil {
			diags.AddError(
				"Unable to read response to http GET",
				fmt.Sprintf("Error: %s", err),
			)
			return nil
		}
	}

	tflog.Info(ctx, fmt.Sprintf("Received response from REST API: %v", putResponse))
	return putResponse
}

/*
 * Performs error handling for reading a GET response.
 * The response body json is deserialized into a map[string]interface{} structure for processing
 * returns a map[string]interface{} with the data, or nil if there was a problem or early return
 */
func handleGetResponse(ctx context.Context, httpResp *http.Response, state *tfsdk.State, diags *diag.Diagnostics) map[string]interface{} {
	defer httpResp.Body.Close()

	// treat 404 as a signal to recreate resource
	if httpResp.StatusCode == http.StatusNotFound {
		state.RemoveResource(ctx)
		return nil
	}

	if httpResp.StatusCode >= 400 {
		body, err := ioutil.ReadAll(httpResp.Body)
		if err != nil {
			diags.AddError(
				"Unable to read response body",
				fmt.Sprintf("Error: %s", err),
			)
			return nil
		}
		diags.AddError(
			"REST API returned error status",
			fmt.Sprintf("%d %s", httpResp.StatusCode, body),
		)
		return nil
	}

	var getResponse map[string]interface{}
	decoder := json.NewDecoder(httpResp.Body)
	decoder.UseNumber()
	for {
		err := decoder.Decode(&getResponse)
		if err == io.EOF {
			break
		}
		if err != nil {
			diags.AddError(
				"Unable to read response to http GET",
				fmt.Sprintf("Error: %s", err),
			)
			return nil
		}
	}

	tflog.Info(ctx, fmt.Sprintf("Received response from REST API: %v", getResponse))
	return getResponse
}

func handleDeleteResponse(httpResp *http.Response, diags *diag.Diagnostics) {
	defer httpResp.Body.Close()
	if httpResp.StatusCode >= 400 {
		body, err := ioutil.ReadAll(httpResp.Body)
		if err != nil {
			diags.AddError(
				"Unable to read response body",
				"wtf",
			)
			return
		}
		diags.AddError(
			"REST API returned error status",
			fmt.Sprintf("%d %s", httpResp.StatusCode, body),
		)
		return
	}
}
