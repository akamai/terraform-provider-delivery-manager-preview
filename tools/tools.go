// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build tools

// Package tools is used for managing developer tools for this project
package tools

//go:generate go install golang.org/x/tools/cmd/goimports
//go:generate go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs

import (
	_ "github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs"
	_ "golang.org/x/tools/cmd/goimports"
)
