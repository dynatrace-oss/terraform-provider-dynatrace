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
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        threshold = 8
      }
    }
  }
  tags {
    tag {
      key   = "key-a"
      value = "value-a"
    }
    tag {
      key   = "key-b"
      value = "value-b"
    }
  }
}
