resource "dynatrace_synthetic_v2_location" "example" {
  name                  = "#name#"
  city                  = "San Francisco de Asis"
  country_code          = "VE"
  region_code           = "04"
  latitude              = 10.0758
  longitude             = -67.5442
  deployment_type       = "STANDARD"
  min_active_gate_count = 1
  max_active_gate_count = 2
}

# Newly created locations don't show up in the location list immediately.
resource "time_sleep" "wait_for_location_list" {
  depends_on      = [dynatrace_synthetic_v2_location.example]
  create_duration = "10s"
}

data "dynatrace_synthetic_v2_locations" "private_by_name" {
  type       = "PRIVATE"
  name       = dynatrace_synthetic_v2_location.example.name
  depends_on = [time_sleep.wait_for_location_list]
}

data "dynatrace_synthetic_v2_locations" "public" {
  type = "PUBLIC"
}
