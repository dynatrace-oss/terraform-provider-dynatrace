data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "tcp" {
  name = "#name#"
  # added
  description   = "updated"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "TCP Test"
      request_type = "TCP"
      # added: "example.org"
      target_list = ["example.com", "example.org"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            # edited: 90 -> 95
            "value"    = "95"
            "operator" = ">="
          }
        }
      }
    }
  }
  # edited: global_consecutive 1 -> 3, local_consecutive 3 -> 2, local_location 1 -> 2
  outage_handling {
    global_outages                            = true
    global_consecutive_outage_count_threshold = 3
    local_outages                             = true
    local_consecutive_outage_count_threshold  = 2
    local_location_outage_count_threshold     = 2
  }
  # added: "context-b"
  security_context = ["context-a", "context-b"]
}
