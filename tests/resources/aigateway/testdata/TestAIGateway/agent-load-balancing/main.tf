resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - agent lb"
  name         = "tf-test-aigw-agent-lb"
  # balancer, targets, protocol and path need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_agent" "my_aigatewayagent_lb" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "tf-test-agent-lb"
  display_name = "TF Test Agent Load Balancing"
  type         = "a2a"
  config = {
    protocol = "https"
    path     = "/a2a"
    targets = [
      {
        address = "agent-a.internal.kongair.com:443"
        weight  = 100
      },
      {
        address = "agent-b.internal.kongair.com:443"
        weight  = 50
      },
      {
        address  = "agent-c.internal.kongair.com:443"
        failover = true
      },
    ]
    balancer = {
      algorithm = "round-robin"
    }
    route = {
      hosts = ["lb.example.com"]
    }
  }
}
