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

func TestWebAnswersWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.Answers(context.TODO(), contextdev.WebAnswersParams{
		Task: "Find the pricing page URL and plan names for context.dev.",
		Controls: contextdev.WebAnswersParamsControls{
			ExcludeSources: []string{"string"},
			Sources:        []string{"string"},
		},
		JsonFormat: map[string]any{
			"pricing_page_url": "bar",
			"plans":            "bar",
		},
		Mode:     contextdev.WebAnswersParamsModeFast,
		Policies: []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
		Tags:     []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebAnswersParamsTimeoutOpts{
			Milliseconds: 1000,
			Behavior:     "fail",
		},
		Zdr: contextdev.WebAnswersParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebExtractCompetitorsWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.ExtractCompetitors(context.TODO(), contextdev.WebExtractCompetitorsParams{
		Domain:         "xxx",
		NumCompetitors: contextdev.Int(1),
		Tags:           []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebExtractCompetitorsParamsTimeoutOpts{
			Milliseconds: 1000,
			Behavior:     "fail",
		},
		Zdr: contextdev.WebExtractCompetitorsParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebExtractStyleguideWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.ExtractStyleguide(context.TODO(), contextdev.WebExtractStyleguideParams{
		ColorScheme: contextdev.WebExtractStyleguideParamsColorSchemeLight,
		DirectURL:   contextdev.String("https://example.com"),
		Domain:      contextdev.String("xxx"),
		MaxAgeMs:    contextdev.Int(0),
		Policies:    []string{"string"},
		Tags:        []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebExtractStyleguideParamsTimeoutOpts{
			Milliseconds: 1,
			Behavior:     "fail",
		},
		Zdr: contextdev.WebExtractStyleguideParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebMapURLsWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.MapURLs(context.TODO(), contextdev.WebMapURLsParams{
		Domain: "stripe.com",
		CustomProxy: contextdev.WebMapURLsParamsCustomProxy{
			Host:     "host",
			Port:     1,
			Password: contextdev.String("x"),
			Username: contextdev.String("x"),
		},
		ExcludeURLRegex: contextdev.String("/tag/|/author/"),
		Headers: map[string]string{
			"foo": "J!",
		},
		IncludeSubdomains: contextdev.Bool(true),
		MaxAgeMs:          contextdev.Int(0),
		MaxLinks:          contextdev.Int(1),
		Policies:          []string{"string"},
		Search:            contextdev.String("help center and troubleshooting articles"),
		SitemapURL:        contextdev.String("https://example.com"),
		Tags:              []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebMapURLsParamsTimeoutOpts{
			Milliseconds: 1,
			Behavior:     "fail",
		},
		URLRegex: contextdev.String("^https?://[^/]+/blog/"),
		Zdr:      contextdev.WebMapURLsParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebScrapeWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.Scrape(context.TODO(), contextdev.WebScrapeParams{
		URL:                 "https://example.com",
		AllowPartialFormats: contextdev.Bool(true),
		ChangesParams: contextdev.WebScrapeParamsChangesParams{
			CompareBy: []string{"content"},
			Diff:      contextdev.Bool(true),
			StreamID:  contextdev.String("x"),
		},
		Formats: contextdev.WebScrapeParamsFormats{
			Bytes:      contextdev.Bool(true),
			Changes:    contextdev.Bool(true),
			Highlights: contextdev.Bool(true),
			HTML:       contextdev.Bool(true),
			Images:     contextdev.Bool(true),
			Json:       contextdev.Bool(true),
			Markdown:   contextdev.Bool(true),
			Network:    contextdev.Bool(true),
			Parse:      contextdev.Bool(true),
			Product:    contextdev.Bool(true),
			Screenshot: contextdev.Bool(true),
		},
		HighlightsParams: contextdev.WebScrapeParamsHighlightsParams{
			Query:         "x",
			MaxCharacters: contextdev.Int(100),
		},
		ImageParams: contextdev.WebScrapeParamsImageParams{
			Dedupe: "none",
			Enrich: []string{"dimensions"},
		},
		JsonParams: contextdev.WebScrapeParamsJsonParams{
			Schema: map[string]any{
				"type":                 "bar",
				"properties":           "bar",
				"required":             "bar",
				"additionalProperties": "bar",
			},
			Instructions: contextdev.String("instructions"),
		},
		MarkdownParams: contextdev.WebScrapeParamsMarkdownParams{
			IncludeImages:    contextdev.Bool(true),
			IncludeLinks:     contextdev.Bool(true),
			InlineImages:     "placeholder",
			SourcePreference: []string{"html-conversion"},
		},
		MaxAgeMs: contextdev.Int(0),
		NetworkParams: contextdev.WebScrapeParamsNetworkParams{
			URLs: []string{"https://*/api/events/*/prices*"},
		},
		ParseParams: contextdev.WebScrapeParamsParseParamsUnion{
			OfCustomParser: &contextdev.WebScrapeParamsParseParamsCustomParser{
				Rules: map[string]contextdev.WebScrapeParamsParseParamsCustomParserRuleUnion{
					"title": {
						OfString: contextdev.String("h1"),
					},
					"links": {
						OfWebScrapesParseParamsCustomParserRuleObject: &contextdev.WebScrapeParamsParseParamsCustomParserRuleObject{
							Selector: "a",
							Output:   "text",
							Type:     "list",
						},
					},
				},
				Type: "custom",
			},
		},
		Policies: []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
		ProductParams: contextdev.WebScrapeParamsProductParams{
			DedupeImages:  contextdev.Bool(true),
			UseAIFallback: contextdev.Bool(true),
		},
		ScreenshotParams: contextdev.WebScrapeParamsScreenshotParams{
			Area: contextdev.WebScrapeParamsScreenshotParamsAreaUnion{
				OfPage: contextdev.String("viewport"),
			},
			Format: "png",
		},
		SharedParams: contextdev.WebScrapeParamsSharedParams{
			Actions: []contextdev.WebScrapeParamsSharedParamsActionUnion{{
				OfPerform: &contextdev.WebScrapeParamsSharedParamsActionPerform{
					Action: "Click the product details tab",
				},
			}},
			Country: contextdev.String("US"),
			CustomProxy: contextdev.WebScrapeParamsSharedParamsCustomProxy{
				Host:     "host",
				Port:     1,
				Password: contextdev.String("x"),
				Username: contextdev.String("x"),
			},
			DismissCookies:   contextdev.Bool(true),
			DismissPopups:    contextdev.Bool(true),
			ExcludeSelectors: []string{"P"},
			Headers: map[string]string{
				"Accept-Language": "en-US",
			},
			IncludeFrames: contextdev.WebScrapeParamsSharedParamsIncludeFramesUnion{
				OfWebScrapesSharedParamsIncludeFramesString: contextdev.String("auto"),
			},
			IncludeSelectors: []string{"P"},
			MainContentOnly:  contextdev.Bool(true),
			Parsers: contextdev.WebScrapeParamsSharedParamsParsers{
				Pdf: contextdev.WebScrapeParamsSharedParamsParsersPdf{
					EndPage:              contextdev.Int(1),
					IncludeNumberedPages: contextdev.Bool(true),
					Ocr:                  "off",
					StartPage:            contextdev.Int(1),
				},
			},
			Profile: contextdev.WebScrapeParamsSharedParamsProfileUnion{
				OfExisting: &contextdev.WebScrapeParamsSharedParamsProfileExisting{
					ProfileID: "prof_210b9798eb53baa4e69d31c1071cf03d",
				},
			},
			SettleAnimations: contextdev.Bool(true),
			Theme:            "light",
			Viewport: contextdev.WebScrapeParamsSharedParamsViewport{
				Height: contextdev.Int(240),
				Width:  contextdev.Int(240),
			},
			WaitFor: contextdev.WebScrapeParamsSharedParamsWaitForUnion{
				OfInt: contextdev.Int(500),
			},
		},
		Swarm: contextdev.WebScrapeParamsSwarm{
			ID:   "market-research",
			Once: contextdev.Bool(true),
		},
		Tags: []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebScrapeParamsTimeoutOpts{
			Milliseconds: 1,
			Behavior:     "fail",
		},
		Zdr: contextdev.WebScrapeParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebScreenshotWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.Screenshot(context.TODO(), contextdev.WebScreenshotParams{
		ClearPopups:       contextdev.Bool(true),
		ColorScheme:       contextdev.WebScreenshotParamsColorSchemeLight,
		Country:           contextdev.WebScreenshotParamsCountryDe,
		DirectURL:         contextdev.String("https://example.com"),
		Domain:            contextdev.String("xxx"),
		FullScreenshot:    contextdev.WebScreenshotParamsFullScreenshotTrue,
		HandleCookiePopup: contextdev.Bool(true),
		Headers: map[string]string{
			"foo": "J!",
		},
		MaxAgeMs:     contextdev.Int(0),
		Page:         contextdev.WebScreenshotParamsPageLogin,
		ScrollOffset: contextdev.Int(0),
		Tags:         []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebScreenshotParamsTimeoutOpts{
			Milliseconds: 1,
			Behavior:     "fail",
		},
		Viewport: contextdev.WebScreenshotParamsViewport{
			Height: contextdev.Int(240),
			Width:  contextdev.Int(240),
		},
		WaitForMs: contextdev.Int(0),
		Zdr:       contextdev.WebScreenshotParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebSearchWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.Search(context.TODO(), contextdev.WebSearchParams{
		Query:                    "Stripe API authentication",
		Country:                  contextdev.WebSearchParamsCountryAf,
		DescriptionMaxCharacters: contextdev.Int(0),
		ExcludeDomains:           []string{"xxx"},
		Freshness:                contextdev.WebSearchParamsFreshnessLast24Hours,
		HighlightsOptions: contextdev.WebSearchParamsHighlightsOptions{
			Enabled:       contextdev.Bool(true),
			MaxCharacters: contextdev.Int(100),
		},
		IncludeDomains: []string{"xxx"},
		Languages: contextdev.WebSearchParamsLanguagesUnion{
			OfWebSearchsLanguagesString: contextdev.String("all"),
		},
		MarkdownOptions: contextdev.WebSearchParamsMarkdownOptions{
			Enabled: contextdev.Bool(true),
			IncludeFrames: contextdev.WebSearchParamsMarkdownOptionsIncludeFramesUnion{
				OfWebSearchsMarkdownOptionsIncludeFramesString: contextdev.String("auto"),
			},
			IncludeImages: contextdev.Bool(true),
			IncludeLinks:  contextdev.Bool(true),
			MaxAgeMs:      contextdev.Int(0),
			Pdf: contextdev.WebSearchParamsMarkdownOptionsPdf{
				End:         contextdev.Int(1),
				ShouldParse: contextdev.Bool(true),
				Start:       contextdev.Int(1),
			},
			ShortenBase64Images: contextdev.Bool(true),
			TimeoutOpts: contextdev.WebSearchParamsMarkdownOptionsTimeoutOpts{
				Milliseconds: 1,
				Behavior:     "fail",
			},
			UseMainContentOnly: contextdev.Bool(true),
			WaitForMs:          contextdev.Int(0),
		},
		NumResults: contextdev.Int(10),
		Policies:   []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
		Tags:       []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebSearchParamsTimeoutOpts{
			Milliseconds: 1000,
			Behavior:     "fail",
		},
		Zdr: contextdev.WebSearchParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWebWebCrawlMdWithOptionalParams(t *testing.T) {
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
	_, err := client.Web.WebCrawlMd(context.TODO(), contextdev.WebWebCrawlMdParams{
		URL:     "https://example.com",
		Country: contextdev.WebWebCrawlMdParamsCountryDe,
		CustomProxy: contextdev.WebWebCrawlMdParamsCustomProxy{
			Host:     "host",
			Port:     1,
			Password: contextdev.String("x"),
			Username: contextdev.String("x"),
		},
		ExcludeSelectors: []string{"x"},
		ExcludeURLRegex:  contextdev.String("/tag/|/author/"),
		FollowSubdomains: contextdev.Bool(true),
		IncludeFrames: contextdev.WebWebCrawlMdParamsIncludeFramesUnion{
			OfWebWebCrawlMdsIncludeFramesString: contextdev.String("auto"),
		},
		IncludeImages:    contextdev.Bool(true),
		IncludeLinks:     contextdev.Bool(true),
		IncludeSelectors: []string{"x"},
		MaxAgeMs:         contextdev.Int(0),
		MaxDepth:         contextdev.Int(0),
		MaxPages:         contextdev.Int(10),
		Pdf: contextdev.WebWebCrawlMdParamsPdf{
			End:         contextdev.Int(1),
			Ocr:         contextdev.Bool(true),
			ShouldParse: contextdev.Bool(true),
			Start:       contextdev.Int(1),
		},
		Policies:            []string{"pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e"},
		SettleAnimations:    contextdev.Bool(true),
		ShortenBase64Images: contextdev.Bool(true),
		SourcePreference:    []string{"html-conversion"},
		StopAfterMs:         contextdev.Int(10000),
		Tags:                []string{"production", "team-alpha"},
		TimeoutOpts: contextdev.WebWebCrawlMdParamsTimeoutOpts{
			Milliseconds: 1000,
			Behavior:     "fail",
		},
		URLRegex:           contextdev.String("^https?://[^/]+/blog/"),
		UseMainContentOnly: contextdev.Bool(true),
		WaitForMs:          contextdev.Int(0),
		Zdr:                contextdev.WebWebCrawlMdParamsZdrEnabled,
	})
	if err != nil {
		var apierr *contextdev.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
