# [![Context.dev Go SDK](https://raw.githubusercontent.com/context-dot-dev/context-go-sdk/main/docs/assets/context-dev-go-sdk.png)](https://www.context.dev/)

<!-- x-release-please-start-version -->

<a href="https://pkg.go.dev/github.com/context-dot-dev/context-go-sdk/v2"><img src="https://pkg.go.dev/badge/github.com/context-dot-dev/context-go-sdk/v2.svg" alt="Go Reference"></a>

<!-- x-release-please-end -->

Context.dev lets AI agents search the live web, read pages as Markdown, and get answers with sources. Every web page scrape includes JavaScript rendering, stealth mode, and automatic proxy selection at no extra charge. Context.dev reports a [99.96% scrape success rate](https://www.context.dev/).

This is the official Go SDK. Use it to scrape a single page, map a site, look up brand assets, monitor changes, or crawl and scrape pages in batches.

## Installation

With Go 1.22 or later, run this command in your Go module. For a new project, run `go mod init example.com/demo` first.

```sh
go get github.com/context-dot-dev/context-go-sdk/v2
```

## Usage

You can try Scrape and Search without an API key. These requests are free and rate limited. For the other examples, [get an API key](https://www.context.dev/dashboard/api-keys) and set `CONTEXT_DEV_API_KEY` on your server. The SDK reads it automatically.

Save one example at a time as `main.go` and run `go run main.go`. Each example is a complete program.

### Scrape

[Read a page](https://docs.context.dev/api-reference/web-scraping/scrape) as Markdown. Replace `https://example.com` with the URL you want to read.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	page, err := client.Web.Scrape(ctx, contextdev.WebScrapeParams{
		URL:     "https://example.com",
		Formats: contextdev.WebScrapeParamsFormats{Markdown: contextdev.Bool(true)},
	})
	if err != nil {
		log.Fatal(err)
	}
	if !page.Markdown.Success {
		log.Fatal(page.Markdown.Message)
	}
	fmt.Println(page.Markdown.Data)
}
```

`page.URL` is the final URL after redirects. Each requested format has its own `Success` flag. If `page.IsPartial` is true, check each format’s `ErrorCode` and `Message` before using its data.

### Search

[Search the web](https://docs.context.dev/api-reference/web-scraping/search) for up to three pages on MDN. Without a key, you can request up to 10 web results.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	search, err := client.Search(ctx, contextdev.SearchParams{
		Query: "MDN AbortController",
		Index: contextdev.SearchParamsIndexUnion{
			OfWeb: &contextdev.SearchParamsIndexWeb{IncludeDomains: []string{"developer.mozilla.org"}},
		},
		Limit: contextdev.Int(3),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, result := range search.Results {
		fmt.Println(result.Title, result.URL)
	}
}
```

Results are ranked by relevance. To verify a claim, pass the result’s `URL` to [Scrape](#scrape) and read the supporting passage.

### Map

[Discover URLs](https://docs.context.dev/api-reference/web-scraping/map) on one domain. Use `MaxLinks` to limit the number of links returned.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	site, err := client.Web.MapURLs(ctx, contextdev.WebMapURLsParams{
		Domain:   "docs.context.dev",
		MaxLinks: contextdev.Int(10),
	})
	if err != nil {
		log.Fatal(err)
	}
	if site.Partial {
		log.Print("The map is incomplete.")
	}
	for _, link := range site.URLs {
		fmt.Println(link.URL, link.Title)
	}
}
```

Page titles can be missing. To read selected URLs, pass them to [Batch scrape](#batch-scrape).

### Answer

[Research a question](https://docs.context.dev/api-reference/web-extraction/answers) across sources. Give `JsonFormat` an example of the output you want.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	answer, err := client.Web.Answers(ctx, contextdev.WebAnswersParams{
		Task:       "Which Go versions does the Context.dev SDK support? Use docs.context.dev.",
		JsonFormat: map[string]any{"minimum_go_version": ""},
		Mode:       "fast",
	})
	if err != nil {
		log.Fatal(err)
	}
	if answer.Partial {
		log.Print("The answer is incomplete.")
	}
	fmt.Println(answer.JsonContent, answer.Sources)
}
```

Missing values can be `nil`. Check the listed sources before citing a specific claim.

### Brand

[Look up a company](https://docs.context.dev/api-reference/brand-intelligence/brand) by domain to get its name, logos, and colors.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	result, err := client.Brand.Lookup(ctx, contextdev.BrandLookupParams{
		OfByDomain: &contextdev.BrandLookupParamsBodyByDomain{Domain: "stripe.com"},
	})
	if err != nil {
		log.Fatal(err)
	}
	if result.Partial {
		log.Print("Some brand fields may be missing.")
	}
	fmt.Println(result.Brand.Name, result.Brand.Logos, result.Brand.Colors)
}
```

For a company name, set `OfByName` to `&contextdev.BrandLookupParamsBodyByName{Name: "Stripe"}` in place of `OfByDomain`.

### Monitor

[Watch a page](https://docs.context.dev/api-reference/monitors/create) for changes. **Running this example starts a recurring daily check that can consume credits.** The first run records a baseline.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	monitor, err := client.Monitors.New(ctx, contextdev.MonitorNewParams{
		Name: "Context.dev pricing",
		Target: contextdev.MonitorNewParamsTargetUnion{
			OfPage: &contextdev.MonitorNewParamsTargetPage{URL: "https://www.context.dev/pricing"},
		},
		Schedule: contextdev.MonitorNewParamsSchedule{Type: "interval", Frequency: 1, Unit: "days"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(monitor.ID, monitor.Status)
}
```

Save `monitor.ID`. Use `client.Monitors.ListChanges(ctx, monitor.ID, contextdev.MonitorListChangesParams{})` to read changes. To pause checks, call `client.Monitors.Update(ctx, monitor.ID, contextdev.MonitorUpdateParams{Status: "paused"})`.

### Batch crawl

Start with one URL and [follow links in the background](https://docs.context.dev/api-reference/batches/submit). This example fetches up to five pages, at most one link away from the starting page.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	data := contextdev.BatchSubmitParamsInputCrawlDataCrawlWithScrapeAnything{}
	data.Formats.Markdown = contextdev.Bool(true)
	start := contextdev.BatchSubmitParamsInputCrawlDataCrawlWithScrapeAnythingSourceStartURL{
		URL: "https://docs.context.dev",
	}
	start.Controls.MaxURLs = contextdev.Int(5)
	start.Controls.MaxDepth = contextdev.Int(1)
	data.Source.OfStartURL = &start

	batch, err := client.Batch.Submit(ctx, contextdev.BatchSubmitParams{
		Input: contextdev.BatchSubmitParamsInputUnion{
			OfCrawl: &contextdev.BatchSubmitParamsInputCrawl{
				Data: contextdev.BatchSubmitParamsInputCrawlDataUnion{OfCrawlWithScrapeAnything: &data},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(batch.ID, batch.Status)
}
```

`MaxURLs` sets the page budget. Context.dev reserves credits for that many pages and refunds unused credits. Save `batch.ID` to [check progress and read results](https://docs.context.dev/batches/results.md#check-status).

### Batch scrape

[Queue a list of known URLs](https://docs.context.dev/api-reference/batches/submit). The batch processes only the pages you supply.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/context-dot-dev/context-go-sdk/v2"
)

func main() {
	ctx := context.Background()
	client := contextdev.NewClient()
	data := contextdev.BatchSubmitParamsInputScrapeDataScrapeAnything{}
	data.Formats.Markdown = contextdev.Bool(true)
	data.URLs = []contextdev.BatchSubmitParamsInputScrapeDataScrapeAnythingURL{
		{URL: "https://example.com"},
		{URL: "https://example.org"},
	}

	batch, err := client.Batch.Submit(ctx, contextdev.BatchSubmitParams{
		Input: contextdev.BatchSubmitParamsInputUnion{
			OfScrape: &contextdev.BatchSubmitParamsInputScrape{
				Data: contextdev.BatchSubmitParamsInputScrapeDataUnion{OfScrapeAnything: &data},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(batch.ID, batch.Status)
}
```

For either batch mode, check `client.Batch.Get(ctx, batch.ID)`. When `Status` is `"completed"`, call `client.Batch.GetResults(ctx, batch.ID, contextdev.BatchGetResultsParams{})`. Read `Data` for individual results and pass `NextCursor` as `Cursor` to fetch the next page.

---

[MIT License](https://github.com/context-dot-dev/context-go-sdk/blob/main/LICENSE) · [Go JSON license](https://github.com/context-dot-dev/context-go-sdk/blob/main/internal/encoding/json/LICENSE)
