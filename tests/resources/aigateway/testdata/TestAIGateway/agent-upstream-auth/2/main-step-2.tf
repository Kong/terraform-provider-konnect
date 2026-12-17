resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - agent upstream auth"
  name         = "tf-test-aigw-agent-upstream-auth"
}

resource "konnect_ai_gateway_agent" "my_aigatewayagent_auth" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "tf-test-agent-upstream-auth"
  display_name = "TF Test Agent Upstream Auth"
  type         = "a2a"
  config = {
    url = "https://booking-agent.internal.kongair.com"
    route = {
      hosts = ["auth.example.com"]
    }
    upstream = {
      auth = {
        aws = {
          region = "eu-west-1"
        }
      }
    }
  }
}
