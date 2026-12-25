// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev

import (
	"encoding/json"
	"time"

	"github.com/context-dot-dev/context-go-sdk/v2/internal/apijson"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/param"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/respjson"
	"github.com/context-dot-dev/context-go-sdk/v2/shared/constant"
)

type SearchResponse struct {
	// Pass as `cursor` to fetch the next page. `null` on the last page, and always on
	// `web`.
	NextCursor string `json:"next_cursor" api:"required"`
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// Results, best match first.
	Results []SearchResponseResult `json:"results" api:"required"`
	// Credits this request used and your remaining balance.
	KeyMetadata SearchResponseKeyMetadata `json:"key_metadata"`
	Swarm       SearchResponseSwarm       `json:"swarm"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NextCursor  respjson.Field
		RequestID   respjson.Field
		Results     respjson.Field
		KeyMetadata respjson.Field
		Swarm       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponse) RawJSON() string { return r.JSON.raw }
func (r *SearchResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SearchResponseResult struct {
	// Short summary of the result.
	Description string `json:"description" api:"required"`
	// Company, person, and paper details: for the result itself (`self`) or anything
	// it references (`mention`). `null` means unknown. Skip types you don't recognize.
	Entities []SearchResponseResultEntityUnion `json:"entities" api:"required"`
	// Publish date, in ISO 8601. `null` when unknown.
	PublishedAt time.Time `json:"published_at" api:"required" format:"date-time"`
	// Page title, headline, paper title, person's name, or company name.
	Title string `json:"title" api:"required"`
	// Link to the page, article, paper, LinkedIn profile, or company website.
	URL string `json:"url" api:"required"`
	// Passages of the result that best match your query. Returned when you send
	// `highlights`.
	Highlights []string `json:"highlights"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Entities    respjson.Field
		PublishedAt respjson.Field
		Title       respjson.Field
		URL         respjson.Field
		Highlights  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResult) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SearchResponseResultEntityUnion contains all possible properties and values from
// [SearchResponseResultEntityCompany], [SearchResponseResultEntityPerson],
// [SearchResponseResultEntityPaper].
//
// Use the [SearchResponseResultEntityUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SearchResponseResultEntityUnion struct {
	Name     string `json:"name"`
	Relation string `json:"relation"`
	// Any of "company", "person", "paper".
	Type        string `json:"type"`
	ID          string `json:"id"`
	Description string `json:"description"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Domain string `json:"domain"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Employees SearchResponseResultEntityCompanyEmployees `json:"employees"`
	// This field is from variant [SearchResponseResultEntityCompany].
	FoundedYear int64 `json:"founded_year"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Funding SearchResponseResultEntityCompanyFunding `json:"funding"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Headquarters SearchResponseResultEntityCompanyHeadquarters `json:"headquarters"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Industries []string `json:"industries"`
	// This field is from variant [SearchResponseResultEntityCompany].
	OperatingStatus string `json:"operating_status"`
	// This field is from variant [SearchResponseResultEntityCompany].
	OrganizationType string `json:"organization_type"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Revenue SearchResponseResultEntityCompanyRevenue `json:"revenue"`
	// This field is from variant [SearchResponseResultEntityCompany].
	Socials SearchResponseResultEntityCompanySocials `json:"socials"`
	// This field is from variant [SearchResponseResultEntityCompany].
	StockSymbols []string `json:"stock_symbols"`
	// This field is from variant [SearchResponseResultEntityPerson].
	IsFounder bool `json:"is_founder"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Location SearchResponseResultEntityPersonLocation `json:"location"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Match SearchResponseResultEntityPersonMatch `json:"match"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Profiles []string `json:"profiles"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Role SearchResponseResultEntityPersonRole `json:"role"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Schools []string `json:"schools"`
	// This field is from variant [SearchResponseResultEntityPerson].
	Skills []string `json:"skills"`
	// This field is from variant [SearchResponseResultEntityPerson].
	YearsOfExperience int64 `json:"years_of_experience"`
	// This field is from variant [SearchResponseResultEntityPaper].
	Title string `json:"title"`
	// This field is from variant [SearchResponseResultEntityPaper].
	FullTextFormat string `json:"full_text_format"`
	// This field is from variant [SearchResponseResultEntityPaper].
	FullTextURL string `json:"full_text_url"`
	// This field is from variant [SearchResponseResultEntityPaper].
	PublishedAt time.Time `json:"published_at"`
	// This field is from variant [SearchResponseResultEntityPaper].
	Snippet string `json:"snippet"`
	// This field is from variant [SearchResponseResultEntityPaper].
	URL  string `json:"url"`
	JSON struct {
		Name              respjson.Field
		Relation          respjson.Field
		Type              respjson.Field
		ID                respjson.Field
		Description       respjson.Field
		Domain            respjson.Field
		Employees         respjson.Field
		FoundedYear       respjson.Field
		Funding           respjson.Field
		Headquarters      respjson.Field
		Industries        respjson.Field
		OperatingStatus   respjson.Field
		OrganizationType  respjson.Field
		Revenue           respjson.Field
		Socials           respjson.Field
		StockSymbols      respjson.Field
		IsFounder         respjson.Field
		Location          respjson.Field
		Match             respjson.Field
		Profiles          respjson.Field
		Role              respjson.Field
		Schools           respjson.Field
		Skills            respjson.Field
		YearsOfExperience respjson.Field
		Title             respjson.Field
		FullTextFormat    respjson.Field
		FullTextURL       respjson.Field
		PublishedAt       respjson.Field
		Snippet           respjson.Field
		URL               respjson.Field
		raw               string
	} `json:"-"`
}

// anySearchResponseResultEntity is implemented by each variant of
// [SearchResponseResultEntityUnion] to add type safety for the return type of
// [SearchResponseResultEntityUnion.AsAny]
type anySearchResponseResultEntity interface {
	implSearchResponseResultEntityUnion()
}

func (SearchResponseResultEntityCompany) implSearchResponseResultEntityUnion() {}
func (SearchResponseResultEntityPerson) implSearchResponseResultEntityUnion()  {}
func (SearchResponseResultEntityPaper) implSearchResponseResultEntityUnion()   {}

// Use the following switch statement to find the correct variant
//
//	switch variant := SearchResponseResultEntityUnion.AsAny().(type) {
//	case contextdev.SearchResponseResultEntityCompany:
//	case contextdev.SearchResponseResultEntityPerson:
//	case contextdev.SearchResponseResultEntityPaper:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u SearchResponseResultEntityUnion) AsAny() anySearchResponseResultEntity {
	switch u.Type {
	case "company":
		return u.AsCompany()
	case "person":
		return u.AsPerson()
	case "paper":
		return u.AsPaper()
	}
	return nil
}

func (u SearchResponseResultEntityUnion) AsCompany() (v SearchResponseResultEntityCompany) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SearchResponseResultEntityUnion) AsPerson() (v SearchResponseResultEntityPerson) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SearchResponseResultEntityUnion) AsPaper() (v SearchResponseResultEntityPaper) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SearchResponseResultEntityUnion) RawJSON() string { return u.JSON.raw }

func (r *SearchResponseResultEntityUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A company, with any business details available.
type SearchResponseResultEntityCompany struct {
	// Company name or, if unavailable, its domain.
	Name string `json:"name" api:"required"`
	// `self` describes the result itself. `mention` is something the result
	// references.
	//
	// Any of "self", "mention".
	Relation string `json:"relation" api:"required"`
	// Always `company`.
	Type constant.Company `json:"type" default:"company"`
	// Stable ID of the record. Always present for `self`; missing for mentions that
	// couldn't be matched.
	ID string `json:"id"`
	// What the company does.
	Description string `json:"description" api:"nullable"`
	// Website domain of the company.
	Domain string `json:"domain"`
	// Employee headcount, as an exact count, a range, or both.
	Employees SearchResponseResultEntityCompanyEmployees `json:"employees"`
	// Year the company was founded.
	FoundedYear int64 `json:"founded_year" api:"nullable"`
	// Funding history.
	Funding SearchResponseResultEntityCompanyFunding `json:"funding"`
	// Where the company is headquartered.
	Headquarters SearchResponseResultEntityCompanyHeadquarters `json:"headquarters"`
	// Industries the company operates in.
	Industries []string `json:"industries"`
	// Operating status, such as `active`, `acquired`, or `closed`.
	OperatingStatus string `json:"operating_status" api:"nullable"`
	// Company type, such as `public_company` or `privately_held`.
	OrganizationType string `json:"organization_type" api:"nullable"`
	// Estimated annual revenue range, in US dollars.
	Revenue SearchResponseResultEntityCompanyRevenue `json:"revenue"`
	// Social profiles of the company.
	Socials SearchResponseResultEntityCompanySocials `json:"socials"`
	// Known stock listings and ticker symbols.
	StockSymbols []string `json:"stock_symbols"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name             respjson.Field
		Relation         respjson.Field
		Type             respjson.Field
		ID               respjson.Field
		Description      respjson.Field
		Domain           respjson.Field
		Employees        respjson.Field
		FoundedYear      respjson.Field
		Funding          respjson.Field
		Headquarters     respjson.Field
		Industries       respjson.Field
		OperatingStatus  respjson.Field
		OrganizationType respjson.Field
		Revenue          respjson.Field
		Socials          respjson.Field
		StockSymbols     respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompany) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompany) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Employee headcount, as an exact count, a range, or both.
type SearchResponseResultEntityCompanyEmployees struct {
	// Exact employee count. `null` when unknown.
	Count int64 `json:"count" api:"nullable"`
	// Upper bound of the headcount range. `null` for open-ended ranges.
	Max int64 `json:"max" api:"nullable"`
	// Lower bound of the headcount range.
	Min int64 `json:"min" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Max         respjson.Field
		Min         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyEmployees) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyEmployees) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Funding history.
type SearchResponseResultEntityCompanyFunding struct {
	// Number of rounds, including those of unknown type.
	RoundCount int64 `json:"round_count" api:"required"`
	// Rounds of known type. Only the latest round can include an amount.
	Rounds []SearchResponseResultEntityCompanyFundingRound `json:"rounds" api:"required"`
	// Most recent round of known type. `null` when unknown.
	LatestRound SearchResponseResultEntityCompanyFundingLatestRound `json:"latest_round" api:"nullable"`
	// Current funding stage, such as `series_b`. `null` when unknown.
	Stage string `json:"stage" api:"nullable"`
	// Total disclosed funding in US dollars, including amounts missing from `rounds`.
	TotalUsd int64 `json:"total_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RoundCount  respjson.Field
		Rounds      respjson.Field
		LatestRound respjson.Field
		Stage       respjson.Field
		TotalUsd    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyFunding) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyFunding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SearchResponseResultEntityCompanyFundingRound struct {
	// Announcement date, as `YYYY-MM-DD`.
	Date string `json:"date" api:"required"`
	// Round type, such as `seed` or `series_b`.
	Type string `json:"type" api:"required"`
	// Round size in US dollars. `null` when not available.
	AmountUsd int64 `json:"amount_usd" api:"nullable"`
	// Whether the round is the `initial` financing or an `extension`. `null` when
	// unknown.
	//
	// Any of "initial", "extension".
	Phase string `json:"phase" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Type        respjson.Field
		AmountUsd   respjson.Field
		Phase       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyFundingRound) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyFundingRound) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Most recent round of known type. `null` when unknown.
type SearchResponseResultEntityCompanyFundingLatestRound struct {
	// Announcement date, as `YYYY-MM-DD`.
	Date string `json:"date" api:"required"`
	// Round type, such as `seed` or `series_b`.
	Type string `json:"type" api:"required"`
	// Round size in US dollars. `null` when not available.
	AmountUsd int64 `json:"amount_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Type        respjson.Field
		AmountUsd   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyFundingLatestRound) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyFundingLatestRound) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the company is headquartered.
type SearchResponseResultEntityCompanyHeadquarters struct {
	// City.
	City string `json:"city" api:"nullable"`
	// ISO 3166-1 alpha-2 country code, such as `US`.
	CountryCode string `json:"country_code" api:"nullable"`
	// Postal code.
	PostalCode string `json:"postal_code" api:"nullable"`
	// State or region.
	Region string `json:"region" api:"nullable"`
	// Street address.
	StreetAddress string `json:"street_address" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City          respjson.Field
		CountryCode   respjson.Field
		PostalCode    respjson.Field
		Region        respjson.Field
		StreetAddress respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyHeadquarters) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyHeadquarters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Estimated annual revenue range, in US dollars.
type SearchResponseResultEntityCompanyRevenue struct {
	// High end of the annual revenue estimate, in US dollars.
	MaxUsd int64 `json:"max_usd" api:"nullable"`
	// Low end of the annual revenue estimate, in US dollars.
	MinUsd int64 `json:"min_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MaxUsd      respjson.Field
		MinUsd      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanyRevenue) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanyRevenue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Social profiles of the company.
type SearchResponseResultEntityCompanySocials struct {
	// Crunchbase profile URL. `null` when unknown.
	Crunchbase string `json:"crunchbase" api:"nullable"`
	// Facebook page URL. `null` when unknown.
	Facebook string `json:"facebook" api:"nullable"`
	// GitHub organization URL. `null` when unknown.
	GitHub string `json:"github" api:"nullable"`
	// Instagram profile URL. `null` when unknown.
	Instagram string `json:"instagram" api:"nullable"`
	// LinkedIn page URL. `null` when unknown.
	Linkedin string `json:"linkedin" api:"nullable"`
	// Wellfound profile URL. `null` when unknown.
	Wellfound string `json:"wellfound" api:"nullable"`
	// X (Twitter) profile URL. `null` when unknown.
	X string `json:"x" api:"nullable"`
	// YouTube channel URL. `null` when unknown.
	Youtube string `json:"youtube" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Crunchbase  respjson.Field
		Facebook    respjson.Field
		GitHub      respjson.Field
		Instagram   respjson.Field
		Linkedin    respjson.Field
		Wellfound   respjson.Field
		X           respjson.Field
		Youtube     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityCompanySocials) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityCompanySocials) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A person, with any professional details available.
type SearchResponseResultEntityPerson struct {
	// Full name.
	Name string `json:"name" api:"required"`
	// `self` describes the result itself. `mention` is something the result
	// references.
	//
	// Any of "self", "mention".
	Relation string `json:"relation" api:"required"`
	// Always `person`.
	Type constant.Person `json:"type" default:"person"`
	// Stable ID of the record. Always present for `self`; missing for mentions that
	// couldn't be matched.
	ID string `json:"id"`
	// What the person does.
	Description string `json:"description" api:"nullable"`
	// Whether the person is currently a founder or co-founder. `null` when unknown.
	IsFounder bool `json:"is_founder" api:"nullable"`
	// Where the person lives.
	Location SearchResponseResultEntityPersonLocation `json:"location"`
	// How well the person matches the query. Returned only in `ultra` mode.
	Match SearchResponseResultEntityPersonMatch `json:"match"`
	// Public profile URLs. Send one to `POST /people/enrich` as `social_urls` for the
	// full profile.
	Profiles []string `json:"profiles"`
	// The person's current role.
	Role SearchResponseResultEntityPersonRole `json:"role"`
	// Schools attended.
	Schools []string `json:"schools"`
	// Professional skills.
	Skills []string `json:"skills"`
	// Years of professional experience. `null` when unknown.
	YearsOfExperience int64 `json:"years_of_experience" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name              respjson.Field
		Relation          respjson.Field
		Type              respjson.Field
		ID                respjson.Field
		Description       respjson.Field
		IsFounder         respjson.Field
		Location          respjson.Field
		Match             respjson.Field
		Profiles          respjson.Field
		Role              respjson.Field
		Schools           respjson.Field
		Skills            respjson.Field
		YearsOfExperience respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPerson) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPerson) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the person lives.
type SearchResponseResultEntityPersonLocation struct {
	// City.
	City string `json:"city" api:"required"`
	// ISO 3166-1 alpha-2 country code, such as `US`.
	CountryCode string `json:"country_code" api:"required"`
	// State or region.
	Region string `json:"region" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		CountryCode respjson.Field
		Region      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPersonLocation) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPersonLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How well the person matches the query. Returned only in `ultra` mode.
type SearchResponseResultEntityPersonMatch struct {
	// How well the person matches the query, from 0 to 1.
	Confidence float64 `json:"confidence" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Confidence  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPersonMatch) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPersonMatch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The person's current role.
type SearchResponseResultEntityPersonRole struct {
	// Current employer. `null` when unknown.
	Company SearchResponseResultEntityPersonRoleCompany `json:"company" api:"required"`
	// Areas of responsibility, such as `sales`.
	Functions []string `json:"functions" api:"required"`
	// Seniority level, such as `executive`.
	Seniority string `json:"seniority" api:"required"`
	// When the role started, as `YYYY-MM-DD`.
	StartedOn string `json:"started_on" api:"required"`
	// Job title.
	Title string `json:"title" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Company     respjson.Field
		Functions   respjson.Field
		Seniority   respjson.Field
		StartedOn   respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPersonRole) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPersonRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current employer. `null` when unknown.
type SearchResponseResultEntityPersonRoleCompany struct {
	// Website domain of the company.
	Domain string `json:"domain" api:"required"`
	// Company name.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain      respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPersonRoleCompany) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPersonRoleCompany) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A research paper, with any details available.
type SearchResponseResultEntityPaper struct {
	// `self` describes the result itself. `mention` is something the result
	// references.
	//
	// Any of "self", "mention".
	Relation string `json:"relation" api:"required"`
	// Title of the paper.
	Title string `json:"title" api:"required"`
	// Always `paper`.
	Type constant.Paper `json:"type" default:"paper"`
	// Stable ID of the record. Always present for `self`; missing for mentions that
	// couldn't be matched.
	ID string `json:"id"`
	// Format of the full text at `full_text_url`. `jats` is JATS XML.
	//
	// Any of "pdf", "html", "jats".
	FullTextFormat string `json:"full_text_format"`
	// Direct URL of the full text.
	FullTextURL string `json:"full_text_url" format:"uri"`
	// When the paper was published. `null` when unknown.
	PublishedAt time.Time `json:"published_at" api:"nullable" format:"date-time"`
	// Passage that matches your query, or the opening passage when you send only a
	// paper ID.
	Snippet string `json:"snippet"`
	// URL of the paper's landing page.
	URL string `json:"url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Relation       respjson.Field
		Title          respjson.Field
		Type           respjson.Field
		ID             respjson.Field
		FullTextFormat respjson.Field
		FullTextURL    respjson.Field
		PublishedAt    respjson.Field
		Snippet        respjson.Field
		URL            respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseResultEntityPaper) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseResultEntityPaper) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type SearchResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// True when this request ran above the normal concurrency limit at 2× the usual
	// credit cost.
	Burst bool `json:"burst"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		Burst            respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SearchResponseSwarm struct {
	// Share this ID across agents in the same organization. Use a new ID for each
	// research run.
	ID                string `json:"id" api:"required"`
	DuplicatesSkipped int64  `json:"duplicates_skipped" api:"required"`
	// No remaining candidates in this retrieval window and no next page.
	Exhausted bool `json:"exhausted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		DuplicatesSkipped respjson.Field
		Exhausted         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SearchResponseSwarm) RawJSON() string { return r.JSON.raw }
func (r *SearchResponseSwarm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SearchParams struct {
	// What to search for, in plain language. Up to 500 characters, or 5000 in `ultra`
	// mode.
	Query string `json:"query" api:"required"`
	// `next_cursor` from the previous page. Keep the same `query`, `index`, and
	// `limit`. Not available on `web`, which returns every result in one page.
	Cursor param.Opt[string] `json:"cursor,omitzero"`
	// Results per page.
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// What to search: `web`, `news`, `scholar`, `people`, or `companies`, each with
	// its own filters. Defaults to `web`.
	Index SearchParamsIndexUnion `json:"index,omitzero"`
	// IDs of access policies to apply. A URL must pass all of them. Access policies
	// must be enabled for your organization.
	Policies []string `json:"policies,omitzero"`
	// Return only results not yet claimed by this swarm in the last 24 hours. Requires
	// authentication and is unavailable with zero data retention.
	Swarm SearchParamsSwarm `json:"swarm,omitzero"`
	// Labels for this request. Filter usage and logs by them in the dashboard or with
	// `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Time limit for the request. It fails with 408 when time runs out.
	TimeoutOpts SearchParamsTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
	// your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr SearchParamsZdr `json:"zdr,omitzero"`
	paramObj
}

func (r SearchParams) MarshalJSON() (data []byte, err error) {
	type shadow SearchParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type SearchParamsIndexUnion struct {
	OfWeb       *SearchParamsIndexWeb       `json:",omitzero,inline"`
	OfNews      *SearchParamsIndexNews      `json:",omitzero,inline"`
	OfScholar   *SearchParamsIndexScholar   `json:",omitzero,inline"`
	OfPeople    *SearchParamsIndexPeople    `json:",omitzero,inline"`
	OfCompanies *SearchParamsIndexCompanies `json:",omitzero,inline"`
	paramUnion
}

func (u SearchParamsIndexUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWeb,
		u.OfNews,
		u.OfScholar,
		u.OfPeople,
		u.OfCompanies)
}
func (u *SearchParamsIndexUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[SearchParamsIndexUnion](
		"id",
		apijson.Discriminator[SearchParamsIndexWeb]("web"),
		apijson.Discriminator[SearchParamsIndexNews]("news"),
		apijson.Discriminator[SearchParamsIndexScholar]("scholar"),
		apijson.Discriminator[SearchParamsIndexPeople]("people"),
		apijson.Discriminator[SearchParamsIndexCompanies]("companies"),
	)
}

// The property ID is required.
type SearchParamsIndexWeb struct {
	// Publish date range. Pages with no known publish date are left out.
	Date SearchParamsIndexWebDate `json:"date,omitzero"`
	// Leave out results from these domains, such as `pinterest.com`.
	ExcludeDomains []string `json:"excludeDomains,omitzero"`
	// Also return the passages that best match your query. Send `{}` for the defaults.
	// Adds 1 credit per 10 results.
	Highlights SearchParamsIndexWebHighlights `json:"highlights,omitzero"`
	// Only return results from these domains, such as `arxiv.org`.
	IncludeDomains []string `json:"includeDomains,omitzero"`
	// Only return results in these languages, as codes such as `en` or `de`.
	//
	// Any of "am", "ar", "az", "be", "bg", "bn", "ca", "ceb", "cs", "cy", "da", "de",
	// "el", "en", "es", "et", "eu", "fa", "fi", "fr", "gu", "ha", "haw", "he", "hi",
	// "hr", "hu", "hy", "id", "is", "it", "ja", "ka", "kk", "kn", "ko", "ku", "ky",
	// "lo", "lt", "lv", "mk", "ml", "mn", "mr", "ms", "ne", "nl", "no", "or", "pa",
	// "pl", "ps", "pt", "ro", "ru", "sk", "sl", "so", "sq", "sr", "sv", "sw", "ta",
	// "te", "th", "tl", "tr", "uk", "ur", "uz", "vi", "yo", "zh".
	Languages []string `json:"languages,omitzero"`
	// The entire internet: pages, articles, papers, and docs. 1 credit per 10 results.
	//
	// This field can be elided, and will marshal its zero value as "web".
	ID constant.Web `json:"id" default:"web"`
	paramObj
}

func (r SearchParamsIndexWeb) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Publish date range. Pages with no known publish date are left out.
type SearchParamsIndexWebDate struct {
	// Earliest publish date, such as `2026-11-01`. Accepts an ISO 8601 date or
	// date-time.
	From time.Time `json:"from,omitzero" format:"date-time"`
	// Latest publish date, such as `2026-11-30`. A date alone includes that whole day
	// (UTC).
	To time.Time `json:"to,omitzero" format:"date-time"`
	paramObj
}

func (r SearchParamsIndexWebDate) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexWebDate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexWebDate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Also return the passages that best match your query. Send `{}` for the defaults.
// Adds 1 credit per 10 results.
type SearchParamsIndexWebHighlights struct {
	// Maximum combined length of the passages per result, in characters.
	MaxCharacters param.Opt[int64] `json:"maxCharacters,omitzero"`
	paramObj
}

func (r SearchParamsIndexWebHighlights) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexWebHighlights
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexWebHighlights) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Filter by one of `includeDomains`, `countries`, `languages`, or `types`, plus an
// optional `date`.
//
// The property ID is required.
type SearchParamsIndexNews struct {
	// Only return articles from publishers in these countries (up to 3), as ISO 3166-1
	// alpha-2 codes such as `us`.
	//
	// Any of "ae", "ar", "au", "bg", "br", "ca", "cg", "ch", "cl", "cn", "cz", "de",
	// "fi", "fr", "gb", "hk", "ie", "il", "in", "it", "jp", "kr", "mx", "ng", "nl",
	// "pk", "qa", "sa", "se", "sg", "tr", "ua", "us", "za".
	Countries []string `json:"countries,omitzero"`
	// Publish date range.
	Date SearchParamsIndexNewsDate `json:"date,omitzero"`
	// Also return the passages that best match your query. Send `{}` for the defaults.
	// Adds 1 credit per 10 results.
	Highlights SearchParamsIndexNewsHighlights `json:"highlights,omitzero"`
	// Only return articles from these publisher domains (up to 3), such as
	// `reuters.com`.
	IncludeDomains []string `json:"includeDomains,omitzero"`
	// Only return articles in these languages (up to 3), as codes such as `en`.
	//
	// Any of "am", "ar", "az", "be", "bg", "bn", "ca", "ceb", "cs", "cy", "da", "de",
	// "el", "en", "es", "et", "eu", "fa", "fi", "fr", "gu", "ha", "haw", "he", "hi",
	// "hr", "hu", "hy", "id", "is", "it", "ja", "ka", "kk", "kn", "ko", "ku", "ky",
	// "lo", "lt", "lv", "mk", "ml", "mn", "mr", "ms", "ne", "nl", "no", "or", "pa",
	// "pl", "ps", "pt", "ro", "ru", "sk", "sl", "so", "sq", "sr", "sv", "sw", "ta",
	// "te", "th", "tl", "tr", "uk", "ur", "uz", "vi", "yo", "zh".
	Languages []string `json:"languages,omitzero"`
	// Only return these types of coverage (up to 3), such as `press_release`.
	//
	// Any of "editorial", "press_release", "regulatory_filing", "advisory".
	Types []string `json:"types,omitzero"`
	// News articles from publishers worldwide. 1 credit per 10 results.
	//
	// This field can be elided, and will marshal its zero value as "news".
	ID constant.News `json:"id" default:"news"`
	paramObj
}

func (r SearchParamsIndexNews) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexNews
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexNews) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Publish date range.
type SearchParamsIndexNewsDate struct {
	// Earliest publish date, such as `2026-11-01`. Accepts an ISO 8601 date or
	// date-time.
	From time.Time `json:"from,omitzero" format:"date-time"`
	// Latest publish date, such as `2026-11-30`. A date alone includes that whole day
	// (UTC).
	To time.Time `json:"to,omitzero" format:"date-time"`
	paramObj
}

func (r SearchParamsIndexNewsDate) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexNewsDate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexNewsDate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Also return the passages that best match your query. Send `{}` for the defaults.
// Adds 1 credit per 10 results.
type SearchParamsIndexNewsHighlights struct {
	// Maximum combined length of the passages per result, in characters.
	MaxCharacters param.Opt[int64] `json:"maxCharacters,omitzero"`
	paramObj
}

func (r SearchParamsIndexNewsHighlights) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexNewsHighlights
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexNewsHighlights) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property ID is required.
type SearchParamsIndexScholar struct {
	// Publication date range. Undated papers are left out.
	Date SearchParamsIndexScholarDate `json:"date,omitzero"`
	// `relevance` puts the closest matches first. `date_desc` puts the newest first
	// and undated papers last. Both cover the top 250 matches.
	//
	// Any of "relevance", "date_desc".
	Sort string `json:"sort,omitzero"`
	// Research papers from arXiv, Europe PMC, bioRxiv, medRxiv, ChemRxiv and PubMed. 1
	// credit per 10 results.
	//
	// This field can be elided, and will marshal its zero value as "scholar".
	ID constant.Scholar `json:"id" default:"scholar"`
	paramObj
}

func (r SearchParamsIndexScholar) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexScholar
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexScholar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SearchParamsIndexScholar](
		"sort", "relevance", "date_desc",
	)
}

// Publication date range. Undated papers are left out.
type SearchParamsIndexScholarDate struct {
	// Earliest publish date, such as `2026-11-01`. Accepts an ISO 8601 date or
	// date-time.
	From time.Time `json:"from,omitzero" format:"date-time"`
	// Latest publish date, such as `2026-11-30`. A date alone includes that whole day
	// (UTC).
	To time.Time `json:"to,omitzero" format:"date-time"`
	paramObj
}

func (r SearchParamsIndexScholarDate) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexScholarDate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexScholarDate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property ID is required.
type SearchParamsIndexPeople struct {
	// `fast` matches role, location, and background in seconds. `ultra` checks every
	// person against each part of your query and adds a `match` score; it can take up
	// to 30 seconds.
	//
	// Any of "fast", "ultra".
	Mode string `json:"mode,omitzero"`
	// 1 billion professional profiles. 10 credits per 10 results, or 50 in `ultra`
	// mode.
	//
	// This field can be elided, and will marshal its zero value as "people".
	ID constant.People `json:"id" default:"people"`
	paramObj
}

func (r SearchParamsIndexPeople) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexPeople
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexPeople) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SearchParamsIndexPeople](
		"mode", "fast", "ultra",
	)
}

// The property ID is required.
type SearchParamsIndexCompanies struct {
	// `fast` returns in about 2 seconds. `ultra` checks every company against each
	// part of your query; it can take up to 20 seconds.
	//
	// Any of "fast", "ultra".
	Mode string `json:"mode,omitzero"`
	// 100 million company profiles. 2 credits per 10 results, or 10 in `ultra` mode.
	//
	// This field can be elided, and will marshal its zero value as "companies".
	ID constant.Companies `json:"id" default:"companies"`
	paramObj
}

func (r SearchParamsIndexCompanies) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsIndexCompanies
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsIndexCompanies) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SearchParamsIndexCompanies](
		"mode", "fast", "ultra",
	)
}

// Return only results not yet claimed by this swarm in the last 24 hours. Requires
// authentication and is unavailable with zero data retention.
//
// The property ID is required.
type SearchParamsSwarm struct {
	// Share this ID across agents in the same organization. Use a new ID for each
	// research run.
	ID string `json:"id" api:"required"`
	paramObj
}

func (r SearchParamsSwarm) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsSwarm
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsSwarm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Time limit for the request. It fails with 408 when time runs out.
//
// The property Milliseconds is required.
type SearchParamsTimeoutOpts struct {
	// Time limit in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// Only `fail` is supported: the request returns 408 at the deadline.
	//
	// Any of "fail".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r SearchParamsTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow SearchParamsTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SearchParamsTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SearchParamsTimeoutOpts](
		"behavior", "fail",
	)
}

// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
// your organization has ZDR.
type SearchParamsZdr string

const (
	SearchParamsZdrEnabled  SearchParamsZdr = "enabled"
	SearchParamsZdrDisabled SearchParamsZdr = "disabled"
)
