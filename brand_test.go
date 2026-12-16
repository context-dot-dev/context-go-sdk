// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/context-dot-dev/context-go-sdk/v2"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/testutil"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
)

func TestBrandGetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := contextdev.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Brand.Get(context.TODO(), contextdev.BrandGetParams{
		OfByDomain: &contextdev.BrandGetParamsBodyByDomain{
			Domain:        "stripe.com",
			ForceLanguage: "afrikaans",
			MaxAgeMs:      contextdev.Int(0),
			MaxSpeed:      contextdev.Bool(true),
			Policies:      []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
			Tags:          []string{"production", "team-alpha"},
			TimeoutOpts: contextdev.BrandGetParamsBodyByDomainTimeoutOpts{
				Milliseconds: 1000,
				Behavior:     "fail",
			},
			Zdr: "enabled",
		},
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBrandLookupWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := contextdev.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Brand.Lookup(context.TODO(), contextdev.BrandLookupParams{
		OfByDomain: &contextdev.BrandLookupParamsBodyByDomain{
			Domain:        "stripe.com",
			ForceLanguage: "afrikaans",
			MaxAgeMs:      contextdev.Int(0),
			MaxSpeed:      contextdev.Bool(true),
			Policies:      []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
			Tags:          []string{"production", "team-alpha"},
			TimeoutOpts: contextdev.BrandLookupParamsBodyByDomainTimeoutOpts{
				Milliseconds: 1000,
				Behavior:     "fail",
			},
			Zdr: "enabled",
		},
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBrandSearchWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := contextdev.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Brand.Search(context.TODO(), contextdev.BrandSearchParams{
		Query:         "x",
		Autocomplete:  contextdev.Bool(true),
		Country:       contextdev.BrandSearchParamsCountryUs,
		Language:      contextdev.BrandSearchParamsLanguageAfrikaans,
		QueryBy:       []string{"name"},
		Tags:          []string{"production", "team-alpha"},
		TypoTolerance: contextdev.Int(0),
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
