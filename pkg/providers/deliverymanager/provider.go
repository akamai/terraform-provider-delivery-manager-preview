package deliverymanager

import (
	"sync"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/subprovider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type (
	EnvironmentsProvider struct{}

	option func(p *EnvironmentsProvider)
)

var (
	once sync.Once
	inst *EnvironmentsProvider
)

var (
	_ subprovider.Subprovider = &EnvironmentsProvider{}
)

func NewSubprovider(opts ...option) *EnvironmentsProvider {
	once.Do(func() {
		inst = &EnvironmentsProvider{}

		for _, opt := range opts {
			opt(inst)
		}
	})

	return inst
}

// SDKResources returns the resources implemented using terraform-plugin-sdk
func (p *EnvironmentsProvider) SDKResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{}
}

// SDKDataSources returns the data sources implemented using terraform-plugin-sdk
func (p *EnvironmentsProvider) SDKDataSources() map[string]*schema.Resource {
	return map[string]*schema.Resource{}
}

// FrameworkResources returns the resources implemented using terraform-plugin-framework
func (p *EnvironmentsProvider) FrameworkResources() []func() resource.Resource {
	return []func() resource.Resource{
		NewWorkspaceResource,
		NewHostnameSetResource,
		NewHostnameSetVersionResource,
		NewEnvironmentResource,
		NewEnvironmentVersionResource,
		NewWorkspaceVariableSetVersionResource,
		NewCustomRuleSetResource,
		NewCustomRuleSetVersionResource,
		NewActivationResource,
		NewEdgeHostnameResource,
	}
}

// FrameworkDataSources returns the data sources implemented using terraform-plugin-framework
func (p *EnvironmentsProvider) FrameworkDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewWorkspaceDataSource,
		NewHostnameSetDataSource,
		NewEnvironmentDataSource,
		NewCustomRuleSetDataSource,
		NewVariableSetDataTypesDataSource,
		NewVariableSetAkamaiVariablesDataSource,
		// TODO: data sources go here
	}
}
