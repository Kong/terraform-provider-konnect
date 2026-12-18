resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - settings"
  name         = "tf-test-aigw-settings"
  # observability and access_policy_engine need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_settings" "my_aigatewaysettings" {
  gateway_id = konnect_ai_gateway.my_aigateway.id

  # An empty object must not leave a perpetual diff
  budget_status = {}

  observability = {
    payload_capture = {
      enabled       = true
      sampling_rule = "consumer.username == 'support-bot'"
    }
  }
}
