package aigateway

import (
	"fmt"
	"testing"

	"github.com/Kong/shared-speakeasy/hclbuilder"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

const (
	aiCostEnforcementGateway = `
		resource "konnect_ai_gateway" "test_enforcement_gateway" {
			display_name         = "TF Test AIGW - cost enforcement"
			name                 = "tf-test-aigw-cost-enforcement"
			min_runtime_version  = "2.3"
			runtime_auto_upgrade = false
		}
	`

	aiCostEnforcementPlugin = `
		resource "konnect_ai_cost_enforcement_plugin" "test_enforcement" {
			gateway_id = konnect_ai_gateway.test_enforcement_gateway.id
		}
	`

	// The enforcement plugin installs the attribution plugin when the gateway has none.
	// With an attribution resource in the same config, the enforcement plugin must depend on it.
	aiCostEnforcementAttributionPlugin = `
		resource "konnect_ai_cost_attribution_plugin" "test_enforcement_attribution" {
			gateway_id   = konnect_ai_gateway.test_enforcement_gateway.id
			integrations = ["claude-code"]
		}
	`

	aiCostEnforcementPluginAfterAttribution = `
		resource "konnect_ai_cost_enforcement_plugin" "test_enforcement" {
			gateway_id = konnect_ai_gateway.test_enforcement_gateway.id
			depends_on = [konnect_ai_cost_attribution_plugin.test_enforcement_attribution]
		}
	`
)

func TestAICostEnforcementPlugin(t *testing.T) {
	serverHost, serverPort, serverScheme := providerConfigFromEnv()

	newConfig := func(t *testing.T, resources ...string) string {
		builder := hclbuilder.NewWithProvider(
			hclbuilder.Konnect,
			fmt.Sprintf("%s://%s:%d", serverScheme, serverHost, serverPort),
		)
		builder.ProviderProperty = hclbuilder.Konnect

		for _, content := range resources {
			resource, err := hclbuilder.FromString(content)
			require.NoError(t, err)
			builder.Upsert(resource)
		}

		return builder.Build()
	}

	importStep := func(t *testing.T, config, address string) resource.TestStep {
		return resource.TestStep{
			Config:            config,
			ResourceName:      address,
			ImportState:       true,
			ImportStateVerify: true,
			// The resource is keyed by the gateway and has no `id` attribute.
			ImportStateVerifyIdentifierAttribute: "gateway_id",
			ImportStateIdFunc: func(s *terraform.State) (string, error) {
				return s.RootModule().Resources[address].Primary.Attributes["gateway_id"], nil
			},
			// The service moves these as the gateway syncs its blocking rules.
			ImportStateVerifyIgnore: []string{"sync_status", "written_at", "last_error", "updated_at"},
		}
	}

	t.Run("Enforcement Plugin", func(t *testing.T) {
		const address = "konnect_ai_cost_enforcement_plugin.test_enforcement"
		config := newConfig(t, aiCostEnforcementGateway, aiCostEnforcementPlugin)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "gateway_id"),
						resource.TestCheckResourceAttrSet(address, "version"),
						resource.TestCheckResourceAttrSet(address, "latest_version"),
						resource.TestCheckResourceAttrSet(address, "sync_status"),
						resource.TestCheckResourceAttrSet(address, "created_at"),
					),
				},
				{
					// A second apply of the same config must not plan a change.
					Config: config,
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				importStep(t, config, address),
			},
		})
	})

	t.Run("Enforcement Plugin with Attribution Plugin", func(t *testing.T) {
		const address = "konnect_ai_cost_enforcement_plugin.test_enforcement"
		config := newConfig(t,
			aiCostEnforcementGateway,
			aiCostEnforcementAttributionPlugin,
			aiCostEnforcementPluginAfterAttribution,
		)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "version"),
						resource.TestCheckResourceAttr(
							"konnect_ai_cost_attribution_plugin.test_enforcement_attribution", "integrations.#", "1",
						),
					),
				},
				{
					// Installing the enforcement plugin must not change the attribution
					// plugin's configuration, so the plan stays empty.
					Config: config,
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
			},
		})
	})
}
