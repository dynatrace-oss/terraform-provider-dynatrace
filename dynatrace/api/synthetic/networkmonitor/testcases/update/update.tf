data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "tcp" {
  name          = "#name#"
  description   = "updated"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "TCP Test"
      request_type = "TCP"
      target_list  = ["example.com", "example.org"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "95"
            "operator" = ">="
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
      key   = "Key3"
      value = "Value3"
    }
  }
  primary_grail_tags {
    tag {
      key   = "team"
      value = "synthetic-updated"
    }
  }
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        threshold   = 200
        aggregation = "MAX"
      }
    }
  }
  outage_handling {
    global_outages                            = true
    global_consecutive_outage_count_threshold = 3
    local_outages                             = true
    local_consecutive_outage_count_threshold  = 2
    local_location_outage_count_threshold     = 2
  }
  security_context = ["context-a", "context-b"]
}
