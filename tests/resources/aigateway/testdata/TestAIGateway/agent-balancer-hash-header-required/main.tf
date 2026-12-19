resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - agent lb invalid"
  name         = "tf-test-aigw-agent-lb-invalid"
  # balancer, targets, protocol and path need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

# consistent-hashing without hash_on_header must be rejected.
resource "konnect_ai_gateway_agent" "my_aigatewayagent_lb_invalid" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "tf-test-agent-lb-invalid"
  display_name = "TF Test Agent Load Balancing Invalid"
  type         = "a2a"
  config = {
    targets = [
      {
        address = "agent-a.internal.kongair.com:443"
      },
    ]
    balancer = {
      algorithm = "consistent-hashing"
    }
    route = {
      hosts = ["invalid.example.com"]
    }
  }
}
