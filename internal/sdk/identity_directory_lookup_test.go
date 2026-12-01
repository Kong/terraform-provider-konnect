package sdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/models/shared"
	"github.com/kong/terraform-provider-konnect/v3/internal/sdk/retry"
)

type directoryHTTPClient func(*http.Request) (*http.Response, error)

func (f directoryHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestIdentityDirectoryListRegionAndRetry(t *testing.T) {
	for _, tt := range []struct {
		name string
		url  string
		host string
	}{
		{name: "default region", host: "us.api.konghq.com"},
		{name: "explicit region", url: "https://eu.api.konghq.com", host: "eu.api.konghq.com"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := directoryHTTPClient(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.Host != tt.host {
					t.Errorf("host = %q, want %q", req.URL.Host, tt.host)
				}
				if req.Header.Get("Authorization") != "Bearer unit-test" {
					t.Error("authentication not preserved across retry")
				}
				status := http.StatusTooManyRequests
				body := `{}`
				if calls == 2 {
					status = http.StatusOK
					body = `{"data":[],"meta":{"page":{"next":null,"size":100}}}`
				}
				return &http.Response{
					StatusCode: status, Body: io.NopCloser(strings.NewReader(body)),
					Header: http.Header{"Content-Type": {"application/json"}}, Request: req,
				}, nil
			})
			options := []SDKOption{
				WithClient(client),
				WithSecurity(shared.Security{SystemAccountAccessToken: String("unit-test")}),
				WithRetryConfig(retry.Config{
					Strategy: "backoff",
					Backoff: &retry.BackoffStrategy{
						InitialInterval: 1, MaxInterval: 1, Exponent: 1, MaxElapsedTime: 1000,
					},
				}),
			}
			if tt.url != "" {
				options = append(options, WithServerURL(tt.url))
			}
			result, err := New(options...).KongIdentityDirectories.ListIdentityDirectoriesPage(context.Background(), "")
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || result == nil || len(result.Data) != 0 {
				t.Fatalf("calls = %d, result = %+v", calls, result)
			}
		})
	}
}

func TestIdentityDirectoryListTimeout(t *testing.T) {
	client := New(
		WithTimeout(time.Millisecond),
		WithRetryConfig(retry.Config{Strategy: "none"}),
		WithClient(directoryHTTPClient(func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		})),
	)
	_, err := client.KongIdentityDirectories.ListIdentityDirectoriesPage(context.Background(), "")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want deadline exceeded", err)
	}
}
