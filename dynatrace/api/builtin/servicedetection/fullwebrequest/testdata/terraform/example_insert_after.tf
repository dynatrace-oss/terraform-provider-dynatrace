resource "dynatrace_service_full_web_request" "first-instance" {
  name             = "#name#"
  description      = "Created by Terraform"
  enabled          = false
  conditions {
    condition {
      attribute              = "UrlPath"
      compare_operation_type = "StringStartsWith"
      ignore_case            = true
      text_values            = [ "Terraform" ]
    }
  }
  id_contributors {
    application_id {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "OverrideValue"
        value_override {
          value = "Terraform"
        }
      }
    }
    context_root {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "TransformURL"
        segment_count     = 2
        transformations {
          transformation {
            include_hex_numbers = true
            min_digit_count     = 1
            transformation_type = "REMOVE_NUMBERS"
          }
        }
      }
    }
    server_name {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "OriginalValue"
      }
    }
  }
}

resource "dynatrace_service_full_web_request" "second-instance" {
  name             = "#name#"
  description      = "Created by Terraform"
  enabled          = false
  conditions {
    condition {
      attribute              = "UrlPath"
      compare_operation_type = "StringStartsWith"
      ignore_case            = true
      text_values            = [ "Terraform-2" ]
    }
  }
  id_contributors {
    application_id {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "OverrideValue"
        value_override {
          value = "Terraform"
        }
      }
    }
    context_root {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "TransformURL"
        segment_count     = 2
        transformations {
          transformation {
            include_hex_numbers = true
            min_digit_count     = 1
            transformation_type = "REMOVE_NUMBERS"
          }
        }
      }
    }
    server_name {
      enable_id_contributor = true
      service_id_contributor {
        contribution_type = "OriginalValue"
      }
    }
  }
  insert_after = dynatrace_service_full_web_request.first-instance.id
}
