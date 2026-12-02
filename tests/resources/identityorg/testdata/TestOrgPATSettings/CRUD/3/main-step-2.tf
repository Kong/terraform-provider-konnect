resource "konnect_organization_personal_access_token_settings" "my_organizationpersonalaccesstokensettings" {
  max_expiration_period_days = 365
  organization_id            = "7014af70-e1f2-42aa-a225-140f1ea2960c"
  pats_enabled               = true
}
