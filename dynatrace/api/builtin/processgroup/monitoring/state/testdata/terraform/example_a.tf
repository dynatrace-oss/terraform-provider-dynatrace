resource "dynatrace_process_group_monitoring" "monitoring" {
  monitoring_state = "MONITORING_ON"
  process_group_id = "PROCESS_GROUP-1234567890000000"
}
