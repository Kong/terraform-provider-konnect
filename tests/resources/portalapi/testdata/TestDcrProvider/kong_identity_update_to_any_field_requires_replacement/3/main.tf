variable "dcr_test_issuer" {
  type = string
}

variable "dcr_test_issuer_two" {
  type = string
}

resource "konnect_dcr_provider" "my_dcrprovider" {
  kong_identity = {
    dcr_config = {}
    issuer = var.dcr_test_issuer_two
    name       = "my-dcr-provider-renamed"
    labels = {
      team = "platform"
    }
  }
}
