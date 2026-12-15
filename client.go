// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/context-dot-dev/context-go-sdk/v2/internal/requestconfig"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
)

// Client creates a struct with services and top level methods that help with
// interacting with the context.dev API. You should not instantiate this client
// directly, and instead use the [NewClient] method instead.
type Client struct {
	options []option.RequestOption
	// Convert uploaded files, such as PDFs and Office documents, into Markdown.
	Parse ParseService
	Web   WebService
	// Retrieve a brand's logos, colors, company details, and social links, or find
	// brands by name or domain.
	Brand BrandService
	// Extract structured data, competitors, styleguides, and fonts from any website.
	Industry IndustryService
	// Prefetch brand and styleguide data so later lookups return sooner.
	Utility UtilityService
	// Watch websites on a schedule for exact or meaningful changes.
	Monitors MonitorService
	// Scrape up to 100,000 URLs or crawl a site asynchronously.
	Batch    BatchService
	Webhooks WebhookService
	// Enrich a person from identity clues, or find people with a natural-language
	// query.
	People PersonService
	// Search live and historical news by company or with a natural-language query.
	News NewsService
	// Search full-text academic papers from arXiv and Europe PMC.
	Scholar ScholarService
	// Inspect your organization's API requests, including retained inputs and
	// responses.
	Logs    LogService
	Browser BrowserService
	// Report bugs, wrong results, and docs mismatches to the Context.dev team.
	Feedback FeedbackService
}

// DefaultClientOptions read from the environment (CONTEXT_DEV_API_KEY,
// CONTEXT_DEV_BASE_URL). This should be used to initialize new clients.
func DefaultClientOptions() []option.RequestOption {
	defaults := []option.RequestOption{option.WithHTTPClient(defaultHTTPClient()), option.WithEnvironmentProduction()}
	if o, ok := os.LookupEnv("CONTEXT_DEV_BASE_URL"); ok {
		defaults = append(defaults, option.WithBaseURL(o))
	}
	if o, ok := os.LookupEnv("CONTEXT_DEV_API_KEY"); ok {
		defaults = append(defaults, option.WithAPIKey(o))
	}
	if o, ok := os.LookupEnv("CONTEXT_DEV_CUSTOM_HEADERS"); ok {
		for _, line := range strings.Split(o, "\n") {
			colon := strings.Index(line, ":")
			if colon >= 0 {
				defaults = append(defaults, option.WithHeader(strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])))
			}
		}
	}
	return defaults
}

// NewClient generates a new client with the default option read from the
// environment (CONTEXT_DEV_API_KEY, CONTEXT_DEV_BASE_URL). The option passed in as
// arguments are applied after these default arguments, and all option will be
// passed down to the services and requests that this client makes.
func NewClient(opts ...option.RequestOption) (r Client) {
	opts = append(DefaultClientOptions(), opts...)

	r = Client{options: opts}

	r.Parse = NewParseService(opts...)
	r.Web = NewWebService(opts...)
	r.Brand = NewBrandService(opts...)
	r.Industry = NewIndustryService(opts...)
	r.Utility = NewUtilityService(opts...)
	r.Monitors = NewMonitorService(opts...)
	r.Batch = NewBatchService(opts...)
	r.Webhooks = NewWebhookService(opts...)
	r.People = NewPersonService(opts...)
	r.News = NewNewsService(opts...)
	r.Scholar = NewScholarService(opts...)
	r.Logs = NewLogService(opts...)
	r.Browser = NewBrowserService(opts...)
	r.Feedback = NewFeedbackService(opts...)

	return
}

// Execute makes a request with the given context, method, URL, request params,
// response, and request options. This is useful for hitting undocumented endpoints
// while retaining the base URL, auth, retries, and other options from the client.
//
// If a byte slice or an [io.Reader] is supplied to params, it will be used as-is
// for the request body.
//
// The params is by default serialized into the body using [encoding/json]. If your
// type implements a MarshalJSON function, it will be used instead to serialize the
// request. If a URLQuery method is implemented, the returned [url.Values] will be
// used as query strings to the url.
//
// If your params struct uses [param.Field], you must provide either [MarshalJSON],
// [URLQuery], and/or [MarshalForm] functions. It is undefined behavior to use a
// struct uses [param.Field] without specifying how it is serialized.
//
// Any "…Params" object defined in this library can be used as the request
// argument. Note that 'path' arguments will not be forwarded into the url.
//
// The response body will be deserialized into the res variable, depending on its
// type:
//
//   - A pointer to a [*http.Response] is populated by the raw response.
//   - A pointer to a byte array will be populated with the contents of the request
//     body.
//   - A pointer to any other type uses this library's default JSON decoding, which
//     respects UnmarshalJSON if it is defined on the type.
//   - A nil value will not read the response body.
//
// For even greater flexibility, see [option.WithResponseInto] and
// [option.WithResponseBodyInto].
func (r *Client) Execute(ctx context.Context, method string, path string, params any, res any, opts ...option.RequestOption) error {
	opts = slices.Concat(r.options, opts)
	return requestconfig.ExecuteNewRequest(ctx, method, path, params, res, opts...)
}

// Get makes a GET request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Get(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodGet, path, params, res, opts...)
}

// Post makes a POST request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Post(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPost, path, params, res, opts...)
}

// Put makes a PUT request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Put(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPut, path, params, res, opts...)
}

// Patch makes a PATCH request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Patch(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPatch, path, params, res, opts...)
}

// Delete makes a DELETE request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Delete(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodDelete, path, params, res, opts...)
}

// One endpoint for the web, news, research papers, people, and companies. Pick
// where to search with `index.id`, add that index's filters, and get ranked links
// back. Each result can include company, person, and paper records. A `self`
// record describes the result. A `mention` describes a person, company, or paper
// it references.
//
// Each 10 results cost 1 credit on `web`, `news`, and `scholar`, 10 on `people`
// (50 in `ultra` mode), and 2 on `companies` (10 in `ultra` mode). Highlights add
// 1 credit per 10 results.
//
// Page with `cursor` and `next_cursor` on every index but `web`, which returns up
// to 100 results in one page.
//
// Basic `web` searches, up to 10 results without highlights, also work without an
// API key, with rate limits. The other indexes and highlights need an API key.
func (r *Client) Search(ctx context.Context, body SearchParams, opts ...option.RequestOption) (res *SearchResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "search"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}
