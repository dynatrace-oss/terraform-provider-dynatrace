resource "dynatrace_platform_slo" "#name#" {
  name        = "#name#"
  description = "Sample custom SLO"
  tags        = [ "ExampleKey:ExampleValue" ]
  criteria {
    criteria_detail {
      target         = 96
      timeframe_from = "now-30d"
      timeframe_to   = "now"
      warning        = 99
    }
  }
  custom_sli {
    indicator =<<-EOT
      timeseries { total=sum(dt.service.request.count), failures=sum(dt.service.request.failure_count) }, by: { dt.smartscape.service }
      | fieldsAdd tags = getNodeField(dt.smartscape.service, "tags")
      | filter tags[criticality] == "Gold"
      | fieldsAdd entityName = getNodeName(dt.smartscape.service)
      | fieldsAdd sli = (((total[] - failures[]) / total[]) * 100)
      | fieldsRemove total, failures, tags
    EOT

    filter_segments {
      filter_segment {
        id = "segment_1"
        variables {
          filter_segment_variable {
            name = "variable_1"
            values = ["value_1"]
          }
        }
      }
    }
  }
}
