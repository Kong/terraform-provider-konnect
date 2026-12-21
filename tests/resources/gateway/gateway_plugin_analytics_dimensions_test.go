package gateway

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestGatewayPluginAnalyticsDimensions(t *testing.T) {
	t.Parallel()

	resourceName := "konnect_gateway_plugin_analytics_dimensions.my_plugin"

	t.Run("CRUD", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
						resource.TestCheckResourceAttr(resourceName, "config.dimensions.0.name", "tftest_dimension"),
						resource.TestCheckResourceAttr(resourceName, "config.dimensions.0.value", "'tftest'"),
					),
				},
				{
					// Update the dimension value
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "config.dimensions.0.name", "tftest_dimension"),
						resource.TestCheckResourceAttr(resourceName, "config.dimensions.0.value", "'tftest-updated'"),
					),
				},
			},
		})
	})
}
