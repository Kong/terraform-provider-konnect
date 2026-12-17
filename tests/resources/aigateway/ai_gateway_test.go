package aigateway

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAIGateway(t *testing.T) {
	t.Run("ai-gateway", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway.my_aigateway", "name", "tf-test-ai-gateway"),
						resource.TestCheckResourceAttr("konnect_ai_gateway.my_aigateway", "display_name", "TF Test AI Gateway"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway.my_aigateway", "display_name", "TF Test AI Gateway Updated"),
					),
				},
			},
		})
	})

	t.Run("settings", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "observability.access_logs.enabled", "true"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "observability.payload_capture.sampling_rule", "consumer.username == 'support-bot'"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "access_policy_engine.enabled", "true"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "budget_status.exposed", "false"),
					),
				},
				{
					// Turn access logs and the access policy engine off
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "observability.access_logs.enabled", "false"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "access_policy_engine.enabled", "false"),
					),
				},
				{
					// Remove access_logs from the config
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "observability.access_logs"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "observability.payload_capture.enabled", "true"),
						// An empty budget_status resets exposed to its default, false.
						resource.TestCheckResourceAttr("konnect_ai_gateway_settings.my_aigatewaysettings", "budget_status.exposed", "false"),
					),
				},
			},
		})
	})

	t.Run("data-plane-certificate", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_data_plane_certificate.my_aigatewaydataplanecertificate", "title", "tf-test-dp-cert"),
					),
				},
				{
					// Update title
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_data_plane_certificate.my_aigatewaydataplanecertificate", "title", "tf-test-dp-cert-updated"),
					),
				},
			},
		})
	})

	t.Run("consumer", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer.my_aigatewayconsumer", "name", "tf-test-consumer"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer.my_aigatewayconsumer", "display_name", "TF Test Consumer"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer.my_aigatewayconsumer", "display_name", "TF Test Consumer Updated"),
					),
				},
			},
		})
	})

	t.Run("consumer-group", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer_group.my_aigatewayconsumergroup", "name", "tf-test-consumers"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer_group.my_aigatewayconsumergroup", "display_name", "TF Test Consumer Group"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer_group.my_aigatewayconsumergroup", "display_name", "TF Test Consumer Group Updated"),
					),
				},
			},
		})
	})

	t.Run("consumer-group-member", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrSet("konnect_ai_gateway_consumer_group_member.my_aigatewayconsumergroupmember", "consumer_id"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer.my_aigatewayconsumer", "display_name", "TF Test Consumer"),
					),
				},
				{
					// The member resource itself only references immutable IDs, so the
					// update step exercises an in-place change on the sibling consumer
					// and confirms the membership survives untouched.
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer.my_aigatewayconsumer", "display_name", "TF Test Consumer Updated"),
						resource.TestCheckResourceAttrPair(
							"konnect_ai_gateway_consumer_group_member.my_aigatewayconsumergroupmember", "consumer_id",
							"konnect_ai_gateway_consumer.my_aigatewayconsumer", "id",
						),
					),
				},
			},
		})
	})

	t.Run("consumer-credential", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer_credential.my_aigatewayconsumercredential", "display_name", "TF Test Dev Key"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_consumer_credential.my_aigatewayconsumercredential", "display_name", "TF Test Dev Key Updated"),
					),
				},
			},
		})
	})

	t.Run("config-store", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store.my_aigatewayconfigstore", "name", "tf-test-config-store"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store.my_aigatewayconfigstore", "force", "true"),
					),
				},
				{
					// Update force
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store.my_aigatewayconfigstore", "force", "false"),
					),
				},
			},
		})
	})

	t.Run("config-store-secret", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store_secret.my_aigatewayconfigstoresecret", "key", "tf-test-secret-key"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store_secret.my_aigatewayconfigstoresecret", "value", "tf-test-secret-value"),
					),
				},
				{
					// Update value
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_config_store_secret.my_aigatewayconfigstoresecret", "value", "tf-test-secret-value-updated"),
					),
				},
			},
		})
	})

	t.Run("vault", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_vault.my_aigatewayvault", "konnect.name", "tf-test-vault"),
					),
				},
				{
					// Update konnect.name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_vault.my_aigatewayvault", "konnect.name", "tf-test-vault-updated"),
					),
				},
			},
		})
	})

	t.Run("policy", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_policy.my_aigatewaypolicy", "name", "ai-pii-sanitizer-1234"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_policy.my_aigatewaypolicy", "display_name", "My Cool AI PII Sanitizer Policy"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_policy.my_aigatewaypolicy", "display_name", "My Cool AI PII Sanitizer Policy Updated"),
					),
				},
			},
		})
	})

	t.Run("model-provider", func(t *testing.T) {
		t.Run("anthropic", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_anthropic", "anthropic.name", "tf-test-anthropic-provider"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_anthropic", "anthropic.display_name", "TF Test Anthropic AI Provider"),
						),
					},
					{
						// Update display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_anthropic", "anthropic.display_name", "TF Test Anthropic AI Provider Updated"),
						),
					},
				},
			})
		})

		t.Run("azure", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider", "azure.name", "tf-test-azure-ai-provider"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider", "azure.display_name", "Test TF Azure AI SE"),
						),
					},
					{
						// Update display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider", "azure.display_name", "Test TF Azure AI SE Updated"),
						),
					},
				},
			})
		})

		t.Run("typesafe", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_typesafe", "typesafe.name", "tf-test-typesafe-provider"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_typesafe", "typesafe.display_name", "TF Test Typesafe AI Provider"),
						),
					},
					{
						// Update display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_typesafe", "typesafe.display_name", "TF Test Typesafe AI Provider Updated"),
						),
					},
				},
			})
		})

	})

	t.Run("model", func(t *testing.T) {
		t.Run("anthropic", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.name", "tf-test-claude-5-model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.display_name", "My Test Claude 5 model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.config.balancer.round_robin.session_affinity.ttl", "3600"),
						),
					},
					{
						// Update api.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.display_name", "My Test Claude 5 model Updated"),
						),
					},
				},
			})
		})

		t.Run("intelligent", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.name", "tf-test-intelligent-model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.config.balancer.intelligent.classifier.custom.name", "jev-latest"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.config.balancer.intelligent.version", "v1"),
							resource.TestCheckResourceAttrSet("konnect_ai_gateway_model.my_aigatewaymodel", "api.config.balancer.intelligent.cost_quality_tradeoff.balanced.%"),
						),
					},
					{
						// Change the tradeoff to quality and update api.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.display_name", "My Test Intelligent model Updated"),
							resource.TestCheckNoResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel", "api.config.balancer.intelligent.cost_quality_tradeoff.balanced"),
						),
					},
				},
			})
		})

		t.Run("azure", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_model", "model.name", "my-azure-model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_model", "model.display_name", "My Test Azure model"),
						),
					},
					{
						// Update model.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_model", "model.display_name", "My Test Azure model Updated"),
						),
					},
				},
			})
		})

		t.Run("bedrock", func(t *testing.T) {

			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_bedrock", "bedrock.name", "tf-test-bedrock-provider"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_bedrock", "bedrock.display_name", "TF Test Bedrock AI Provider"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_bedrock", "model.name", "my-bedrock-model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_bedrock", "model.display_name", "My Test Bedrock model"),
						),
					},
					{
						// Update display_name on both the provider and the model
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_bedrock", "bedrock.display_name", "TF Test Bedrock AI Provider Updated"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_bedrock", "model.display_name", "My Test Bedrock model Updated"),
						),
					},
				},
			})
		})

		t.Run("baseten", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_baseten", "baseten.token_vault.storage.directory", "tf-test-baseten-tokens"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_baseten", "model.name", "my-baseten-model"),
						),
					},
					{
						// Update display_name on both the provider and the model
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model_provider.my_aigatewaymodelprovider_baseten", "baseten.display_name", "TF Test Baseten AI Provider Updated"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_baseten", "model.display_name", "My Test Baseten model Updated"),
						),
					},
				},
			})
		})

		t.Run("typesafe-api-skills", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_typesafe_api_skills", "api.name", "tf-test-typesafe-api-skills-model"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_typesafe_api_skills", "api.display_name", "Skills Capability Test - Typesafe (api)"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_typesafe_api_skills", "api.capabilities.0", "skills"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_typesafe_api_skills", "api.formats.0.type", "passthrough"),
						),
					},
					{
						// Update api.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_model.my_aigatewaymodel_typesafe_api_skills", "api.display_name", "Skills Capability Test - Typesafe (api) Updated"),
						),
					},
				},
			})
		})
	})

	t.Run("mcp-server", func(t *testing.T) {
		t.Run("listener-upstream", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttrSet("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_listener", "id"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_listener", "listener.display_name", "TF Test MCP Listener"),
						),
					},
					{
						// Update listener.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_listener", "listener.display_name", "TF Test MCP Listener Updated"),
						),
					},
				},
			})
		})

		t.Run("conversion", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttrSet("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_conversion", "id"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_conversion", "conversion_only.display_name", "TF Test MCP Conversion"),
						),
					},
					{
						// Update conversion_only.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_conversion", "conversion_only.display_name", "TF Test MCP Conversion Updated"),
						),
					},
				},
			})
		})

		t.Run("upstream-load-balancing", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_lb", "upstream_server.config.targets.#", "2"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_lb", "upstream_server.config.balancer.algorithm", "least-connections"),
							resource.TestCheckNoResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_lb", "upstream_server.config.balancer.hash_on_header"),
						),
					},
					{
						// Switch to consistent-hashing, which requires hash_on_header
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_lb", "upstream_server.config.balancer.algorithm", "consistent-hashing"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_mcp_server.my_aigatewaymcpserver_lb", "upstream_server.config.balancer.hash_on_header", "X-Session-ID"),
						),
					},
				},
			})
		})
	})

	t.Run("agent", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent", "name", "tf-test-flight-booking-agent"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent", "display_name", "Test TF Flight Booking Agent"),
					),
				},
				{
					// Update display_name
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent", "display_name", "Test TF Flight Booking Agent Updated"),
					),
				},
			},
		})
	})

	t.Run("agent-load-balancing", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.targets.#", "3"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.targets.2.failover", "true"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.balancer.algorithm", "round-robin"),
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.balancer.hash_on_header"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.protocol", "https"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.path", "/a2a"),
					),
				},
				{
					// Switch to consistent-hashing: requires hash_on_header and no failover target
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.targets.#", "2"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.balancer.algorithm", "consistent-hashing"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_lb", "config.balancer.hash_on_header", "X-Session-ID"),
					),
				},
			},
		})
	})

	t.Run("agent-url-to-targets", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.url", "https://booking-agent.internal.kongair.com"),
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.targets.#"),
					),
				},
				{
					// Replace url with targets: url must be cleared, not kept from state
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.url"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.targets.#", "2"),
					),
				},
				{
					// Back to url: targets and balancer must be cleared
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.url", "https://booking-agent.internal.kongair.com"),
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.targets.#"),
						resource.TestCheckNoResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_url_targets", "config.balancer.algorithm"),
					),
				},
			},
		})
	})

	t.Run("agent-upstream-auth", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_auth", "config.upstream.auth.aws.region", "us-east-1"),
					),
				},
				{
					// Update config.upstream.auth.aws.region
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_agent.my_aigatewayagent_auth", "config.upstream.auth.aws.region", "eu-west-1"),
					),
				},
			},
		})
	})

	t.Run("agent-balancer-hash-header-required", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					// The balancer union is collapsed in the schema, so the provider cannot
					// check this at plan time. The server rejects it with an allOf error on
					// config.balancer, which does not name hash_on_header.
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					ExpectError:     regexp.MustCompile(`config\.balancer \[allOf\]`),
				},
			},
		})
	})

	t.Run("certificate", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_certificate.my_aigatewaycertificate", "name", "tf-test-certificate"),
					),
				},
				{
					// Update name
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_certificate.my_aigatewaycertificate", "labels.new", "my-label"),
					),
				},
			},
		})
	})

	t.Run("ca-certificate", func(t *testing.T) {
		resource.Test(t, resource.TestCase{

			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: providerFactory,
					ConfigDirectory:          config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_ca_certificate.my_aigatewaycacertificate", "name", "tf-test-ca-certificate"),
					),
				},
				{
					ProtoV6ProviderFactories: providerFactory,
					ConfigDirectory:          config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_ca_certificate.my_aigatewaycacertificate", "labels.new", "my-label"),
					),
				},
			},
		})
	})

	t.Run("auth-strategy", func(t *testing.T) {
		t.Run("key-auth", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttrSet("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy", "id"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy", "key_auth.display_name", "TF Test Key Auth"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy", "key_auth.config.header_auth_schemes.0", "Bearer"),
						),
					},
					{
						// Update key_auth.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy", "key_auth.display_name", "TF Test Key Auth Updated"),
						),
					},
				},
			})
		})

		t.Run("oidc", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttrSet("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy_oidc", "id"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy_oidc", "openid_connect.display_name", "TF Test OpenID Connect"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy_oidc", "openid_connect.config.principals.actors.sources.0.type", "client_id"),
						),
					},
					{
						// Update openid_connect.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_auth_strategy.my_aigatewayauthstrategy_oidc", "openid_connect.display_name", "TF Test OpenID Connect Updated"),
						),
					},
				},
			})
		})
	})

	t.Run("sni", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_sni.my_aigatewaysni", "name", "tf-test-sni"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_sni.my_aigatewaysni", "display_name", "TF Test SNI"),
					),
				},
				{
					// Update display_name
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_sni.my_aigatewaysni", "display_name", "TF Test SNI Updated"),
					),
				},
			},
		})
	})

	t.Run("custom-policy", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_custom_policy.my_aigatewaycustompolicy", "installed.name", "tf-test-installed-custom-policy"),
						resource.TestCheckResourceAttr("konnect_ai_gateway_custom_policy.my_aigatewaycustompolicy", "installed.display_name", "TF Test Custom Policy - Installed"),
					),
				},
				{
					// Update display_name
					ProtoV6ProviderFactories: providerFactory,
					Config:                   providerConfigUs,
					ConfigDirectory:          config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_ai_gateway_custom_policy.my_aigatewaycustompolicy", "installed.display_name", "TF Test Custom Policy - Installed Updated"),
					),
				},
			},
		})
	})

	t.Run("datastore", func(t *testing.T) {
		t.Run("token-vault", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_token_vault", "token_vault.name", "tf-test-token-vault"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_token_vault", "token_vault.config.current_version", "v1"),
						),
					},
					{
						// Rotate the encryption key (keep v1 so existing tokens stay decryptable)
						// and update the in-place mutable fields.
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_token_vault", "token_vault.config.current_version", "v2"),
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_token_vault", "token_vault.config.keys.#", "2"),
						),
					},
				},
			})
		})

		t.Run("token-vault-literal-key-rejected", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						// A literal key (not a {vault://...} reference) must fail validation
						// at plan time, before anything is created.
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						ExpectError:     regexp.MustCompile(`Invalid Attribute Value Match`),
					},
				},
			})
		})

		t.Run("redis-ce", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_redis_ce", "redis_ce.name", "tf-test-redis-ce"),
						),
					},
					{
						// Update redis_ce.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_redis_ce", "redis_ce.display_name", "TF Test Redis CE Updated"),
						),
					},
				},
			})
		})

		t.Run("redis-ee", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_redis_ee", "redis_ee.name", "tf-test-redis-ee"),
						),
					},
					{
						// Update redis_ee.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_redis_ee", "redis_ee.display_name", "TF Test Redis EE Updated"),
						),
					},
				},
			})
		})

		t.Run("vectordb", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: providerFactory,
				Steps: []resource.TestStep{
					{
						Config:          providerConfigUs,
						ConfigDirectory: config.TestNameDirectory(),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_vectordb", "vectordb.name", "tf-test-vectordb"),
						),
					},
					{
						// Update vectordb.display_name
						Config:          providerConfigUs,
						ConfigDirectory: config.TestStepDirectory(),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("konnect_ai_gateway_datastore.my_aigatewaydatastore_vectordb", "vectordb.display_name", "TF Test VectorDB Updated"),
						),
					},
				},
			})
		})
	})
}
