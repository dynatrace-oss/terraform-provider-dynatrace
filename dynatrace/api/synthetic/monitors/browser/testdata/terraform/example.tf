data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_browser_monitor" "example" {
  name          = "Browser Test"
  description   = "This is an example browser monitor"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  configuration {
    bypass_csp = false
    device {
      name   = "Desktop"
      height = 768
      width  = 1024
    }
    java_script_settings {
      fetch_requests      = true
      xml_http_requests   = true
      java_script_errors  = true
      timed_actions       = true
      experimental_values = false
    }
    network_throttling {
      download = 1500000
      latency  = 40
      upload   = 750000
    }
    user_agent = "terraform"
  }
  outage_handling {
    global_consecutive_outage_count_threshold = 1
    global_outages                            = true
    local_consecutive_outage_count_threshold  = 3
    local_location_outage_count_threshold     = 1
    local_outages                             = true
    retry_on_error                            = true
  }
  steps {
    step {
      name = "Open example.com"
      type = "NAVIGATE"
      url  = "https://example.com"
      validation_rules {
        validation_rule {
          type             = "TEXT_MATCH"
          matching_pattern = "Example Domain"
        }
      }
      wait_condition {
        type = "PAGE_COMPLETE"
      }
    }
    step {
      name   = "Click the link"
      type   = "CLICK"
      button = "MOUSE_LEFT"
      target {
        window = "ruxitWin[0]"
        locators {
          locator {
            type  = "CSS"
            value = "<a>[href='https://www.iana.org/domains/example']"
          }
        }
      }
      wait_condition {
        type         = "TIME"
        milliseconds = 500
      }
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
