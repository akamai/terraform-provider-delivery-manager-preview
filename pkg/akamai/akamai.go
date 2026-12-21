// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

// Package akamai allows to initialize and set up Akamai Provider.
package akamai

import (
	"fmt"

	"github.com/akamai/terraform-provider-delivery-manager-preview/version"
)

const (
	// ProviderRegistryPath is the path for the provider in the terraform registry.
	ProviderRegistryPath = "registry.terraform.io/akamai/delivery-manager-preview"

	// ProviderName is the name of the provider.
	ProviderName = "terraform-provider-delivery-manager-preview"
)

func userAgent(terraformVersion string) string {
	return fmt.Sprintf("Terraform/%s (+https://www.terraform.io) %s/%s", terraformVersion,
		ProviderName, version.ProviderVersion)
}
