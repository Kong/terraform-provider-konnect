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
