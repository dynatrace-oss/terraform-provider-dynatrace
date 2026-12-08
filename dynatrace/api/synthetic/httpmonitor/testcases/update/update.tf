data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_http_monitor" "monitor" {
  name          = "#name#"
  description   = "updated"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "Example page"
      url          = "https://example.org"
      method_type  = "POST"
      request_body = "{}"
      configuration {
        follow_redirects = true
        headers {
          header {
            name  = "Content-Type"
            value = "application/json"
          }
        }
      }
      constraints {
        constraint {
          type = "HTTP_STATUSES"
          properties = {
            "operator" = "<"
            "value"    = "300"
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
        threshold   = 10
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
