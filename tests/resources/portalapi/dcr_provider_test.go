package portalapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestDcrProvider(t *testing.T) {
	nonce := fmt.Sprintf("%d", time.Now().UnixNano())
	issuerOne := createDCRTestAuthServer(t, "one-"+nonce)
	issuerTwo := createDCRTestAuthServer(t, "two-"+nonce)
	t.Setenv("TF_VAR_dcr_test_issuer", issuerOne)
	t.Setenv("TF_VAR_dcr_test_issuer_two", issuerTwo)

	t.Run("kong_identity", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "kong_identity.name", "my-dcr-provider"),
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "kong_identity.issuer", issuerOne),
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "kong_identity.labels.team", "platform"),
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "active", "false"),
					),
				},
				{
					// Link an auth strategy: non-empty plan by design. active is still
					// false in state here, as this step's refresh predates the strategy.
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttrPair(
							"konnect_application_auth_strategy.my_authstrategy", "openid_connect.dcr_provider_id",
							"konnect_dcr_provider.my_dcrprovider", "id",
						),
					),
				},
				{
					// Identical config to step 2: the first refresh to see active flip,
					// so it checks the new value lands in state without causing a diff.
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "active", "true"),
						resource.TestCheckResourceAttrPair(
							"konnect_application_auth_strategy.my_authstrategy", "openid_connect.dcr_provider_id",
							"konnect_dcr_provider.my_dcrprovider", "id",
						),
					),
				},
			},
		})
	})

	t.Run("http update changes name and labels in place", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "http.name", "my-dcr-provider"),
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "http.labels.team", "platform"),
						// api_key is write-only, so check the config value is kept in state.
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "http.dcr_config.api_key", "tfacctestapikey"),
					),
				},
				{
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction("konnect_dcr_provider.my_dcrprovider", plancheck.ResourceActionUpdate),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "http.name", "my-dcr-provider-renamed"),
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "http.labels.team", "identity"),
					),
				},
				{
					// Identical config to step 2: catches a perpetual diff on api_key.
					Config:          providerConfigUs,
					ConfigDirectory: config.TestStepDirectory(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
			},
		})
	})

	t.Run("kong_identity update to any field requires replacement", func(t *testing.T) {
		replacePlan := resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("konnect_dcr_provider.my_dcrprovider", plancheck.ResourceActionDestroyBeforeCreate),
			},
		}

		// Fails if the id repeats between consecutive steps, proving each replacement
		// really produced a new provider. AddStateValue must be called once per step:
		// CompareValue indexes what it appends by step number.
		idChanged := statecheck.CompareValue(compare.ValuesDiffer())
		idState := func() []statecheck.StateCheck {
			return []statecheck.StateCheck{
				idChanged.AddStateValue("konnect_dcr_provider.my_dcrprovider", tfjsonpath.New("id")),
			}
		}

		// Each step changes exactly one field of the previous step's config.
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactory,
			Steps: []resource.TestStep{
				{
					Config:            providerConfigUs,
					ConfigDirectory:   config.TestStepDirectory(),
					ConfigStateChecks: idState(),
				},
				{
					// issuer
					Config:            providerConfigUs,
					ConfigDirectory:   config.TestStepDirectory(),
					ConfigPlanChecks:  replacePlan,
					ConfigStateChecks: idState(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "kong_identity.issuer", issuerTwo),
					),
				},
				{
					// name
					Config:            providerConfigUs,
					ConfigDirectory:   config.TestStepDirectory(),
					ConfigPlanChecks:  replacePlan,
					ConfigStateChecks: idState(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_dcr_provider.my_dcrprovider", "kong_identity.name", "my-dcr-provider-renamed"),
					),
				},
			},
		})
	})
}

func createDCRTestAuthServer(t *testing.T, name string) string {
	t.Helper()
	token := os.Getenv("KONNECT_TOKEN")
	if token == "" {
		t.Fatal("KONNECT_TOKEN is required to create Kong Identity auth servers for DCR acceptance tests")
	}
	server := os.Getenv("E2E_SERVER_URL")
	if server == "" {
		server = "https://us.api.konghq.com"
	} else if !strings.HasPrefix(server, "http://") && !strings.HasPrefix(server, "https://") {
		server = "https://" + server
	}
	body, err := json.Marshal(map[string]string{"name": "tf-dcr-acceptance-" + name, "audience": "local-demo"})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, strings.TrimRight(server, "/")+"/v1/auth-servers", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create Kong Identity auth server: %v", err)
	}
	defer response.Body.Close()
	var created struct {
		ID     string `json:"id"`
		Issuer string `json:"issuer"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode Kong Identity auth server response (HTTP %d): %v", response.StatusCode, err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || created.ID == "" || created.Issuer == "" {
		t.Fatalf("create Kong Identity auth server returned HTTP %d without an id and issuer", response.StatusCode)
	}
	t.Cleanup(func() {
		deleteRequest, err := http.NewRequest(http.MethodDelete, strings.TrimRight(server, "/")+"/v1/auth-servers/"+created.ID+"?force=true", nil)
		if err != nil {
			t.Errorf("build Kong Identity auth server cleanup request: %v", err)
			return
		}
		deleteRequest.Header.Set("Authorization", "Bearer "+token)
		deleteResponse, err := http.DefaultClient.Do(deleteRequest)
		if err != nil {
			t.Errorf("delete Kong Identity auth server: %v", err)
			return
		}
		deleteResponse.Body.Close()
		if deleteResponse.StatusCode < 200 || deleteResponse.StatusCode >= 300 {
			t.Errorf("delete Kong Identity auth server returned HTTP %d", deleteResponse.StatusCode)
		}
	})
	return created.Issuer
}
