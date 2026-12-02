package notifications

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Kong/shared-speakeasy/hclbuilder"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"

	"github.com/kong/terraform-provider-konnect/v3/tests/internal/acc"
)

func TestOrgNotificationDestinationAndSubscription(t *testing.T) {
	serverHost, serverPort, serverScheme := acc.ProviderConfigFromEnv()
	builder := hclbuilder.NewWithProvider(
		hclbuilder.Konnect,
		fmt.Sprintf("%s://%s:%d", serverScheme, serverHost, serverPort),
	)
	builder.ProviderProperty = hclbuilder.Konnect

	destination, err := hclbuilder.FromString(`resource "konnect_org_notification_destination" "example" {
  http = {
    name = "tf-acceptance-example-com"
    type = "http"
    url  = "https://example.com"
  }
}
`)
	require.NoError(t, err)

	subscription, err := hclbuilder.FromString(`resource "konnect_org_notification_subscription" "kai" {
  event_type = "kai.feature.enablement"
  name = "tf-acceptance-kai-subscription"
  destination_ids = [konnect_org_notification_destination.example.id]
  enabled = true
  entities = ["*"]
  regions = ["*"]
}
`)
	require.NoError(t, err)

	config := builder.Upsert(destination).Upsert(subscription).Build()
	updatedConfig := builder.Upsert(destination.AddAttribute("http.name", `"tf-acceptance-example-com-updated"`)).Upsert(subscription).Build()
	// AddAttribute changes the builder in place, so build each step's config in order.
	eventTypeConfig := builder.Upsert(destination).Upsert(subscription.AddAttribute("event_type", `"kauth.spat.expiring"`)).Build()
	updatedSubscriptionConfig := builder.Upsert(destination).Upsert(subscription.
		AddAttribute("name", `"tf-acceptance-kai-subscription-updated"`).
		AddAttribute("enabled", "false").
		AddAttribute("regions", `["US"]`)).Build()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acc.ProviderFactory,
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("konnect_org_notification_destination.example", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("konnect_org_notification_subscription.kai", plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("konnect_org_notification_destination.example", "http.url", "https://example.com"),
					resource.TestCheckResourceAttrSet("konnect_org_notification_destination.example", "id"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "event_type", "kai.feature.enablement"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "enabled", "true"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "destination_ids.#", "1"),
					resource.TestCheckResourceAttrPair(
						"konnect_org_notification_subscription.kai", "destination_ids.0",
						"konnect_org_notification_destination.example", "id",
					),
				),
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: updatedConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("konnect_org_notification_destination.example", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("konnect_org_notification_destination.example", "http.name", "tf-acceptance-example-com-updated"),
				),
			},
			{
				// event_type is part of the API path and cannot be changed by an update,
				// so changing it must replace the subscription (not update it in place).
				Config: eventTypeConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("konnect_org_notification_subscription.kai", plancheck.ResourceActionReplace),
						plancheck.ExpectResourceAction("konnect_org_notification_destination.example", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "event_type", "kauth.spat.expiring"),
				),
			},
			{
				// name, enabled and regions can be changed with an in-place update.
				Config: updatedSubscriptionConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("konnect_org_notification_subscription.kai", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("konnect_org_notification_destination.example", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "name", "tf-acceptance-kai-subscription-updated"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "enabled", "false"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "regions.#", "1"),
					resource.TestCheckResourceAttr("konnect_org_notification_subscription.kai", "regions.0", "US"),
				),
			},
			{
				Config:            updatedSubscriptionConfig,
				ResourceName:      "konnect_org_notification_destination.example",
				ImportState:       true,
				ImportStateVerify: true,
				// The API returns the signing secret only when the destination is created.
				ImportStateVerifyIgnore: []string{
					"signing_secret", "http.signing_secret",
					"signing_algo", "http.signing_algo",
					"verified_at", "http.verified_at",
				},
			},
			{
				Config:            updatedSubscriptionConfig,
				ResourceName:      "konnect_org_notification_subscription.kai",
				ImportState:       true,
				ImportStateVerify: true,
				// updated_at is not refreshed in state after an update (the generated schema
				// suppresses diffs on it), so it differs from the freshly imported value.
				ImportStateVerifyIgnore: []string{"updated_at"},
				// The import ID is JSON: {"event_type": "...", "id": "..."}.
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["konnect_org_notification_subscription.kai"]
					if !ok {
						return "", fmt.Errorf("subscription not found in state")
					}
					id, err := json.Marshal(map[string]string{
						"event_type": rs.Primary.Attributes["event_type"],
						"id":         rs.Primary.ID,
					})
					return string(id), err
				},
			},
		},
	})
}
