// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/context-dot-dev/context-go-sdk/v2"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/testutil"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
)

func TestSearchWithOptionalParams(t *testing.T) {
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
	_, err := client.Search(context.TODO(), contextdev.SearchParams{
		Query:  "attention is all you need",
		Cursor: contextdev.String("x"),
		Index: contextdev.SearchParamsIndexUnion{
			OfWeb: &contextdev.SearchParamsIndexWeb{
				Date: contextdev.SearchParamsIndexWebDate{
					From: time.Now(),
					To:   time.Now(),
				},
				ExcludeDomains: []string{"reddit.com"},
				Highlights: contextdev.SearchParamsIndexWebHighlights{
					MaxCharacters: contextdev.Int(100),
				},
				IncludeDomains: []string{"xxx"},
				Languages:      []string{"am"},
			},
		},
		Limit:    contextdev.Int(1),
		Policies: []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
		Swarm: contextdev.SearchParamsSwarm{
			ID: "market-research",
		},
		Tags: []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.SearchParamsTimeoutOpts{
			Milliseconds: 1000,
			Behavior:     "fail",
		},
		Zdr: contextdev.SearchParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
