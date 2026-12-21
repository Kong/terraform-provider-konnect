resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For Hmac Signature Validator Plugin"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_hmac_signature_validator" "my_plugin" {
  enabled = true

  config = {
    algorithm             = "hmac-sha256"
    shared_secret         = "tftest-shared-secret"
    signature_header      = "X-Tftest-Signature"
    signature_format      = "hex"
    max_body_size         = 1048576
    hide_signature_header = true
  }

  control_plane_id = konnect_gateway_control_plane.my_konnect_cp.id
}
