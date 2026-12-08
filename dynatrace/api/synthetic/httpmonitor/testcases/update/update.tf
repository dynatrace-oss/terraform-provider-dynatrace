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
      context = "CONTEXTLESS"
      key     = "Key2"
      source  = "USER"
      value   = "Value2"
    }
  }
}
