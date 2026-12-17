resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "My AI Gateway"
  name         = "my-ai-gateway"
  # The intelligent balancer needs runtime 2.4 or later.
  min_runtime_version = "2.4"
}

resource "konnect_ai_gateway_model_provider" "my_aigatewaymodelprovider" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  anthropic = {
    name         = "anthropic-provider"
    display_name = "Anthropic AI Provider"
    config = {
      auth = {
        params = [
          {
            location = "body"
            name     = "x-api-key"
            value    = "...my_anthropic_api_key..."
          }
        ]
      }
    }
  }
}

resource "konnect_ai_gateway_model" "my_aigatewaymodel" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  api = {
    capabilities = [
      "batches"
    ]
    name         = "claude-model"
    display_name = "Claude Model"
    enabled      = true
    formats = [
      {
        type = "anthropic"
      }
    ]
    config = {
      route = {
        paths = ["/claude"]
      }
    }
    targets = [
      {
        name     = "claude-5"
        provider = konnect_ai_gateway_model_provider.my_aigatewaymodelprovider.anthropic.name
        config = {
          anthropic = {
            max_tokens  = 1024
            temperature = 0.7
          }
        }
      }
    ]
  }
}

# Route each request to the target that best fits its cost and quality needs.
# A classifier model scores the request, and cost_quality_tradeoff sets how the
# balancer weighs cost against quality. Set one of balanced, cost or quality.
resource "konnect_ai_gateway_model" "my_aigatewaymodel_intelligent" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  api = {
    name         = "claude-intelligent-model"
    display_name = "Claude Intelligent Model"
    enabled      = true
    formats = [
      {
        type = "anthropic"
      }
    ]
    config = {
      balancer = {
        intelligent = {
          classifier = {
            custom = {
              url            = "https://classifier.example.com"
              name           = "my-classifier"
              context_window = 32768
              timeout        = 5000
              auth = {
                basic = {
                  headers = [
                    {
                      name  = "Authorization"
                      value = "Bearer ...my_token..."
                    }
                  ]
                }
              }
            }
          }
          cost_quality_tradeoff = {
            balanced = {}
          }
          # Keep a session on the same target for an hour. Omit storage to keep
          # the state in the gateway (local). Changing storage.type replaces the model.
          session_affinity = {
            ttl = 3600
            storage = {
              type     = "redis"
              host     = "redis.example.com"
              port     = 6379
              database = 2
              password = "...my_password..."
            }
          }
        }
      }
      route = {
        paths = ["/claude-intelligent"]
      }
    }
    targets = [
      {
        name     = "claude-5"
        provider = konnect_ai_gateway_model_provider.my_aigatewaymodelprovider.anthropic.name
        config = {
          anthropic = {
            max_tokens  = 1024
            temperature = 0.7
          }
        }
      }
    ]
  }
}
