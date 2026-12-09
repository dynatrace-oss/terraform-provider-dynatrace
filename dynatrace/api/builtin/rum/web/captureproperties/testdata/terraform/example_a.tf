resource "dynatrace_rum_web_capture_properties" "example" {
  application_id = "APPLICATION-1234567890000000"
  allowed_api_reported_properties {
    allowed_api_reported_property {
      case_insensitive_property_key = false
      property_key                  = "exampleproperty"
    }
    allowed_api_reported_property {
      case_insensitive_property_key = true
      property_key                  = "example.property2"
    }
  }
  captured_event_properties {
    captured_event_property {
      property_key = "examplecookie"
      capturing_steps {
        capturing_step {
          capture_type  = "COOKIE_ACCESSOR"
          capture_value = "exampleCookie"
        }
      }
    }
    captured_event_property {
      property_key = "example_json"
      capturing_steps {
        capturing_step {
          capture_type  = "PROPERTY_ACCESSOR"
          capture_value = "window.exampleData"
        }
        capturing_step {
          capture_type = "JSON_PARSER"
        }
      }
    }
  }
}
