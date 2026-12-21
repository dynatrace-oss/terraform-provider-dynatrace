data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "tcp" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "TCP Test"
      request_type = "TCP"
      target_list  = ["example.com"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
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
    }
  }
  primary_grail_tags {
    # unchanged
    tag {
      key   = "team"
      value = "synthetic"
    }
    # edited: the value changes, so the set item is replaced
    tag {
      key   = "env"
      value = "test edit"
    }
    # removed: region
    # added
    tag {
      key   = "owner"
      value = "platform"
    }
  }
}
