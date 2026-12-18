package deliverymanager

import (
	"context"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/datasource_environment"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestEnvironmentDataSourceClearsMissingDevelopmentTestAccess(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []string{"omitted", "null"} {
		t.Run(tc, func(t *testing.T) {
			state := tfsdk.State{Schema: datasource_environment.EnvironmentDataSourceSchema(ctx)}
			state.RemoveResource(ctx)
			response := map[string]any{
				"profile":               map[string]any{"useCase": "PRODUCTION"},
				"developmentTestAccess": map[string]any{"testDnsHostname": "preview.example.test"},
			}
			read := func() datasource_environment.EnvironmentModel {
				t.Helper()
				if diags := loadDataIntoState(ctx, response, &state, nil); diags.HasError() {
					t.Fatal(diags)
				}
				var model datasource_environment.EnvironmentModel
				if diags := state.Get(ctx, &model); diags.HasError() {
					t.Fatal(diags)
				}
				return model
			}
			if got := read().DevelopmentTestAccess.TestDnsHostname.ValueString(); got != "preview.example.test" {
				t.Fatalf("unexpected test hostname %q", got)
			}
			delete(response, "developmentTestAccess")
			if tc == "null" {
				response["developmentTestAccess"] = nil
			}
			model := read()
			if !model.DevelopmentTestAccess.IsNull() || model.Profile.UseCase.ValueString() != "PRODUCTION" {
				t.Fatalf("expected null development test access and the production profile")
			}
		})
	}
}
