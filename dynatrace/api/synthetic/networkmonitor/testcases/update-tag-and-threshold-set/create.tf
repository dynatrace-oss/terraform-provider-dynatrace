data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "tcp" {
  name          = "#name#"
  enabled       = false
  frequency_min = 15
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  steps {
    step {
      name         = "TCP Test 0"
      request_type = "TCP"
      target_list  = ["example.com"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "90"
            "operator" = ">="
          }
        }
      }
    }
    step {
      name         = "TCP Test 1"
      request_type = "TCP"
      target_list  = ["example.com"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "90"
            "operator" = ">="
          }
        }
      }
    }
    step {
      name         = "TCP Test 2"
      request_type = "TCP"
      target_list  = ["example.com"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "90"
            "operator" = ">="
          }
        }
      }
    }
    step {
      name         = "TCP Test 3"
      request_type = "TCP"
      target_list  = ["example.com"]
      properties = {
        "TCP_PORT_RANGES"   = "443"
        "EXECUTION_TIMEOUT" = "PT2S"
      }
      constraints {
        constraint {
          type = "SUCCESS_RATE_PERCENT"
          properties = {
            "value"    = "90"
            "operator" = ">="
          }
        }
      }
    }
  }
  tags {
    tag {
      key   = "Key1"
      value = "Value1"
    }
    tag {
      key   = "Key2"
      value = "Value2"
    }
    tag {
      key   = "Key3"
      value = "Value3"
    }
  }
  performance_thresholds {
    enabled = true
    thresholds {
      threshold {
        aggregation        = "AVG"
        dealerting_samples = 5
        samples            = 5
        step_index         = 0
        threshold          = 100
        violating_samples  = 3
      }
      threshold {
        aggregation        = "MAX"
        dealerting_samples = 5
        samples            = 5
        step_index         = 1
        threshold          = 200
        violating_samples  = 3
      }
      threshold {
        aggregation        = "MIN"
        dealerting_samples = 5
        samples            = 5
        step_index         = 2
        threshold          = 50
        violating_samples  = 3
      }
    }
  }
}
