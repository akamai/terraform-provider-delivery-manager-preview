package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/datasource_variable_set_akamai_variables"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*variableSetAkamaiVariablesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*variableSetAkamaiVariablesDataSource)(nil)
)

type variableSetAkamaiVariablesDataSource struct {
	egClient *client.EdgegridClient
}

func NewVariableSetAkamaiVariablesDataSource() datasource.DataSource {
	return &variableSetAkamaiVariablesDataSource{}
}

func (d *variableSetAkamaiVariablesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	metaConfig, ok := req.ProviderData.(meta.Meta)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected meta.Meta, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.egClient = client.New(metaConfig)
}

func (d *variableSetAkamaiVariablesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "variable_set_akamai_variables"
}

func (d *variableSetAkamaiVariablesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_variable_set_akamai_variables.VariableSetAkamaiVariablesDataSourceSchema(ctx)
}

func (d *variableSetAkamaiVariablesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "READ DATASOURCE variable_set_akamai_variables")

	httpResp, err := d.egClient.Get(d.egClient.Host + "/delivery-manager/v1/variable-set/akamai-variables")
	if err != nil {
		resp.Diagnostics.AddError("Unable to execute GET", fmt.Sprintf("Error: %s", err))
		return
	}

	response := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if response == nil {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError(
				"Unable to read Akamai system variables",
				"The GET request for variable-set akamai-variables returned no data.",
			)
		}
		return
	}

	resp.Diagnostics.Append(loadDataIntoState(ctx, response, &resp.State, nil)...)
}
