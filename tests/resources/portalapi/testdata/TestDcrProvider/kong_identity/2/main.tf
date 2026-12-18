resource "konnect_identity_auth_server" "my_authserver" {
  name          = "dcr-provider-kong-identity"
  audience      = "dcr-provider-kong-identity"
  force_destroy = true
}

resource "konnect_dcr_provider" "my_dcrprovider" {
  kong_identity = {
    dcr_config = {}
    issuer     = konnect_identity_auth_server.my_authserver.issuer
    name       = "my-dcr-provider"
    labels = {
      team = "platform"
    }
  }
}

resource "konnect_application_auth_strategy" "my_authstrategy" {
  openid_connect = {
    strategy_type = "openid_connect"
    name          = "my-auth-strategy"
    display_name  = "My Auth Strategy"

    dcr_provider_id = konnect_dcr_provider.my_dcrprovider.id

    configs = {
      openid_connect = {
        issuer           = konnect_identity_auth_server.my_authserver.issuer
        credential_claim = ["sub"]
        auth_methods     = ["client_credentials"]
        scopes           = ["openid"]
      }
    }
  }
}
