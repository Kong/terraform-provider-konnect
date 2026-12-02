package identityorg

import (
	"strings"

	"github.com/kong/terraform-provider-konnect/v3/tests/internal/acc"
)

// Shared provider setup, see tests/internal/acc.
var (
	providerFactory       = acc.ProviderFactory
	providerConfigUs      = acc.ProviderConfigUs
	providerConfigEu      = strings.ReplaceAll(acc.ProviderConfigUs, "us.api.konghq.com", "eu.api.konghq.com")
	providerConfigFromEnv = acc.ProviderConfigFromEnv
)
