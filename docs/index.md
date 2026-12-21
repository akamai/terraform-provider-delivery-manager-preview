---
page_title: "Provider: Akamai Delivery Manager"
description: |-
  Use the Akamai Delivery Manager Terraform provider to manage Delivery Manager workspaces, environments, hostname sets, and activations.
---

# Akamai Delivery Manager Provider

The Akamai Delivery Manager provider lets you manage and provision Akamai Delivery Manager resources using Terraform.

## Authentication

The provider authenticates using Akamai EdgeGrid credentials. Set up a `~/.edgerc` file or use environment variables:

```terraform
terraform {
  required_providers {
    akamai = {
      source  = "akamai/delivery-manager-preview"
      version = "~> 1.0"
    }
  }
}

provider "akamai" {
  edgerc         = "~/.edgerc"
  config_section = "default"
}
```

## Resources

| Resource | Description |
|---|---|
| [akamai_deliverymanager_workspace](resources/akamai_deliverymanager_workspace) | Manage a Delivery Manager workspace |
| [akamai_deliverymanager_environment](resources/akamai_deliverymanager_environment) | Manage an environment within a workspace |
| [akamai_deliverymanager_environment_version](resources/akamai_deliverymanager_environment_version) | Manage a versioned environment configuration |
| [akamai_deliverymanager_hostname_set](resources/akamai_deliverymanager_hostname_set) | Manage a hostname set |
| [akamai_deliverymanager_hostname_set_version](resources/akamai_deliverymanager_hostname_set_version) | Manage a versioned hostname set configuration |
| [akamai_deliverymanager_custom_rule_set](resources/akamai_deliverymanager_custom_rule_set) | Manage a custom rule set |
| [akamai_deliverymanager_custom_rule_set_version](resources/akamai_deliverymanager_custom_rule_set_version) | Manage a versioned custom rule set |
| [akamai_deliverymanager_active_state](resources/akamai_deliverymanager_active_state) | Manage the active environment version and hostname sets on a network |
| [akamai_deliverymanager_edge_hostname](resources/akamai_deliverymanager_edge_hostname) | Manage an edge hostname |

## Data Sources

| Data Source | Description |
|---|---|
| [akamai_deliverymanager_workspace](data-sources/akamai_deliverymanager_workspace) | Read a Delivery Manager workspace |
| [akamai_deliverymanager_environment](data-sources/akamai_deliverymanager_environment) | Read an environment |
| [akamai_deliverymanager_hostname_set](data-sources/akamai_deliverymanager_hostname_set) | Read a hostname set |
| [akamai_deliverymanager_custom_rule_set](data-sources/akamai_deliverymanager_custom_rule_set) | Read a custom rule set |
