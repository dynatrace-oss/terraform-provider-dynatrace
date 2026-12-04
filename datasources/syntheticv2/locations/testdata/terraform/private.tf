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

data "dynatrace_synthetic_v2_location" "by_id" {
  id = dynatrace_synthetic_v2_location.example.id
}

data "dynatrace_synthetic_v2_location" "by_name" {
  name = dynatrace_synthetic_v2_location.example.name
}

data "dynatrace_synthetic_v2_locations" "private_by_name" {
  type = "PRIVATE"
  name = dynatrace_synthetic_v2_location.example.name
}
