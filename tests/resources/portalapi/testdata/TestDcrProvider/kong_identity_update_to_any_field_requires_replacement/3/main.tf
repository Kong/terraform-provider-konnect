resource "konnect_identity_auth_server" "my_authserver_changed" {
  name          = "dcr-provider-kong-identity-replace-changed"
  audience      = "dcr-provider-kong-identity-replace-changed"
  force_destroy = true
}

resource "konnect_dcr_provider" "my_dcrprovider" {
  kong_identity = {
    dcr_config = {}
    issuer     = konnect_identity_auth_server.my_authserver_changed.issuer
    name       = "my-dcr-provider-renamed"
    labels = {
      team = "platform"
    }
  }
}
