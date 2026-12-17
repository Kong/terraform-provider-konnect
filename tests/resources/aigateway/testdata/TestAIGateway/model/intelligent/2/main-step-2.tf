resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - model-intelligent"
  name         = "tf-test-aigw-model-intelligent"
  # the intelligent balancer needs runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_model_provider" "my_aigatewaymodelprovider_anthropic" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  anthropic = {
    config = {
      auth = {
        headers = []
        params = [
          {
            location = "body"
            name     = "param_name"
            value    = "...my_value..."
          }
        ]
      }
    }
    display_name = "TF Test Anthropic AI Provider"
    name         = "tf-test-intelligent-provider"
  }
}

resource "konnect_ai_gateway_model" "my_aigatewaymodel" {
  api = {
    capabilities = [
      "batches"
    ]
    config = {
      balancer = {
        intelligent = {
          classifier = {
            custom = {
              url            = "https://classifier.example.com"
              name           = "jev-latest"
              context_window = 32768
              timeout        = 5000
              auth = {
                basic = {
                  headers = [
                    {
                      name  = "Authorization"
                      value = "Bearer ...my_value..."
                    }
                  ]
                }
              }
            }
          }
          cost_quality_tradeoff = {
            quality = {}
          }
          session_affinity = {
            ttl = 3600
          }
        }
      }
      route = {
        hosts = []
        paths = [
          "/my-test-path"
        ]
        https_redirect_status_code = 426
        preserve_host              = false
        regex_priority             = 0
        request_buffering          = true
        response_buffering         = true
        strip_path                 = true
      }
    }
    display_name = "My Test Intelligent model Updated"
    enabled      = true
    formats = [
      {
        type = "anthropic"
      }
    ]
    name = "tf-test-intelligent-model"
    targets = [
      {
        config = {
          anthropic = {
            embeddings_dimensions = 7
            input_cost            = 3.7
            max_tokens            = 6
            output_cost           = 6.56
            temperature           = 3.27
            top_k                 = 2
            top_p                 = 0.5
            upstream_url          = "https://baggy-trash.biz/"
          }
        }
        name     = "claude-5-model"
        provider = konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_anthropic.name
      }
    ]
  }
  gateway_id = konnect_ai_gateway.my_aigateway.id
}
