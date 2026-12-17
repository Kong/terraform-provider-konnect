resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - agent url targets"
  name         = "tf-test-aigw-agent-url-targets"
  # targets and balancer need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_agent" "my_aigatewayagent_url_targets" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "tf-test-agent-url-targets"
  display_name = "TF Test Agent URL to Targets"
  type         = "a2a"
  config = {
    targets = [
      {
        address = "agent-a.internal.kongair.com:443"
      },
      {
        address = "agent-b.internal.kongair.com:443"
      },
    ]
    balancer = {
      algorithm = "round-robin"
    }
    route = {
      hosts = ["url-targets.example.com"]
    }
  }
}
