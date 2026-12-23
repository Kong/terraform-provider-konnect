resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For Hmac Signature Validator Plugin"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_hmac_signature_validator" "my_plugin" {
  enabled = true

  config = {
    algorithm             = "hmac-sha512"
    shared_secret         = "tftest-shared-secret-updated"
    signature_header      = "X-Tftest-Signature"
    signature_format      = "base64"
    max_body_size         = 2097152
    hide_signature_header = false
  }

  control_plane_id = konnect_gateway_control_plane.my_konnect_cp.id
}
