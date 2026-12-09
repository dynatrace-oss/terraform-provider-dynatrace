data "dynatrace_synthetic_v2_location" "location" {
  name = "Location"
}

resource "dynatrace_synthetic_v2_network_monitor" "dns" {
  name          = "DNS Test"
  description   = "This is an example DNS test"
  enabled       = false
  frequency_min = 15
  external_id   = "example-dns-test"
  locations     = [data.dynatrace_synthetic_v2_location.location.id]
  outage_handling {
    global_consecutive_outage_count_threshold = 1
    global_outages                            = true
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
    }
  }
  steps {
    step {
      name         = "DNS Test"
      request_type = "DNS"
      target_list  = ["google.com", "yahoo.com"]
      properties = {
        "DNS_RECORD_TYPES"  = "A"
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
      request_configurations {
        request_configuration {
          constraints {
            constraint {
              type = "DNS_STATUS_CODE"
              properties = {
                "operator"   = "="
                "statusCode" = "0"
              }
            }
          }
        }
      }
    }
  }
  tags {
    tag {
      context = "CONTEXTLESS"
      key     = "Key1"
      source  = "USER"
      value   = "Value1"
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
