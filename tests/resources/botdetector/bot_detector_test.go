package botdetector

import (
	"fmt"
	"testing"

	"github.com/Kong/shared-speakeasy/hclbuilder"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/kong/terraform-provider-konnect/v3/tests/internal/acc"
	"github.com/stretchr/testify/require"
)

const (
	botDetectorSettings = `
		resource "konnect_bot_detector_settings" "test_settings" {
			control_plane_id = konnect_gateway_control_plane.test_bot_detector_cp.id
			enabled          = true
			block_mode       = false
		}
	`

	botDetectorSettingsUpdated = `
		resource "konnect_bot_detector_settings" "test_settings" {
			control_plane_id = konnect_gateway_control_plane.test_bot_detector_cp.id
			enabled          = true
			block_mode       = true
		}
	`

	botDetectorRule = `
		resource "konnect_bot_detector_rule" "test_rule" {
			control_plane_id = konnect_gateway_control_plane.test_bot_detector_cp.id
			name             = "tf-test-block-known-bots"
			action           = "monitor"
			mode             = "basic"
			priority         = 10

			value = {
				application_rules = {
					user_agents = [
						{
							match = "equals"
							value = "tf-test-bot"
						}
					]
					paths = [
						{
							match = "regex"
							value = "^/blocked"
						}
					]
				}
				network_rules = {
					cidrs = ["10.0.0.0/8"]
				}
			}
		}
	`

	botDetectorRuleUpdated = `
		resource "konnect_bot_detector_rule" "test_rule" {
			control_plane_id = konnect_gateway_control_plane.test_bot_detector_cp.id
			name             = "tf-test-block-known-bots"
			action           = "block"
			mode             = "basic"
			priority         = 20

			value = {
				application_rules = {
					user_agents = [
						{
							match = "regex"
							value = "^tf-test-.*$"
						}
					]
				}
				network_rules = {
					ips = ["192.0.2.1"]
				}
			}
		}
	`

	botDetectorRuleAdvanced = `
		resource "konnect_bot_detector_rule" "test_rule" {
			control_plane_id = konnect_gateway_control_plane.test_bot_detector_cp.id
			name             = "tf-test-block-known-bots"
			action           = "monitor"
			mode             = "advanced"

			value = {
				expression = "http.path ^= \"/scrape\""
			}
		}
	`
)

// controlPlane gives each test its own control plane name, so a control plane
// leaked by an aborted run of one test cannot collide with another test.
func controlPlane(name string) string {
	return fmt.Sprintf(`
		resource "konnect_gateway_control_plane" "test_bot_detector_cp" {
			name        = %q
			description = "Control plane for bot detector acceptance tests"
		}
	`, name)
}

func newConfig(t *testing.T, resources ...string) string {
	t.Helper()

	serverHost, serverPort, serverScheme := acc.ProviderConfigFromEnv()

	builder := hclbuilder.NewWithProvider(
		hclbuilder.Konnect,
		fmt.Sprintf("%s://%s:%d", serverScheme, serverHost, serverPort),
	)
	builder.ProviderProperty = hclbuilder.Konnect

	for _, content := range resources {
		built, err := hclbuilder.FromString(content)
		require.NoError(t, err)
		builder.Upsert(built)
	}

	return builder.Build()
}

func TestBotDetectorSettings(t *testing.T) {
	const address = "konnect_bot_detector_settings.test_settings"
	cp := controlPlane("tf-test-bot-detector-settings")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactory,
		Steps: []resource.TestStep{
			{
				Config: newConfig(t, cp, botDetectorSettings),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "control_plane_id", "konnect_gateway_control_plane.test_bot_detector_cp", "id"),
					resource.TestCheckResourceAttr(address, "enabled", "true"),
					resource.TestCheckResourceAttr(address, "block_mode", "false"),
				),
			},
			{
				// A second apply of the same config must not plan a change.
				Config: newConfig(t, cp, botDetectorSettings),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: newConfig(t, cp, botDetectorSettingsUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "enabled", "true"),
					resource.TestCheckResourceAttr(address, "block_mode", "true"),
				),
			},
			{
				Config: newConfig(t, cp, botDetectorSettingsUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config:            newConfig(t, cp, botDetectorSettingsUpdated),
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
				// The resource is keyed by the control plane and has no `id` attribute.
				ImportStateVerifyIdentifierAttribute: "control_plane_id",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return s.RootModule().Resources[address].Primary.Attributes["control_plane_id"], nil
				},
			},
		},
	})
}

func TestBotDetectorRule(t *testing.T) {
	const address = "konnect_bot_detector_rule.test_rule"
	cp := controlPlane("tf-test-bot-detector-rule")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactory,
		Steps: []resource.TestStep{
			{
				Config: newConfig(t, cp, botDetectorRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(address, "id"),
					resource.TestCheckResourceAttrPair(address, "control_plane_id", "konnect_gateway_control_plane.test_bot_detector_cp", "id"),
					resource.TestCheckResourceAttr(address, "name", "tf-test-block-known-bots"),
					resource.TestCheckResourceAttr(address, "action", "monitor"),
					resource.TestCheckResourceAttr(address, "mode", "basic"),
					resource.TestCheckResourceAttr(address, "priority", "10"),
					resource.TestCheckResourceAttr(address, "value.application_rules.user_agents.#", "1"),
					resource.TestCheckResourceAttr(address, "value.application_rules.user_agents.0.match", "equals"),
					resource.TestCheckResourceAttr(address, "value.application_rules.user_agents.0.value", "tf-test-bot"),
					resource.TestCheckResourceAttr(address, "value.network_rules.cidrs.#", "1"),
				),
			},
			{
				// A second apply of the same config must not plan a change.
				Config: newConfig(t, cp, botDetectorRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: newConfig(t, cp, botDetectorRuleUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "action", "block"),
					resource.TestCheckResourceAttr(address, "priority", "20"),
					resource.TestCheckResourceAttr(address, "value.application_rules.user_agents.0.match", "regex"),
					resource.TestCheckResourceAttr(address, "value.application_rules.paths.#", "0"),
					resource.TestCheckResourceAttr(address, "value.network_rules.ips.#", "1"),
					resource.TestCheckResourceAttr(address, "value.network_rules.cidrs.#", "0"),
				),
			},
			{
				Config: newConfig(t, cp, botDetectorRuleUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config:            newConfig(t, cp, botDetectorRuleUpdated),
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					attrs := s.RootModule().Resources[address].Primary.Attributes
					return fmt.Sprintf(`{"control_plane_id": %q, "id": %q}`, attrs["control_plane_id"], attrs["id"]), nil
				},
			},
			{
				// An advanced-mode rule carries only an expression, so the basic
				// fields must stay unset without an inconsistent-result error.
				Config: newConfig(t, cp, botDetectorRuleAdvanced),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "mode", "advanced"),
					resource.TestCheckResourceAttr(address, "value.expression", `http.path ^= "/scrape"`),
				),
			},
			{
				Config: newConfig(t, cp, botDetectorRuleAdvanced),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}
