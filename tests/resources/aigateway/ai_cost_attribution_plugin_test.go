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
	aiCostAttributionGateway = `
		resource "konnect_ai_gateway" "test_attribution_gateway" {
			display_name         = "TF Test AIGW - cost attribution"
			name                 = "tf-test-aigw-cost-attribution"
			min_runtime_version  = "2.4"
			runtime_auto_upgrade = false
		}
	`

	aiCostAttributionPlugin = `
		resource "konnect_ai_cost_attribution_plugin" "test_attribution" {
			gateway_id = konnect_ai_gateway.test_attribution_gateway.id

			integrations = ["claude-code", "codex"]

			headers = [
				{ name = "x-team", tag_key = "team" },
			]

			prefixes = [
				{ name = "x-tag" },
			]

			operator_tags = {
				env = "test"
			}

			group_patterns = ["^eng-"]
		}
	`

	aiCostAttributionPluginUpdated = `
		resource "konnect_ai_cost_attribution_plugin" "test_attribution" {
			gateway_id = konnect_ai_gateway.test_attribution_gateway.id

			integrations = ["claude-code"]

			headers = [
				{ name = "x-team", tag_key = "team" },
				{ name = "x-project", tag_key = "project" },
			]

			prefixes = [
				{ name = "x-tag" },
			]

			operator_tags = {
				env    = "test"
				region = "us"
			}

			group_patterns = ["^eng-", "^ops-"]
		}
	`
)

func TestAICostAttributionPlugin(t *testing.T) {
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

	t.Run("Attribution Plugin", func(t *testing.T) {
		const address = "konnect_ai_cost_attribution_plugin.test_attribution"

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: newConfig(t, aiCostAttributionGateway, aiCostAttributionPlugin),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "gateway_id"),
						resource.TestCheckResourceAttrSet(address, "version"),
						resource.TestCheckResourceAttrSet(address, "latest_version"),
						resource.TestCheckResourceAttr(address, "integrations.#", "2"),
						resource.TestCheckResourceAttr(address, "headers.#", "1"),
						resource.TestCheckResourceAttr(address, "prefixes.#", "1"),
						resource.TestCheckResourceAttr(address, "operator_tags.env", "test"),
					),
				},
				{
					// A second apply of the same config must not plan a change.
					Config: newConfig(t, aiCostAttributionGateway, aiCostAttributionPlugin),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config: newConfig(t, aiCostAttributionGateway, aiCostAttributionPluginUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "integrations.#", "1"),
						resource.TestCheckResourceAttr(address, "headers.#", "2"),
						resource.TestCheckResourceAttr(address, "operator_tags.region", "us"),
						resource.TestCheckResourceAttr(address, "group_patterns.#", "2"),
					),
				},
				{
					Config: newConfig(t, aiCostAttributionGateway, aiCostAttributionPluginUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config:            newConfig(t, aiCostAttributionGateway, aiCostAttributionPluginUpdated),
					ResourceName:      address,
					ImportState:       true,
					ImportStateVerify: true,
					// The resource is keyed by the gateway and has no `id` attribute.
					ImportStateVerifyIdentifierAttribute: "gateway_id",
					ImportStateIdFunc: func(s *terraform.State) (string, error) {
						return s.RootModule().Resources[address].Primary.Attributes["gateway_id"], nil
					},
				},
			},
		})
	})
}
