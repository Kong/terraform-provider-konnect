resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For Kong Circuit Breaker Plugin"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_kong_circuit_breaker" "my_plugin" {
  enabled = true

  config = {
    identifier      = "service"
    half_open_calls = 5

    policy_circuit = {
      enabled      = true
      max_failures = 20
      open_when    = "max_failures"
    }

    response_mode = "kong_default"
    response_code = 503
  }

  control_plane_id = konnect_gateway_control_plane.my_konnect_cp.id
}
