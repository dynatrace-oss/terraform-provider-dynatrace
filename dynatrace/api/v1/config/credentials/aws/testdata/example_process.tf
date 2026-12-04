resource "dynatrace_aws_credentials" "process_based_authentication" {
  label          = "#name#"
  partition_type = "AWS_CN"
  tagged_only    = true

  authentication_data {
    account_id              = "my-label"
    credential_process_path = "my-path"
  }

  tags_to_monitor {
    name  = "string"
    value = "string2"
  }
}
