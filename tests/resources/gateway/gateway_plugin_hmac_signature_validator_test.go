package gateway

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestGatewayPluginHmacSignatureValidator(t *testing.T) {
	t.Parallel()

	resourceName := "konnect_gateway_plugin_hmac_signature_validator.my_plugin"

	t.Run("CRUD", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
						resource.TestCheckResourceAttr(resourceName, "config.algorithm", "hmac-sha256"),
						resource.TestCheckResourceAttr(resourceName, "config.shared_secret", "tftest-shared-secret"),
						resource.TestCheckResourceAttr(resourceName, "config.signature_header", "X-Tftest-Signature"),
						resource.TestCheckResourceAttr(resourceName, "config.signature_format", "hex"),
						resource.TestCheckResourceAttr(resourceName, "config.max_body_size", "1048576"),
						resource.TestCheckResourceAttr(resourceName, "config.hide_signature_header", "true"),
					),
				},
				{
					// Update config fields
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "config.algorithm", "hmac-sha512"),
						resource.TestCheckResourceAttr(resourceName, "config.shared_secret", "tftest-shared-secret-updated"),
						resource.TestCheckResourceAttr(resourceName, "config.signature_header", "X-Tftest-Signature"),
						resource.TestCheckResourceAttr(resourceName, "config.signature_format", "base64"),
						resource.TestCheckResourceAttr(resourceName, "config.max_body_size", "2097152"),
						resource.TestCheckResourceAttr(resourceName, "config.hide_signature_header", "false"),
					),
				},
			},
		})
	})
}
