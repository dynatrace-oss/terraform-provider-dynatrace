data "dynatrace_mobile_application" "application" {
  name = "Application"
}

resource "dynatrace_rum_mobile_capture_properties" "example" {
  application_id = data.dynatrace_mobile_application.application.id
  allowed_api_reported_properties {
    allowed_api_reported_property {
      case_insensitive_property_key = false
      property_key                  = "exampleproperty"
    }
    allowed_api_reported_property {
      case_insensitive_property_key = true
      property_key                  = "example.property2"
    }
  }
}
