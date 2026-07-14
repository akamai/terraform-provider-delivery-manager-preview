# multiple environment example

This demo includes shared resources (service, hostname_set and hostname_set_version) at the top level.
Then it has environment specific resources for "prod" and "staging" in their respective directories.
The "shared" area has definitions that apply to both "prod" and "staging".

Of note is the "hostname_set_version".  The top level module handles the resource, but the environment
specific areas need to obtain the "hostname_set_name" and "hostname_set_version" via terraform data_sources
so that the state for "staging" and "prod" can remain separate.

# running

1. Start mock server

```
$ ./bazelw run delivery-manager:docker
```

2. Initialize terraform modules

```
$ (cd delivery-manager/src/main/terraform/examples/multi-env/staging && terraform init)
$ (cd delivery-manager/src/main/terraform/examples/multi-env/prod && terraform init)
```

3. Apply shared resources

```
$ (cd delivery-manager/src/main/terraform/examples/multi-env && ENVIRONMENTS_DEMO_HOST=http://localhost:8080 terraform apply)
```

4. Apply staging

```
$ (cd delivery-manager/src/main/terraform/examples/multi-env/staging && ENVIRONMENTS_DEMO_HOST=http://localhost:8080 terraform apply)
```

5. Apply prod

```
$ (cd delivery-manager/src/main/terraform/examples/multi-env/prod && ENVIRONMENTS_DEMO_HOST=http://localhost:8080 terraform apply)
```
