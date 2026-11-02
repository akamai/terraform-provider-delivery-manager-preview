package deliverymanager

import (
	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/providers/registry"
)

func init() {
	registry.RegisterSubprovider(NewSubprovider())
}
