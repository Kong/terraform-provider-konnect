resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "My AI Gateway"
  name         = "my-ai-gateway"
  # The enforcement plugin runs on AI Gateway 2.3 or later, with
  # KONG_CUSTOM_PLUGIN_STREAMING_ENABLED=on on every data plane.
  min_runtime_version = "2.3"
}

# Turn on budget blocking for the gateway. While the plugin is installed, the
# gateway answers 429 to callers whose enforced budgets have reached their limits.
# The resource has no settings: it installs the latest plugin version.
# Blocking reads the attribution plugin's tags, so installing this resource also
# installs the attribution plugin if the gateway has none. To manage its settings
# yourself, declare konnect_ai_cost_attribution_plugin and depend on it, as below.
resource "konnect_ai_cost_attribution_plugin" "my_aicostattributionplugin" {
  gateway_id   = konnect_ai_gateway.my_aigateway.id
  integrations = ["claude-code"]
}

resource "konnect_ai_cost_enforcement_plugin" "my_aicostenforcementplugin" {
  gateway_id = konnect_ai_gateway.my_aigateway.id

  # Create the attribution plugin first. Terraform removes this plugin first on destroy,
  # because the attribution plugin can't be removed while blocking is on.
  depends_on = [konnect_ai_cost_attribution_plugin.my_aicostattributionplugin]
}
