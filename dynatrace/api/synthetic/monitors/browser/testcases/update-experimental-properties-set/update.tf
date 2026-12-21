data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_browser_monitor" "browser" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  configuration {
    # A property is added and the trusted events are enabled
    trusted_events = true
    experimental_properties {
      property {
        name  = "first"
        value = "1"
      }
      property {
        name  = "second"
        value = "2"
      }
    }
    device {
      name   = "Desktop"
      height = 768
      width  = 1024
    }
  }
  steps {
    step {
      name = "Open example.com"
      type = "NAVIGATE"
      url  = "https://example.com"
    }
  }
}
