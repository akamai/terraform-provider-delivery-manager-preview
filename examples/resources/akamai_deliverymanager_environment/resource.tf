resource "akamai_deliverymanager_environment" "example" {
  workspace_name   = "my-workspace"
  environment_name = "production"
  profile = {
    use_case = "PRODUCTION"
  }
  display_name = "Production"
  description  = "Production environment"
  tags         = ["production"]
}
