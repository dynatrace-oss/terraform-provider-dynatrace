resource "dynatrace_platform_bucket" "all_props" {
  bucket_class                         = "live"
  name                                 = "#name#"
  display_name                         = "Custom metrics bucket playground"
  metric_interval                      = "PT1M"
  retention                            = 67
  table                                = "metrics"
}
