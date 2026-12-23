data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_browser_monitor" "browser" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  configuration {
    monitor_cross_origin_frames = false
    chromium_startup_flags {
      ignore_certificate_errors     = false
      disable_site_isolation_trials = false
      test_type                     = false
    }
    device {
      name   = "Desktop"
      height = 768
      width  = 1024
    }
  }
  outage_handling {
    global_outages                            = true
    global_consecutive_outage_count_threshold = 1
    retry_on_error                            = false
  }
  steps {
    step {
      name = "Open example.com"
      type = "NAVIGATE"
      url  = "https://example.com"
    }
    step {
      name                = "Type"
      type                = "KEYSTROKES"
      simulate_return_key = false
      target {
        window = "ruxitWin[0]"
        locators {
          locator {
            type  = "CSS"
            value = "<input>[id='q']"
          }
        }
      }
      input {
        type       = "PLAIN"
        text_value = "term"
        masked     = false
      }
    }
  }
}
