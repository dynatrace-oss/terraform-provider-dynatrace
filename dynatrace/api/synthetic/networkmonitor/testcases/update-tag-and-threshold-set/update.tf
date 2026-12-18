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
    # unchanged
    tag {
      key   = "Key1"
      value = "Value1"
    }
    # edited: the value changes, so the set item is replaced
    tag {
      key   = "Key2"
      value = "Value2 edit"
    }
    # removed: Key3
    # added
    tag {
      key   = "Key4"
      value = "Value4"
    }
  }
  performance_thresholds {
    enabled = true
    thresholds {
      # unchanged (step 0)
      threshold {
        aggregation        = "AVG"
        dealerting_samples = 5
        samples            = 5
        step_index         = 0
        threshold          = 100
        violating_samples  = 3
      }
      # edited (step 1): the threshold changes, so the set item is replaced
      threshold {
        aggregation        = "MAX"
        dealerting_samples = 5
        samples            = 5
        step_index         = 1
        threshold          = 250
        violating_samples  = 3
      }
      # removed (step 2): no threshold any more
      # added (step 3): only one threshold per step is allowed
      threshold {
        aggregation        = "AVG"
        dealerting_samples = 5
        samples            = 5
        step_index         = 3
        threshold          = 300
        violating_samples  = 3
      }
    }
  }
}
