data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_http_monitor" "http" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name        = "Example page"
      method_type = "GET"
      url         = "https://example.com"
      constraints {
        constraint {
          type = "HTTP_STATUSES"
          properties = {
            "operator" = "<"
            "value"    = "400"
          }
        }
      }
    }
  }
  outage_handling {
    global_outages                            = true
    global_consecutive_outage_count_threshold = 1
    local_outages                             = true
    local_consecutive_outage_count_threshold  = 3
    local_location_outage_count_threshold     = 1
  }
  security_context = ["context-a"]
}
