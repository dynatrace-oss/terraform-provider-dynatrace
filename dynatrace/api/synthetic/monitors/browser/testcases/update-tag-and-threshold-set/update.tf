data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_browser_monitor" "browser" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  configuration {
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
