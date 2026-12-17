resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "My AI Gateway"
  name         = "my-ai-gateway"
  # Load balancing across targets needs runtime 2.4 or later.
  min_runtime_version = "2.4"
}

resource "konnect_ai_gateway_agent" "my_aigatewayagent" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "flight-booking-agent"
  display_name = "Flight Booking Agent"
  type         = "a2a"
  config = {
    url = "https://booking-agent.internal.example.com"
    route = {
      hosts = ["agents.example.com"]
    }
  }
  access = {
    acls = {
      allow = ["gold-tier-consumers"]
    }
  }
}

# Load balance across several targets. Set exactly one of url or targets.
resource "konnect_ai_gateway_agent" "my_aigatewayagent_balanced" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "flight-booking-agent-balanced"
  display_name = "Flight Booking Agent (balanced)"
  type         = "a2a"
  config = {
    protocol = "https"
    path     = "/a2a"
    targets = [
      {
        address = "agent-a.internal.example.com:443"
        weight  = 100
      },
      {
        address = "agent-b.internal.example.com:443"
        weight  = 50
      },
    ]
    balancer = {
      # consistent-hashing needs hash_on_header and does not allow failover targets.
      # round-robin, least-connections and lowest-latency take no hash_on_header.
      algorithm      = "consistent-hashing"
      hash_on_header = "X-Session-ID"
    }
    route = {
      hosts = ["agents.example.com"]
    }
  }
}

# Sign upstream requests with AWS SigV4.
resource "konnect_ai_gateway_agent" "my_aigatewayagent_aws" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  name         = "bedrock-agent"
  display_name = "Bedrock Agent"
  type         = "a2a"
  config = {
    url = "https://bedrock-agent.internal.example.com"
    route = {
      hosts = ["bedrock.example.com"]
    }
    upstream = {
      auth = {
        aws = {
          region = "us-east-1"
        }
      }
    }
  }
}
