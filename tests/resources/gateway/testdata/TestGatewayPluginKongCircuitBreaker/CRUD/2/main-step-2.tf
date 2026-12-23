resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For Kong Circuit Breaker Plugin"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_kong_circuit_breaker" "my_plugin" {
  enabled = true

  config = {
    identifier      = "service"
    half_open_calls = 10

    policy_circuit = {
      enabled      = true
      max_failures = 30
      open_when    = "max_failures"
    }

    response_mode         = "custom"
    response_body         = "tftest circuit open"
    response_content_type = "text/plain"
    response_code         = 503
  }

  control_plane_id = konnect_gateway_control_plane.my_konnect_cp.id
}
