resource "dynatrace_service_full_web_service" "first-instance" {
  name             = "#name#"
  description      = "Created by Terraform"
  enabled          = true
  conditions {
    condition {
      attribute              = "HostName"
      compare_operation_type = "StringEndsWith"
      ignore_case            = true
      text_values            = [ "Terraform" ]
    }
  }
  id_contributors {
    detect_as_web_request_service = true
  }
}

resource "dynatrace_service_full_web_service" "second-instance" {
  name             = "#name#-second"
  description      = "Created by Terraform"
  enabled          = true
  conditions {
    condition {
      attribute              = "HostName"
      compare_operation_type = "StringEndsWith"
      ignore_case            = true
      text_values            = [ "Terraform-2" ]
    }
  }
  id_contributors {
    detect_as_web_request_service = true
  }
  insert_after = dynatrace_service_full_web_service.first-instance.id
}
