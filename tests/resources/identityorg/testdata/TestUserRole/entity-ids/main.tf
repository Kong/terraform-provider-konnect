resource "konnect_gateway_control_plane" "my_konnect_cp" {
  name         = "Terraform Control Plane For user role entity ids"
  description  = "This is a sample description"
  cluster_type = "CLUSTER_TYPE_CONTROL_PLANE"
}

resource "konnect_team" "my_team" {
  description = "TF acceptance test team description."

  name = "TFAcceptanceUserRoleEntityIds"
}

resource "konnect_team_user" "my_teamuser" {
  team_id = konnect_team.my_team.id
  user_id = "09c51a5c-f824-477b-abe8-8b546c0cf2c8" // Existing organization owner; creating users requires email verification.
}

resource "konnect_user_role" "my_userrole" {
  entity_ids       = [konnect_gateway_control_plane.my_konnect_cp.id]
  entity_region    = "us"
  entity_type_name = "Control Planes"
  role_name        = "Viewer"
  user_id          = konnect_team_user.my_teamuser.user_id
}
