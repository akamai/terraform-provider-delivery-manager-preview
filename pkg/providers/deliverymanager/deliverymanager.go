// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"github.com/akamai/terraform-provider-akamai/v9/pkg/providers/registry"
)

func init() {
	registry.RegisterSubprovider(NewSubprovider())
}
