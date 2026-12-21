resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For Analytics Dimensions Plugin"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_plugin_analytics_dimensions" "my_plugin" {
  enabled = true

  config = {
    dimensions = [
      {
        name  = "tftest_dimension"
        value = "'tftest-updated'"
      }
    ]
  }

  control_plane_id = konnect_gateway_control_plane.my_konnect_cp.id
}
