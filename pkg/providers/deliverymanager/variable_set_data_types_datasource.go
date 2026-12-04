package deliverymanager

import (
	"context"
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/client"
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/deliverymanager/datasource_variable_set_data_types"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/meta"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*variableSetDataTypesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*variableSetDataTypesDataSource)(nil)
)

type variableSetDataTypesDataSource struct {
	egClient *client.EdgegridClient
}

func NewVariableSetDataTypesDataSource() datasource.DataSource {
	return &variableSetDataTypesDataSource{}
}

func (d *variableSetDataTypesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *variableSetDataTypesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + ProviderNamespace + "variable_set_data_types"
}

func (d *variableSetDataTypesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_variable_set_data_types.VariableSetDataTypesDataSourceSchema(ctx)
}

func (d *variableSetDataTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "READ DATASOURCE variable_set_data_types")

	httpResp, err := d.egClient.Get(d.egClient.Host + "/delivery-manager/v1/variable-set/data-types")
	if err != nil {
		resp.Diagnostics.AddError("Unable to execute GET", fmt.Sprintf("Error: %s", err))
		return
	}

	response := handleGetResponse(ctx, httpResp, &resp.State, &resp.Diagnostics)
	if response == nil {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError(
				"Unable to read variable data types",
				"The GET request for variable-set data-types returned no data.",
			)
		}
		return
	}

	resp.Diagnostics.Append(loadDataIntoState(ctx, response, &resp.State, nil)...)
}
