resource "dynatrace_credentials_v2" "token" {
  name              = "#name#"
  token             = "token"
  owner_access_only = false
  scopes            = ["SYNTHETIC"]
}

data "dynatrace_credentials_v2" "by_name_type_and_scope" {
  name  = dynatrace_credentials_v2.token.name
  type  = "TOKEN"
  scope = "SYNTHETIC"
}
