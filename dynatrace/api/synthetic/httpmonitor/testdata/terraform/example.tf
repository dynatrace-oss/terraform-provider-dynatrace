data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_http_monitor" "monitor" {
  name          = "HTTP Test"
  description   = "This is an example HTTP monitor"
  enabled       = false
  frequency_min = 15
  external_id   = "example-http-test"
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        step_index = 1
        threshold  = 10
      }
    }
  }
  steps {
    step {
      name            = "Example page"
      url             = "https://example.com"
      method_type     = "GET"
      request_timeout = 30
      configuration {
        accept_any_certificate                   = false
        follow_redirects                         = true
        ssl_certificate_expiration_days_to_alert = 14
        headers {
          header {
            name  = "User-Agent"
            value = "my-user-agent"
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
    }
  }
  tags {
    tag {
      key     = "Key1"
      value   = "Value1"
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
