data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_http_monitor" "example" {
  name          = "HTTP Test"
  description   = "This is an example HTTP monitor"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  advanced_settings {
    connect_timeout           = 10000
    monitor_execution_timeout = 60000
    request_timeout           = 30000
  }
  cookies {
    cookie {
      domain = "example.com"
      name   = "session"
      path   = "/"
      value  = "abc"
    }
  }
  outage_handling {
    global_consecutive_outage_count_threshold = 1
    global_outages                            = true
    local_consecutive_outage_count_threshold  = 3
    local_location_outage_count_threshold     = 1
    local_outages                             = true
  }
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        aggregation        = "AVG"
        dealerting_samples = 5
        samples            = 5
        step_index         = 0
        threshold          = 5
        violating_samples  = 3
      }
    }
  }
  steps {
    step {
      name        = "Example page"
      method_type = "GET"
      url         = "https://example.com"
      configuration {
        accept_any_certificate = true
        follow_redirects       = true
        headers {
          header {
            name  = "user-agent"
            value = "terraform"
          }
        }
      }
      constraints {
        constraint {
          type = "HTTP_STATUSES"
          properties = {
            "operator" = "<"
            "value"    = "400"
          }
        }
      }
      request_timeout = 30
    }
  }
  tags {
    tag {
      key   = "Key1"
      value = "Value1"
    }
  }
  primary_grail_tags {
    tag {
      key   = "team"
      value = "synthetic"
    }
  }
  security_context = ["example-context"]
}
