package custom

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/models/shared"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/retry"
)

func TestIdentityDirectoryDataSource(t *testing.T) {
	tests := []struct {
		name        string
		pages       []string
		status      int
		wantError   string
		wantID      string
		wantCursors []string
	}{
		{
			name:   "exact name, not first entry",
			pages:  []string{directoryPage([]string{"Default", "default-extra", "default"}, "")},
			wantID: "directory-2", wantCursors: []string{""},
		},
		{
			name: "match on later page",
			pages: []string{
				directoryPage([]string{"other"}, "/v2/directories?page%5Bafter%5D=cursor-1"),
				directoryPage([]string{"default"}, ""),
			},
			wantID: "directory-0", wantCursors: []string{"", "cursor-1"},
		},
		{
			name: "duplicate on later page",
			pages: []string{
				directoryPage([]string{"default"}, "cursor-1"),
				directoryPage([]string{"default"}, ""),
			},
			wantError: "multiple Identity directories", wantCursors: []string{"", "cursor-1"},
		},
		{
			name:      "duplicate on same page",
			pages:     []string{directoryPage([]string{"default", "default"}, "")},
			wantError: "multiple Identity directories", wantCursors: []string{""},
		},
		{
			name:      "missing ID",
			pages:     []string{strings.Replace(directoryPage([]string{"default"}, ""), `"id":"directory-0"`, `"id":""`, 1)},
			wantError: "has no ID", wantCursors: []string{""},
		},
		{
			name:      "later page error does not return a partial match",
			pages:     []string{directoryPage([]string{"default"}, "cursor-1"), `{`},
			wantError: "decode directory list response", wantCursors: []string{"", "cursor-1"},
		},
		{
			name: "missing", pages: []string{directoryPage([]string{}, "")},
			wantError: "no Identity directory", wantCursors: []string{""},
		},
		{
			name: "case sensitive", pages: []string{directoryPage([]string{"Default"}, "")},
			wantError: "no Identity directory", wantCursors: []string{""},
		},
		{
			name: "forbidden", status: http.StatusForbidden,
			pages:     []string{`{"message":"do not echo this response"}`},
			wantError: "HTTP 403", wantCursors: []string{""},
		},
		{
			name: "malformed JSON", pages: []string{`{`},
			wantError: "decode directory list response", wantCursors: []string{""},
		},
		{
			name: "missing collection", pages: []string{`{"meta":{"page":{"next":null}}}`},
			wantError: "missing data or pagination", wantCursors: []string{""},
		},
		{
			name: "missing pagination", pages: []string{`{"data":[]}`},
			wantError: "missing data or pagination", wantCursors: []string{""},
		},
		{
			name: "cycle",
			pages: []string{
				directoryPage([]string{"default"}, "cursor-1"),
				directoryPage([]string{"other"}, "cursor-1"),
			},
			wantError: "repeated pagination cursor", wantCursors: []string{"", "cursor-1"},
		},
		{
			name:      "invalid continuation",
			pages:     []string{directoryPage([]string{"default"}, "/v2/directories?page[size]=100")},
			wantError: "missing page[after]", wantCursors: []string{""},
		},
		{
			name: "next host is never followed",
			pages: []string{
				directoryPage([]string{"other"}, "https://untrusted.invalid/v2/directories?page[after]=cursor-1"),
				directoryPage([]string{"default"}, ""),
			},
			wantID: "directory-0", wantCursors: []string{"", "cursor-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/directories" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer unit-test" {
					t.Error("configured authentication was not used")
				}
				if r.URL.Query().Get("page[size]") != "100" {
					t.Error("missing page size")
				}
				index := requests
				requests++
				if index >= len(tt.pages) {
					t.Error("unexpected extra request")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				if got := r.URL.Query().Get("page[after]"); got != tt.wantCursors[index] {
					t.Errorf("cursor = %q, want %q", got, tt.wantCursors[index])
				}
				w.Header().Set("Content-Type", "application/json")
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				fmt.Fprint(w, tt.pages[index])
			}))
			defer server.Close()

			d := &IdentityDirectoryDataSource{}
			ctx := context.Background()
			var configured datasource.ConfigureResponse
			d.Configure(ctx, datasource.ConfigureRequest{ProviderData: sdk.New(
				sdk.WithServerURL(server.URL),
				sdk.WithSecurity(shared.Security{PersonalAccessToken: sdk.String("unit-test")}),
				sdk.WithRetryConfig(retry.Config{Strategy: "none"}),
			)}, &configured)
			if configured.Diagnostics.HasError() {
				t.Fatal(configured.Diagnostics)
			}
			var schemaResp datasource.SchemaResponse
			d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
			raw := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
				"name":        tftypes.NewValue(tftypes.String, "default"),
				"id":          tftypes.NewValue(tftypes.String, nil),
				"description": tftypes.NewValue(tftypes.String, nil),
			})
			resp := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Raw: raw, Schema: schemaResp.Schema}}, &resp)
			if requests != len(tt.pages) {
				t.Errorf("requests = %d, want %d", requests, len(tt.pages))
			}
			if tt.wantError != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tt.wantError) {
					t.Fatalf("diagnostics = %v, want %q", resp.Diagnostics, tt.wantError)
				}
				if strings.Contains(fmt.Sprint(resp.Diagnostics), "do not echo this response") {
					t.Fatal("API response body leaked into diagnostics")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var state identityDirectoryDataSourceModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatal(diags)
			}
			if state.ID != types.StringValue(tt.wantID) || state.Name != types.StringValue("default") ||
				state.Description != types.StringValue("Existing directory") {
				t.Fatalf("unexpected state: %+v", state)
			}
		})
	}
}

func directoryPage(names []string, next string) string {
	data := make([]map[string]any, 0, len(names))
	for i, name := range names {
		data = append(data, map[string]any{
			"id": fmt.Sprintf("directory-%d", i), "name": name, "description": "Existing directory",
			"labels": map[string]string{}, "managed_by": map[string]string{},
			"created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z",
		})
	}
	body, err := json.Marshal(map[string]any{
		"data": data, "meta": map[string]any{"page": map[string]any{"next": next, "size": 100}},
	})
	if err != nil {
		panic(err)
	}
	return string(body)
}

func TestIdentityDirectoryConfigure(t *testing.T) {
	d := &IdentityDirectoryDataSource{}
	var resp datasource.ConfigureResponse
	d.Configure(context.Background(), datasource.ConfigureRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: "wrong"}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected invalid provider data diagnostic")
	}
}
