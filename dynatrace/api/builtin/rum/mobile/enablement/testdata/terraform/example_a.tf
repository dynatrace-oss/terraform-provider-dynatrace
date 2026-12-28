resource "dynatrace_mobile_app_enablement" "#name#" {
  rum {
    enabled                  = true
    enabled_on_grail         = true
    cost_and_traffic_control = 25
  }
  session_replay {
    on_crash = false
  }
}
