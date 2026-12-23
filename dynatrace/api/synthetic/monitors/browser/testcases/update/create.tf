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
  outage_handling {
    global_outages                            = true
    global_consecutive_outage_count_threshold = 1
    local_outages                             = true
    local_consecutive_outage_count_threshold  = 3
    local_location_outage_count_threshold     = 1
  }
  security_context = ["context-a"]
}
