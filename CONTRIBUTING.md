# Contributing

Open a GitHub issue to report a bug or propose a change. For bug reports, include your Terraform and provider versions, the affected resources, and a minimal sanitized configuration that reproduces the behavior.

Run these checks from the repository root before opening a pull request:

```sh
make fmt-check terraform-fmtcheck build
go test ./...
golangci-lint run ./...
```

Update the documentation and examples when changing provider behavior. Use placeholders for credentials and customer-specific values in issues, examples, and test fixtures.
