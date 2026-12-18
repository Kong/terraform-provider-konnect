resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - settings"
  name         = "tf-test-aigw-settings"
  # observability and access_policy_engine need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_settings" "my_aigatewaysettings" {
  gateway_id = konnect_ai_gateway.my_aigateway.id

  budget_status = {
    exposed = false
  }

  observability = {
    access_logs = {
      enabled = false
    }
    payload_capture = {
      enabled       = true
      sampling_rule = "consumer.username == 'support-bot'"
    }
  }

  access_policy_engine = {
    enabled = false
  }
}
