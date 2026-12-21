package gateway

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestGatewayService(t *testing.T) {
	t.Run("update-nullify-fields", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-nullify", "name", "my-service-name"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "path"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "ca_certificates.0"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "tls_verify"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "tls_sans.dnsnames.0"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "client_certificate.id"),
						resource.TestCheckResourceAttrSet("konnect_gateway_service.httpbin-nullify", "tls_verify_depth"),
					),
				},
				{
					// Update some fields to null
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "name"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "path"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "ca_certificates"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "tls_verify"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "tls_sans"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "client_certificate"),
						resource.TestCheckNoResourceAttr("konnect_gateway_service.httpbin-nullify", "tls_verify_depth"),
					),
				},
			},
		})
	})

	t.Run("update-http-version", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "name", "my-service-http-version"),
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "host", "httpbin.org"),
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "protocol", "https"),
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "port", "443"),
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "http_version", "1.1"),
					),
				},
				{
					// Update http_version to HTTP/2
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_gateway_service.httpbin-http-version", "http_version", "2"),
					),
				},
			},
		})
	})
}
