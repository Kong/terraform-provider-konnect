package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestIdentityDirectoryDataSourceRegistration(t *testing.T) {
	ctx := context.Background()
	p := &KonnectProvider{}
	for _, factory := range p.DataSources(ctx) {
		d := factory()
		var metadata datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "konnect"}, &metadata)
		if metadata.TypeName == "konnect_identity_directory" {
			return
		}
	}
	t.Fatal("konnect_identity_directory is not registered")
}
