package aigateway

import (
	"fmt"
	"testing"

	"github.com/Kong/shared-speakeasy/hclbuilder"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

const (
	// An override lives under a limit budget, and an exemption has no overrides.
	aiCostOverrideBudget = `
		resource "konnect_ai_cost_budget" "test_override_budget" {
			limit = {
				name    = "tf-test-override-budget"
				posture = "advisory"

				currency = "USD"
				value    = "1000"

				window = {
					interval = "P1M"
					anchored_at = "2026-01-01T00:00:00+01:00[Europe/Budapest]"
				}

				scope = {
					filters = jsonencode([
						{ field = "provider", op = "eq", value = "openai" },
					])
				}
			}
		}
	`

	aiCostOverrideAdd = `
		resource "konnect_ai_cost_budget_override" "test_override_add" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			add = {
				reason = "tf-test launch week"

				amount = {
					currency = "USD"
					value    = "50"
				}

				scope = {
					filters = []
				}

				validity = {
					ends_at = null
				}

				labels = {
					owner = "finops"
				}
			}
		}
	`

	// Replaced in place: the amount, the reason, the labels and the end change.
	aiCostOverrideAddUpdated = `
		resource "konnect_ai_cost_budget_override" "test_override_add" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			add = {
				reason = "tf-test launch week extended"

				amount = {
					currency = "USD"
					value    = "75.5"
				}

				scope = {
					filters = []
				}

				validity = {
					ends_at = "2100-01-01T00:00:00Z"
				}

				labels = {
					owner = "platform"
					tier  = "gold"
				}
			}
		}
	`

	// A start in the future schedules the override.
	aiCostOverrideSet = `
		resource "konnect_ai_cost_budget_override" "test_override_set" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			set = {
				reason = "tf-test quarter end"

				limit = {
					currency = "USD"
					value    = "9000"
				}

				scope = {
					filters = []
				}

				validity = {
					starts_at = "2100-03-25T00:00:00Z"
					ends_at   = "2100-04-02T00:00:00Z"
				}
			}
		}
	`

	aiCostOverrideSetUpdated = `
		resource "konnect_ai_cost_budget_override" "test_override_set" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			set = {
				reason = "tf-test quarter end extended"

				limit = {
					currency = "USD"
					value    = "12000"
				}

				scope = {
					filters = []
				}

				validity = {
					starts_at = "2100-03-25T00:00:00Z"
					ends_at   = "2100-04-09T00:00:00Z"
				}
			}
		}
	`

	aiCostOverrideUnlimited = `
		resource "konnect_ai_cost_budget_override" "test_override_unlimited" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			unlimited = {
				reason = "tf-test unlimited"

				scope = {
					filters = []
				}

				validity = {
					ends_at = "2100-01-31T00:00:00Z"
				}
			}
		}
	`

	// A group reference is one of principal/{uuid}, consumer_group/{uuid} or oidc/{group}.
	// The UUIDs must be well formed, so the all-zero UUID fails.
	aiCostOverrideScopedEq = `
		resource "konnect_ai_cost_budget_override" "test_override_scoped" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			add = {
				reason = "tf-test scoped"

				amount = {
					currency = "USD"
					value    = "10"
				}

				scope = {
					filters = [
						{
							eq = {
								field = "group"
								op    = "eq"
								value = "consumer_group/7c9e6679-7425-40de-944b-e07fc1f90ae7"
							}
						}
					]
				}

				validity = {
					ends_at = "2100-01-01T00:00:00Z"
				}
			}
		}
	`

	aiCostOverrideScopedIn = `
		resource "konnect_ai_cost_budget_override" "test_override_scoped" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			add = {
				reason = "tf-test scoped"

				amount = {
					currency = "USD"
					value    = "10"
				}

				scope = {
					filters = [
						{
							in = {
								field = "group"
								op    = "in"
								value = [
									"consumer_group/7c9e6679-7425-40de-944b-e07fc1f90ae7",
									"consumer_group/0fc89b27-1074-4e53-8d71-2ad3e2922383",
								]
							}
						}
					]
				}

				validity = {
					ends_at = "2100-01-01T00:00:00Z"
				}
			}
		}
	`

	aiCostOverrideUnlimitedUpdated = `
		resource "konnect_ai_cost_budget_override" "test_override_unlimited" {
			budget_id = konnect_ai_cost_budget.test_override_budget.id

			unlimited = {
				reason = "tf-test unlimited extended"

				scope = {
					filters = []
				}

				validity = {
					ends_at = "2100-02-28T00:00:00Z"
				}
			}
		}
	`
)

func TestAICostBudgetOverride(t *testing.T) {
	serverHost, serverPort, serverScheme := providerConfigFromEnv()

	// A new parent builder per step: resource blocks are shared by pointer.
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

	// The import ID is a JSON object with the budget id and the override id.
	importID := func(address string) resource.ImportStateIdFunc {
		return func(s *terraform.State) (string, error) {
			attrs := s.RootModule().Resources[address].Primary.Attributes
			return fmt.Sprintf(`{"budget_id": %q, "id": %q}`, attrs["budget_id"], attrs["id"]), nil
		}
	}

	t.Run("Add Override", func(t *testing.T) {
		const address = "konnect_ai_cost_budget_override.test_override_add"

		// The server fills `starts_at` on create. A replacement that omits it must keep the
		// stored start, so the value must be the same before and after the update.
		startsAt := statecheck.CompareValue(compare.ValuesSame())
		startsAtPath := tfjsonpath.New("add").AtMapKey("validity").AtMapKey("starts_at")

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideAdd),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					ConfigStateChecks: []statecheck.StateCheck{
						startsAt.AddStateValue(address, startsAtPath),
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "id"),
						resource.TestCheckResourceAttrSet(address, "budget_id"),
						resource.TestCheckResourceAttr(address, "add.reason", "tf-test launch week"),
						resource.TestCheckResourceAttr(address, "add.amount.currency", "USD"),
						resource.TestCheckResourceAttr(address, "add.amount.value", "50"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.#", "0"),
						resource.TestCheckResourceAttr(address, "add.labels.owner", "finops"),
						resource.TestCheckResourceAttr(address, "add.state", "active"),
						// The top-level read-only mirrors follow the variant.
						resource.TestCheckResourceAttr(address, "state", "active"),
						resource.TestCheckResourceAttr(address, "reason", "tf-test launch week"),
						resource.TestCheckResourceAttrSet(address, "created_at"),
						resource.TestCheckResourceAttrSet(address, "add.validity.starts_at"),
						resource.TestCheckNoResourceAttr(address, "add.validity.ends_at"),
					),
				},
				{
					// An identical config must plan empty: the API fills `starts_at`.
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideAdd),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideAddUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							// A replacement keeps the override, so its id stays.
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						},
					},
					ConfigStateChecks: []statecheck.StateCheck{
						startsAt.AddStateValue(address, startsAtPath),
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "add.reason", "tf-test launch week extended"),
						resource.TestCheckResourceAttr(address, "add.amount.value", "75.5"),
						resource.TestCheckResourceAttr(address, "add.validity.ends_at", "2100-01-01T00:00:00Z"),
						resource.TestCheckResourceAttr(address, "add.labels.%", "2"),
						resource.TestCheckResourceAttr(address, "add.labels.tier", "gold"),
					),
				},
				{
					// The in-place replacement must converge.
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideAddUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config:            newConfig(t, aiCostOverrideBudget, aiCostOverrideAddUpdated),
					ResourceName:      address,
					ImportState:       true,
					ImportStateVerify: true,
					ImportStateIdFunc: importID(address),
				},
			},
		})
	})

	t.Run("Set Override", func(t *testing.T) {
		const address = "konnect_ai_cost_budget_override.test_override_set"

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideSet),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "id"),
						resource.TestCheckResourceAttr(address, "set.reason", "tf-test quarter end"),
						resource.TestCheckResourceAttr(address, "set.limit.currency", "USD"),
						resource.TestCheckResourceAttr(address, "set.limit.value", "9000"),
						// The start is in the future, so the override is scheduled.
						resource.TestCheckResourceAttr(address, "set.state", "scheduled"),
						resource.TestCheckResourceAttr(address, "set.validity.starts_at", "2100-03-25T00:00:00Z"),
						resource.TestCheckResourceAttr(address, "set.validity.ends_at", "2100-04-02T00:00:00Z"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideSet),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideSetUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "set.reason", "tf-test quarter end extended"),
						resource.TestCheckResourceAttr(address, "set.limit.value", "12000"),
						resource.TestCheckResourceAttr(address, "set.validity.ends_at", "2100-04-09T00:00:00Z"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideSetUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config:            newConfig(t, aiCostOverrideBudget, aiCostOverrideSetUpdated),
					ResourceName:      address,
					ImportState:       true,
					ImportStateVerify: true,
					ImportStateIdFunc: importID(address),
				},
			},
		})
	})

	t.Run("Scoped Override", func(t *testing.T) {
		const address = "konnect_ai_cost_budget_override.test_override_scoped"

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideScopedEq),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "add.scope.filters.#", "1"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.eq.field", "group"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.eq.op", "eq"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.eq.value", "consumer_group/7c9e6679-7425-40de-944b-e07fc1f90ae7"),
						resource.TestCheckNoResourceAttr(address, "add.scope.filters.0.in"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideScopedEq),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					// An `eq` predicate becomes an `in` predicate in place.
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideScopedIn),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "add.scope.filters.#", "1"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.in.field", "group"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.in.op", "in"),
						resource.TestCheckResourceAttr(address, "add.scope.filters.0.in.value.#", "2"),
						resource.TestCheckNoResourceAttr(address, "add.scope.filters.0.eq"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideScopedIn),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config:            newConfig(t, aiCostOverrideBudget, aiCostOverrideScopedIn),
					ResourceName:      address,
					ImportState:       true,
					ImportStateVerify: true,
					ImportStateIdFunc: importID(address),
				},
			},
		})
	})

	t.Run("Unlimited Override", func(t *testing.T) {
		const address = "konnect_ai_cost_budget_override.test_override_unlimited"

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideUnlimited),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet(address, "id"),
						resource.TestCheckResourceAttr(address, "unlimited.reason", "tf-test unlimited"),
						resource.TestCheckResourceAttr(address, "unlimited.state", "active"),
						resource.TestCheckResourceAttr(address, "unlimited.validity.ends_at", "2100-01-31T00:00:00Z"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideUnlimited),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideUnlimitedUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "unlimited.reason", "tf-test unlimited extended"),
						resource.TestCheckResourceAttr(address, "unlimited.validity.ends_at", "2100-02-28T00:00:00Z"),
					),
				},
				{
					Config: newConfig(t, aiCostOverrideBudget, aiCostOverrideUnlimitedUpdated),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config:            newConfig(t, aiCostOverrideBudget, aiCostOverrideUnlimitedUpdated),
					ResourceName:      address,
					ImportState:       true,
					ImportStateVerify: true,
					ImportStateIdFunc: importID(address),
				},
			},
		})
	})
}
