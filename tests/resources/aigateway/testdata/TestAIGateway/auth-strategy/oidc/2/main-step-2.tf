resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - auth-strategy"
  name         = "tf-test-aigw-auth-strategy"
  # header_auth_schemes and the principals actors need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_auth_strategy" "my_aigatewayauthstrategy_oidc" {
  gateway_id = konnect_ai_gateway.my_aigateway.id

  openid_connect = {
    config = {
      cache_tokens_salt = "my_cache_tokens_salt"
      client_alg = [
        "RS256"
      ]
      client_auth = [
        "client_secret_basic"
      ]
      client_id = [
        "test-client-id"
      ]
      issuer           = "https://example.com"
      jwks_endpoint    = "https://example.com/.well-known/jwks.json"
      hide_credentials = false
      principals = {
        actors = {
          enabled = false
          sources = [
            {
              type = "client_id"
            }
          ]
        }
      }
    }
    display_name = "TF Test OpenID Connect Updated"
    name         = "tf-test-oidc"
  }
}
