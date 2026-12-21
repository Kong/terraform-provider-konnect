resource "konnect_gateway_control_plane" "servicecp" {
  name         = "Terraform Control Plane For Service HTTP Version"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_gateway_service" "httpbin-http-version" {
  name             = "my-service-http-version"
  protocol         = "https"
  host             = "httpbin.org"
  port             = 443
  http_version     = "1.1"
  control_plane_id = konnect_gateway_control_plane.servicecp.id
}
