Terraform provider for Akamai Delivery Manager 
========================================

[![License: MPL-2.0](https://img.shields.io/badge/License-MPL--2.0-blue.svg)](LICENSE)

NOTE: This Delivery Manager provider is a preview implementation. It may be changed or removed in a future release.


Use the Delivery Manager Provider to manage and provision your Akamai Delivery Manager configurations in Terraform.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform) 1.0.x or newer (tested with 1.16.7)
- Go 1.25.12 or newer (for building from source)

## Installation

Once the preview release is available in the Terraform Registry, add it to your Terraform configuration and run `terraform init`.

```hcl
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

### Migrating an existing workspace

If `terraform providers` lists `akamai/delivery-manager` in your state, update the source address in each module. In each affected Terraform workspace, run the following command to associate the existing resources with the preview provider, then run `terraform init` and review `terraform plan`.

```sh
terraform state replace-provider registry.terraform.io/akamai/delivery-manager registry.terraform.io/akamai/delivery-manager-preview
```

## Authentication

The provider authenticates using Akamai EdgeGrid credentials. You can provide credentials via:

- An `.edgerc` file (default path: `~/.edgerc`)
- The `config` block in the provider configuration
- Environment variables

### Create a basic API client

1. Navigate to the Identity and Access Management section of Akamai Control Center and click Create API Client.
2. Click Quick and then Download in the Credentials section.
3. Open the downloaded file with a text editor and add `[default]` as a header above all text.

In addition to the required properties, an `.edgerc` file can optionally contain a `max-body` property for the maximum message body size in bytes. If absent, the implied default is `131072`.

Example `.edgerc` (replace values with your downloaded credentials):

```ini
[default]
client_secret = <client-secret>
host = <edgegrid-api-host>
access_token = <access-token>
client_token = <client-token>
```

Save your credentials as an EdgeGrid resource file named `.edgerc` in your local home directory:

```text
// Linux
$ /home/{username}/.edgerc

// macOS
$ /Users/{username}/.edgerc

// Windows
C:\Users\{username}\.edgerc
```

In the provider block of your `akamai.tf` file, add a pointer to your `.edgerc` file and the section to use:

```hcl
provider "akamai" {
  edgerc         = "~/.edgerc"
  config_section = "default"
}
```

## Resources

See the [provider documentation](docs/) and [Terraform examples](examples/) for this preview.

| Resource | Description |
|---|---|
| `akamai_deliverymanager_workspace` | Manages a Delivery Manager workspace |
| `akamai_deliverymanager_hostname_set` | Manages a hostname set within a workspace |
| `akamai_deliverymanager_hostname_set_version` | Manages versioned snapshots of a hostname set |
| `akamai_deliverymanager_environment` | Manages an environment within a workspace |
| `akamai_deliverymanager_environment_version` | Manages versioned snapshots of an environment |
| `akamai_deliverymanager_custom_rule_set` | Manages a custom rule set within an environment |
| `akamai_deliverymanager_custom_rule_set_version` | Manages versioned snapshots of a custom rule set |
| `akamai_deliverymanager_active_state` | Manages the active environment version and hostname sets on a network |
| `akamai_deliverymanager_edge_hostname` | Manages an edge hostname |

## Data Sources

| Data Source | Description |
|---|---|
| `akamai_deliverymanager_workspace` | Reads a workspace by name |
| `akamai_deliverymanager_hostname_set` | Reads a hostname set by workspace and hostname set name |
| `akamai_deliverymanager_environment` | Reads an environment by workspace and environment name |
| `akamai_deliverymanager_custom_rule_set` | Reads a custom rule set by workspace, environment, and rule set name |

## Building from Source

### Prerequisites

- [Go](https://go.dev/dl/) 1.25.12 or newer
- GNU Make

### Compile the provider binary

```sh
git clone https://github.com/akamai/terraform-provider-delivery-manager-preview
cd terraform-provider-delivery-manager-preview
make build
```

The binary is written to `.build/terraform-provider-delivery-manager-preview`.

### Install locally for Terraform

To use a locally built binary with Terraform, run:

```sh
make install
```

This copies the binary to:

```
~/.terraform.d/plugins/registry.terraform.io/akamai/delivery-manager-preview/1.0.1/<OS>_<ARCH>/terraform-provider-delivery-manager-preview_v1.0.1
```

Then configure your Terraform root module to use the local version:

```hcl
terraform {
  required_providers {
    akamai = {
      source  = "registry.terraform.io/akamai/delivery-manager-preview"
      version = "1.0.1"
    }
  }
}
```

Run `terraform init` and Terraform will pick up the locally installed binary.

### Other make targets

| Command | Purpose |
|---|---|
| `make build` | Compile binary to `.build/` |
| `make install` | Build + install to `~/.terraform.d/plugins/` |
| `make test` | Run unit tests |
| `make testacc` | Run acceptance tests (requires live credentials) |
| `make fmt` | Run goimports formatter |
| `make tidy` | Run `go mod tidy` |

## Running Modes

### Normal mode (real Akamai API)

The default. Requires valid Akamai EdgeGrid credentials in `~/.edgerc`. All API calls go to the live Akamai Delivery Manager API.

```sh
make install
terraform init
terraform apply
```


---

### In-process mock mode (unit tests)

The test suite spins up an in-process HTTP server using Go's `net/http/httptest` package and automatically sets `ENVIRONMENTS_DEMO_HOST` to point at it for the duration of each test. No real network calls or credentials are needed.

```sh
make test
```

To write a new test using the mock server, use the `useMockServer` helper in `provider_test.go`:

```go
func TestMyResource(t *testing.T) {
    handler := newMockHandler(t).
        On(http.MethodGet,  "/my/path", func(w http.ResponseWriter, r *http.Request) {
            w.WriteHeader(http.StatusOK)
            fmt.Fprintln(w, `{"id": "123"}`)
        })

    useMockServer(t, handler, func() {
        // run your Terraform test steps here
    })
}
```

The `mockHandler` records every call made; use `handler.Calls()` and `handler.CallCount()` to assert expected interactions.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for local checks and pull request guidance.

## License

This provider is licensed under the Mozilla Public License 2.0. See [LICENSE](LICENSE).
