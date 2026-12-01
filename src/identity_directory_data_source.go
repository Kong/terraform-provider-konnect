package custom

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/models/shared"
)

var _ datasource.DataSourceWithConfigure = (*IdentityDirectoryDataSource)(nil)

func NewIdentityDirectoryDataSource() datasource.DataSource {
	return &IdentityDirectoryDataSource{}
}

type IdentityDirectoryDataSource struct {
	client *sdk.Konnect
}

type identityDirectoryDataSourceModel struct {
	Name        types.String `tfsdk:"name"`
	ID          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

func (d *IdentityDirectoryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_directory"
}

func (d *IdentityDirectoryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up an existing Kong Identity directory by its exact, case-sensitive name without managing its lifecycle. Uses the provider's configured region.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true, Description: "Exact name of the existing directory.",
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"id": schema.StringAttribute{
				Computed: true, Description: "ID of the matching directory, usable as directory_id on Identity resources.",
			},
			"description": schema.StringAttribute{
				Computed: true, Description: "Description of the directory.",
			},
		},
	}
}

func (d *IdentityDirectoryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*sdk.Konnect)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type",
			fmt.Sprintf("Expected *sdk.Konnect, got %T.", req.ProviderData))
		return
	}
	d.client = client
}

func (d *IdentityDirectoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data identityDirectoryDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if d.client == nil {
		resp.Diagnostics.AddError("Identity directory lookup failed", "The provider SDK client is not configured.")
		return
	}
	directory, err := findIdentityDirectory(ctx, d.client.KongIdentityDirectories, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Identity directory lookup failed", err.Error())
		return
	}
	data.ID = types.StringValue(directory.ID)
	data.Description = types.StringValue(directory.Description)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func findIdentityDirectory(ctx context.Context, api *sdk.KongIdentityDirectories, name string) (*shared.KongDirectory, error) {
	var found *shared.KongDirectory
	after := ""
	seen := map[string]bool{}
	for {
		page, err := api.ListIdentityDirectoriesPage(ctx, after)
		if err != nil {
			return nil, err
		}
		for i := range page.Data {
			if page.Data[i].Name != name {
				continue
			}
			if found != nil {
				return nil, fmt.Errorf("multiple Identity directories have the exact name %q; the lookup must match exactly one directory", name)
			}
			if page.Data[i].ID == "" {
				return nil, fmt.Errorf("Identity directory %q has no ID in the API response", name)
			}
			found = &page.Data[i]
		}
		next := page.Meta.Page.Next
		if next == nil || *next == "" {
			break
		}
		after, err = identityDirectoryCursor(*next)
		if err != nil {
			return nil, err
		}
		if seen[after] {
			return nil, fmt.Errorf("directory list API returned a repeated pagination cursor")
		}
		seen[after] = true
	}
	if found == nil {
		return nil, fmt.Errorf("no Identity directory has the exact name %q in the configured region", name)
	}
	return found, nil
}

func identityDirectoryCursor(next string) (string, error) {
	if !strings.Contains(next, "?") && !strings.Contains(next, "://") && !strings.HasPrefix(next, "/") {
		return next, nil
	}
	link, err := url.Parse(next)
	if err != nil {
		return "", fmt.Errorf("invalid directory pagination link")
	}
	cursor := link.Query().Get("page[after]")
	if cursor == "" {
		return "", fmt.Errorf("directory pagination link is missing page[after]")
	}
	// Extract only the cursor; never send credentials to a host supplied by a response.
	return cursor, nil
}
