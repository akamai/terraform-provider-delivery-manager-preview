# RELEASE NOTES

## 1.0.0 (Unreleased)

#### FEATURES:

* DeliveryManager
  * Added `akamai_deliverymanager_workspace` resource — manages the lifecycle of a Delivery Manager workspace.
  * Added `akamai_deliverymanager_hostname_set` resource — manages hostname sets within a workspace.
  * Added `akamai_deliverymanager_hostname_set_version` resource — manages versioned snapshots of a hostname set.
  * Added `akamai_deliverymanager_environment` resource — manages environments within a workspace.
  * Added `akamai_deliverymanager_environment_version` resource — manages versioned snapshots of an environment.
  * Added `akamai_deliverymanager_custom_rule_set` resource — manages custom rule sets within an environment.
  * Added `akamai_deliverymanager_custom_rule_set_version` resource — manages versioned snapshots of a custom rule set.
  * Added `akamai_deliverymanager_activation` resource — manages activations with asynchronous polling until `ACTIVE` status.
  * Added `akamai_deliverymanager_workspace` data source — reads a workspace by name.
  * Added `akamai_deliverymanager_hostname_set` data source — reads a hostname set by workspace and hostname set name.
  * Added `akamai_deliverymanager_environment` data source — reads an environment by workspace and environment name.
  * Added `akamai_deliverymanager_custom_rule_set` data source — reads a custom rule set by workspace, environment, and rule set name.
