data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_browser_monitor" "browser" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  configuration {
    user_agent = "terraform"
    device {
      name   = "Desktop"
      height = 1080
      width  = 1920
    }
  }
  steps {
    step {
      name = "Open example.com"
      type = "NAVIGATE"
      url  = "https://example.com/"
    }
    step {
      name        = "Wait"
      type        = "JAVASCRIPT"
      java_script = "console.log('done');"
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
