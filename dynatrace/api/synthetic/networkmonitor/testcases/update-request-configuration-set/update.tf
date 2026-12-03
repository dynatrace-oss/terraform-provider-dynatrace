data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "icmp" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "ICMP Test"
      request_type = "ICMP"
      target_list  = ["127.0.0.1"]
      properties = {
        "ICMP_IP_VERSION"        = "4"
        "ICMP_NUMBER_OF_PACKETS" = "8"
        "ICMP_TIMEOUT_FOR_REPLY" = "PT1S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "90"
            "operator" = ">="
          }
        }
      }
      request_configurations {
        # unchanged
        request_configuration {
          constraints {
            constraint {
              type = "ICMP_SUCCESS_RATE_PERCENT"
              properties = {
                "operator" = "="
                "value"    = "100"
              }
            }
          }
        }
        # edited: value 90 -> 95, so the set item is replaced
        request_configuration {
          constraints {
            constraint {
              type = "ICMP_SUCCESS_RATE_PERCENT"
              properties = {
                "operator" = ">="
                "value"    = "95"
              }
            }
          }
        }
        # removed: value 80
        # added: value 70
        request_configuration {
          constraints {
            constraint {
              type = "ICMP_SUCCESS_RATE_PERCENT"
              properties = {
                "operator" = ">="
                "value"    = "70"
              }
            }
          }
        }
      }
    }
  }
}
