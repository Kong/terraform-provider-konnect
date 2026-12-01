package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/internal/hooks"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/internal/utils"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/models/shared"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/retry"
)

// IdentityDirectoryPage bridges the public ListKongDirectories operation until
// that operation is included in the provider's generated API specification.
type IdentityDirectoryPage struct {
	Data []shared.KongDirectory `json:"data"`
	Meta *struct {
		Page *struct {
			Next *string `json:"next"`
		} `json:"page"`
	} `json:"meta"`
}

// ListIdentityDirectoriesPage uses the configured SDK transport, security,
// hooks, timeout, and retry policy, just like the generated directory methods.
func (s *KongIdentityDirectories) ListIdentityDirectoriesPage(ctx context.Context, after string) (*IdentityDirectoryPage, error) {
	cfg := s.sdkConfiguration
	if cfg.Timeout != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *cfg.Timeout)
		defer cancel()
	}
	baseURL := utils.ReplaceParameters(cfg.GetServerDetails())
	endpoint, err := url.JoinPath(baseURL, "/v2/directories")
	if err != nil {
		return nil, fmt.Errorf("build directory list URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build directory list request: %w", err)
	}
	query := req.URL.Query()
	query.Set("page[size]", "100")
	if after != "" {
		query.Set("page[after]", after)
	}
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", cfg.UserAgent)
	if err := utils.PopulateSecurity(ctx, req, cfg.Security); err != nil {
		return nil, fmt.Errorf("configure directory list authentication: %w", err)
	}
	hookCtx := hooks.HookContext{
		SDK: s.rootSDK, SDKConfiguration: cfg, BaseURL: baseURL,
		Context: ctx, OperationID: "ListKongDirectories", SecuritySource: cfg.Security,
	}
	retryConfig := cfg.RetryConfig
	if retryConfig == nil {
		retryConfig = &retry.Config{
			Strategy: "backoff",
			Backoff: &retry.BackoffStrategy{
				InitialInterval: 500, MaxInterval: 60000,
				Exponent: 1.5, MaxElapsedTime: 3600000,
			},
			RetryConnectionErrors: true,
		}
	}
	res, err := utils.Retry(ctx, utils.Retries{
		Config: retryConfig, StatusCodes: []string{"429"},
	}, func() (*http.Response, error) {
		request, err := s.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req.Clone(ctx))
		if err != nil {
			return nil, retry.Permanent(err)
		}
		response, err := cfg.Client.Do(request)
		if err != nil {
			if _, hookErr := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, response, err); hookErr != nil {
				err = hookErr
			}
		}
		return response, err
	})
	if err != nil {
		return nil, fmt.Errorf("list Identity directories: %w", err)
	}
	if res == nil || res.Body == nil {
		return nil, fmt.Errorf("missing directory list HTTP response")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, hookErr := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, res, nil)
		if hookErr != nil {
			return nil, hookErr
		}
		// Do not put API response bodies (which may echo credentials) in diagnostics.
		return nil, fmt.Errorf("list Identity directories: HTTP %d", res.StatusCode)
	}
	res, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, res)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Body == nil {
		return nil, fmt.Errorf("missing directory list response after SDK hooks")
	}
	var page IdentityDirectoryPage
	if err := json.NewDecoder(res.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("decode directory list response: %w", err)
	}
	if page.Data == nil || page.Meta == nil || page.Meta.Page == nil {
		return nil, fmt.Errorf("directory list response is missing data or pagination metadata")
	}
	return &page, nil
}
