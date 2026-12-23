package gateway

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestGatewayPluginKongCircuitBreaker(t *testing.T) {
	t.Parallel()

	resourceName := "konnect_gateway_plugin_kong_circuit_breaker.my_plugin"

	t.Run("CRUD", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
						resource.TestCheckResourceAttr(resourceName, "config.identifier", "service"),
						resource.TestCheckResourceAttr(resourceName, "config.half_open_calls", "5"),
						resource.TestCheckResourceAttr(resourceName, "config.policy_circuit.enabled", "true"),
						resource.TestCheckResourceAttr(resourceName, "config.policy_circuit.max_failures", "20"),
						resource.TestCheckResourceAttr(resourceName, "config.policy_circuit.open_when", "max_failures"),
						resource.TestCheckResourceAttr(resourceName, "config.response_mode", "kong_default"),
						resource.TestCheckResourceAttr(resourceName, "config.response_code", "503"),
					),
				},
				{
					// Update config fields
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "config.half_open_calls", "10"),
						resource.TestCheckResourceAttr(resourceName, "config.policy_circuit.max_failures", "30"),
						resource.TestCheckResourceAttr(resourceName, "config.response_mode", "custom"),
						resource.TestCheckResourceAttr(resourceName, "config.response_body", "tftest circuit open"),
						resource.TestCheckResourceAttr(resourceName, "config.response_content_type", "text/plain"),
						resource.TestCheckResourceAttr(resourceName, "config.response_code", "503"),
					),
				},
			},
		})
	})
}
