resource "dynatrace_credentials_v2" "office365" {
  name              = "#name#"
  description       = "Office365 access token"
  token             = "token"
  owner_access_only = false
  scopes            = ["SYNTHETIC"]
}

data "dynatrace_credentials_v2" "office365" {
  name = dynatrace_credentials_v2.office365.name
  type = "TOKEN"
}

output "credential_ids" {
  value = data.dynatrace_credentials_v2.office365.items[*].id
}
