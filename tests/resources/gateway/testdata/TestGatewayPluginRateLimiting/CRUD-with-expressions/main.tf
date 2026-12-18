resource "konnect_gateway_control_plane" "plugin_ratelimiting_expressions_cp" {
  name         = "Terraform Control Plane For RateLimiting Plugin With Expressions"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_rate_limiting" "my_rate_limiting_expressions" {
  enabled = true

  config = {
    # The gateway requires a literal config.<field> for each expressions.<field> that is set.
    custom_key = "my-custom-key"
    policy     = "local"
    hour       = 1000
    day        = 2000
  }

  expressions = {
    custom_key = "net.src.ip"
    day        = "200"
  }

  control_plane_id = konnect_gateway_control_plane.plugin_ratelimiting_expressions_cp.id
}
