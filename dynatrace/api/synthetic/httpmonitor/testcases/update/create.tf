data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_http_monitor" "monitor" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name        = "Example page"
      url         = "https://example.com"
      method_type = "GET"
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
  tags {
    tag {
      key   = "Key1"
      value = "Value1"
    }
    tag {
      key   = "Key2"
      value = "Value2"
    }
  }
  primary_grail_tags {
    tag {
      key   = "team"
      value = "synthetic"
    }
    tag {
      key   = "env"
      value = "test"
    }
  }
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        step_index = 1
        threshold  = 5
      }
    }
  }
  outage_handling {
    global_outages                           = true
    local_outages                            = true
    local_consecutive_outage_count_threshold = 3
    local_location_outage_count_threshold    = 1
  }
  security_context = ["context-a"]
}
