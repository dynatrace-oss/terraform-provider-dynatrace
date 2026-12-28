resource "dynatrace_mobile_app_enablement" "#name#" {
  rum {
    enabled                  = true
    enabled_on_grail         = true
    cost_and_traffic_control = 25
  }
  session_replay {
    on_crash = false
    cost_and_traffic_control = 50
    full_session_replay = true
    full_session_replay_on_grail = true
  }
}
