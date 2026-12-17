// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/context-dot-dev/context-go-sdk/v2/internal/apijson"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/apiquery"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/requestconfig"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/param"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/respjson"
	"github.com/context-dot-dev/context-go-sdk/v2/shared/constant"
)

// Get a brand's logos, colors, styleguide, company details, and social links, or
// find brands by name or domain.
//
// BrandService contains methods and other services that help with interacting with
// the context.dev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBrandService] method instead.
type BrandService struct {
	options []option.RequestOption
}

// NewBrandService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewBrandService(opts ...option.RequestOption) (r BrandService) {
	r = BrandService{}
	r.options = opts
	return
}

// Look up a brand by domain, company name, work email, stock ticker, page URL, or
// card transaction descriptor. Returns logos, colors, backdrops, description,
// industries, address, stock listing, and social links. A `by_direct_url` lookup
// reads only that page.
//
// Deprecated: Use client.brand.lookup() instead.
func (r *BrandService) Get(ctx context.Context, body BrandGetParams, opts ...option.RequestOption) (res *BrandGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "brand/retrieve"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Look up a brand by domain, company name, work email, stock ticker, page URL, or
// card transaction descriptor. Returns logos, colors, fonts, backdrops,
// description, industries, address, stock listing, and social links, plus the
// website's styleguide: typography, spacing, shadows, and button and card styles.
// A `by_direct_url` lookup reads only that page.
func (r *BrandService) Lookup(ctx context.Context, body BrandLookupParams, opts ...option.RequestOption) (res *BrandLookupResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "brand"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Autocomplete brand names and domains as a user types, with up to 10 brands
// ranked by popularity and a ready-to-use logo URL for each. Filter by country and
// primary language. Pass a returned `domain` to `POST /brand` for the full brand
// profile.
func (r *BrandService) Search(ctx context.Context, query BrandSearchParams, opts ...option.RequestOption) (res *BrandSearchResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "brand/search"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type LogoAsset struct {
	// Colors in the image.
	Colors []LogoAssetColor `json:"colors" api:"required"`
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// Background the image suits. `has_opaque_background` suits both, because the
	// image has its own.
	//
	// Any of "light", "dark", "has_opaque_background".
	Mode LogoAssetMode `json:"mode" api:"required"`
	// `logo` is the wide version, `icon` the square one.
	//
	// Any of "logo", "icon".
	Type LogoAssetType `json:"type" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Colors      respjson.Field
		Height      respjson.Field
		Mode        respjson.Field
		Type        respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LogoAsset) RawJSON() string { return r.JSON.raw }
func (r *LogoAsset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LogoAssetColor struct {
	// Hex color code, such as `#533afd`.
	Hex string `json:"hex" api:"required"`
	// Human-readable color name.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LogoAssetColor) RawJSON() string { return r.JSON.raw }
func (r *LogoAssetColor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Background the image suits. `has_opaque_background` suits both, because the
// image has its own.
type LogoAssetMode string

const (
	LogoAssetModeLight               LogoAssetMode = "light"
	LogoAssetModeDark                LogoAssetMode = "dark"
	LogoAssetModeHasOpaqueBackground LogoAssetMode = "has_opaque_background"
)

// `logo` is the wide version, `icon` the square one.
type LogoAssetType string

const (
	LogoAssetTypeLogo LogoAssetType = "logo"
	LogoAssetTypeIcon LogoAssetType = "icon"
)

type BrandGetResponse struct {
	// The brand's identity, visual assets, and company details.
	Brand BrandGetResponseBrand `json:"brand" api:"required"`
	// Cache status of this response.
	CacheMetadata BrandGetResponseCacheMetadata `json:"cache_metadata" api:"required"`
	// HTTP status code. Always `200` on success.
	Code int64 `json:"code" api:"required"`
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// Always `ok` on success.
	Status string `json:"status" api:"required"`
	// Credits this request used and your remaining balance.
	KeyMetadata BrandGetResponseKeyMetadata `json:"key_metadata"`
	// `true` when the `timeoutOpts` deadline ended processing early. The response
	// holds the data completed so far; unfinished fields are omitted.
	Partial bool `json:"partial"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand         respjson.Field
		CacheMetadata respjson.Field
		Code          respjson.Field
		RequestID     respjson.Field
		Status        respjson.Field
		KeyMetadata   respjson.Field
		Partial       respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponse) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The brand's identity, visual assets, and company details.
type BrandGetResponseBrand struct {
	// Physical address of the brand. Omitted when unknown.
	Address BrandGetResponseBrandAddress `json:"address"`
	// Backdrop images for the brand, such as social profile banners.
	Backdrops []BrandGetResponseBrandBackdrop `json:"backdrops"`
	// Brand colors from the website and logos.
	Colors []BrandGetResponseBrandColor `json:"colors"`
	// Short description of the brand.
	Description string `json:"description"`
	// Domain of the brand.
	Domain string `json:"domain"`
	// Contact email address for the company.
	Email string `json:"email"`
	// Employee headcount. Omitted when unknown.
	Employees BrandGetResponseBrandEmployees `json:"employees"`
	// Industry classification of the brand.
	Industries BrandGetResponseBrandIndustries `json:"industries"`
	// Whether the brand's content is not safe for work (NSFW).
	IsNsfw bool `json:"is_nsfw"`
	// Key pages on the brand's website.
	Links BrandGetResponseBrandLinks `json:"links"`
	// Brand logos, most relevant first. An SVG is listed ahead of a raster logo of the
	// same shape.
	Logos []BrandGetResponseBrandLogo `json:"logos"`
	// Contact phone number for the company.
	Phone string `json:"phone"`
	// Lowercase language name, such as `english`.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	PrimaryLanguage string `json:"primary_language" api:"nullable"`
	// Brand slogan or tagline.
	Slogan string `json:"slogan"`
	// Social media profiles of the brand.
	Socials []BrandGetResponseBrandSocial `json:"socials"`
	// Stock listing. Omitted when the company is not publicly traded.
	Stock BrandGetResponseBrandStock `json:"stock"`
	// Brand name.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address         respjson.Field
		Backdrops       respjson.Field
		Colors          respjson.Field
		Description     respjson.Field
		Domain          respjson.Field
		Email           respjson.Field
		Employees       respjson.Field
		Industries      respjson.Field
		IsNsfw          respjson.Field
		Links           respjson.Field
		Logos           respjson.Field
		Phone           respjson.Field
		PrimaryLanguage respjson.Field
		Slogan          respjson.Field
		Socials         respjson.Field
		Stock           respjson.Field
		Title           respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrand) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Physical address of the brand. Omitted when unknown.
type BrandGetResponseBrandAddress struct {
	// City.
	City string `json:"city"`
	// Country name.
	Country string `json:"country"`
	// Country code, such as `US`.
	CountryCode string `json:"country_code"`
	// Postal or ZIP code.
	PostalCode string `json:"postal_code"`
	// State or province code.
	StateCode string `json:"state_code"`
	// State or province name.
	StateProvince string `json:"state_province"`
	// Street address.
	Street string `json:"street"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City          respjson.Field
		Country       respjson.Field
		CountryCode   respjson.Field
		PostalCode    respjson.Field
		StateCode     respjson.Field
		StateProvince respjson.Field
		Street        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandAddress) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandBackdrop struct {
	// Colors in the backdrop image.
	Colors []BrandGetResponseBrandBackdropColor `json:"colors"`
	// Size of the backdrop image.
	Resolution BrandGetResponseBrandBackdropResolution `json:"resolution"`
	// URL of the backdrop image.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Colors      respjson.Field
		Resolution  respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandBackdrop) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandBackdrop) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandBackdropColor struct {
	// Hex color code, such as `#635BFF`.
	Hex string `json:"hex"`
	// Human-readable color name.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandBackdropColor) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandBackdropColor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Size of the backdrop image.
type BrandGetResponseBrandBackdropResolution struct {
	// Aspect ratio, as width divided by height.
	AspectRatio float64 `json:"aspect_ratio"`
	// Height, in pixels.
	Height int64 `json:"height"`
	// Width, in pixels.
	Width int64 `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AspectRatio respjson.Field
		Height      respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandBackdropResolution) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandBackdropResolution) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandColor struct {
	// Hex color code, such as `#635BFF`.
	Hex string `json:"hex"`
	// Human-readable color name.
	Name string `json:"name"`
	// `site` colors come from the website's own theme (rendered page colors, web app
	// manifest, `theme-color` meta tag); `logo` colors come from logo pixels.
	//
	// Any of "site", "logo".
	Source string `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		Source      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandColor) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandColor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Employee headcount. Omitted when unknown.
type BrandGetResponseBrandEmployees struct {
	// Exact employee count, when known.
	Exact int64 `json:"exact"`
	// Headcount range, such as `11 to 50`.
	//
	// Any of "1 to 10", "11 to 50", "51 to 200", "201 to 500", "501 to 1000", "1001 to
	// 5000", "5001 to 10000", "10001+".
	Range string `json:"range"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exact       respjson.Field
		Range       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandEmployees) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandEmployees) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Industry classification of the brand.
type BrandGetResponseBrandIndustries struct {
	// Industry and subindustry pairs from Context.dev's Easy Industry Classification
	// (EIC).
	Eic []BrandGetResponseBrandIndustriesEic `json:"eic"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Eic         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandIndustries) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandIndustries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandIndustriesEic struct {
	// Top-level industry in the Easy Industry Classification (EIC).
	//
	// Any of "Aerospace & Defense", "Technology", "Finance", "Healthcare", "Retail &
	// E-commerce", "Entertainment", "Education", "Government & Nonprofit", "Industrial
	// & Energy", "Automotive & Transportation", "Lifestyle & Leisure", "Luxury &
	// Fashion", "News & Media", "Sports", "Real Estate & PropTech", "Legal &
	// Compliance", "Telecommunications", "Agriculture & Food", "Professional Services
	// & Agencies", "Chemicals & Materials", "Logistics & Supply Chain", "Hospitality &
	// Tourism", "Construction & Built Environment", "Consumer Packaged Goods (CPG)".
	Industry string `json:"industry" api:"required"`
	// Subindustry in the Easy Industry Classification (EIC).
	//
	// Any of "Defense Systems & Military Hardware", "Aerospace Manufacturing",
	// "Avionics & Navigation Technology", "Subsea & Naval Defense Systems", "Space &
	// Satellite Technology", "Defense IT & Systems Integration", "Software (B2B)",
	// "Software (B2C)", "Cloud Infrastructure & DevOps", "Cybersecurity", "Artificial
	// Intelligence & Machine Learning", "Data Infrastructure & Analytics", "Hardware &
	// Semiconductors", "Fintech Infrastructure", "eCommerce & Marketplace Platforms",
	// "Developer Tools & APIs", "Web3 & Blockchain", "XR & Spatial Computing",
	// "Banking & Lending", "Investment Management & WealthTech", "Insurance &
	// InsurTech", "Payments & Money Movement", "Accounting, Tax & Financial Planning
	// Tools", "Capital Markets & Trading Platforms", "Financial Infrastructure &
	// APIs", "Credit Scoring & Risk Management", "Cryptocurrency & Digital Assets",
	// "BNPL & Alternative Financing", "Healthcare Providers & Services",
	// "Pharmaceuticals & Drug Development", "Medical Devices & Diagnostics",
	// "Biotechnology & Genomics", "Digital Health & Telemedicine", "Health Insurance &
	// Benefits Tech", "Clinical Trials & Research Platforms", "Mental Health &
	// Wellness", "Healthcare IT & EHR Systems", "Consumer Health & Wellness Products",
	// "Online Marketplaces", "Direct-to-Consumer (DTC) Brands", "Retail Tech &
	// Point-of-Sale Systems", "Omnichannel & In-Store Retail", "E-commerce Enablement
	// & Infrastructure", "Subscription & Membership Commerce", "Social Commerce &
	// Influencer Platforms", "Fashion & Apparel Retail", "Food, Beverage & Grocery
	// E-commerce", "Streaming Platforms (Video, Music, Audio)", "Gaming & Interactive
	// Entertainment", "Creator Economy & Influencer Platforms", "Film, TV & Production
	// Studios", "Events, Venues & Live Entertainment", "Virtual Worlds & Metaverse
	// Experiences", "K-12 Education Platforms & Tools", "Higher Education & University
	// Tech", "Online Learning & MOOCs", "Test Prep & Certification", "Corporate
	// Training & Upskilling", "Tutoring & Supplemental Learning", "Education
	// Management Systems (LMS/SIS)", "Language Learning", "Creator-Led & Cohort-Based
	// Courses", "Special Education & Accessibility Tools", "Government Technology &
	// Digital Services", "Civic Engagement & Policy Platforms", "International
	// Development & Humanitarian Aid", "Philanthropy & Grantmaking", "Nonprofit
	// Operations & Fundraising Tools", "Public Health & Social Services", "Education &
	// Youth Development Programs", "Environmental & Climate Action Organizations",
	// "Legal Aid & Social Justice Advocacy", "Municipal & Infrastructure Services",
	// "Manufacturing & Industrial Automation", "Energy Production (Oil, Gas,
	// Nuclear)", "Renewable Energy & Cleantech", "Utilities & Grid Infrastructure",
	// "Industrial IoT & Monitoring Systems", "Construction & Heavy Equipment", "Mining
	// & Natural Resources", "Environmental Engineering & Sustainability", "Energy
	// Storage & Battery Technology", "Automotive OEMs & Vehicle Manufacturing",
	// "Electric Vehicles (EVs) & Charging Infrastructure", "Mobility-as-a-Service
	// (MaaS)", "Fleet Management", "Public Transit & Urban Mobility", "Autonomous
	// Vehicles & ADAS", "Aftermarket Parts & Services", "Telematics & Vehicle
	// Connectivity", "Aviation & Aerospace Transport", "Maritime Shipping", "Fitness &
	// Wellness", "Beauty & Personal Care", "Home & Living", "Dating & Relationships",
	// "Hobbies, Crafts & DIY", "Outdoor & Recreational Gear", "Events, Experiences &
	// Ticketing Platforms", "Designer & Luxury Apparel", "Accessories, Jewelry &
	// Watches", "Footwear & Leather Goods", "Beauty, Fragrance & Skincare", "Fashion
	// Marketplaces & Retail Platforms", "Sustainable & Ethical Fashion", "Resale,
	// Vintage & Circular Fashion", "Fashion Tech & Virtual Try-Ons", "Streetwear &
	// Emerging Luxury", "Couture & Made-to-Measure", "News Publishing & Journalism",
	// "Advertising, Adtech & Media Buying", "Digital Media & Content Platforms",
	// "Broadcasting (TV & Radio)", "Podcasting & Audio Media", "News Aggregators &
	// Curation Tools", "Independent & Creator-Led Media", "Newsletters &
	// Substack-Style Platforms", "Political & Investigative Media", "Trade & Niche
	// Publications", "Media Monitoring & Analytics", "Professional Teams & Leagues",
	// "Sports Media & Broadcasting", "Sports Betting & Fantasy Sports", "Fitness &
	// Athletic Training Platforms", "Sportswear & Equipment", "Esports & Competitive
	// Gaming", "Sports Venues & Event Management", "Athlete Management & Talent
	// Agencies", "Sports Tech & Performance Analytics", "Youth, Amateur & Collegiate
	// Sports", "Real Estate Marketplaces", "Property Management Software", "Rental
	// Platforms", "Mortgage & Lending Tech", "Real Estate Investment Platforms", "Law
	// Firms & Legal Services", "Legal Tech & Automation", "Regulatory Compliance",
	// "E-Discovery & Litigation Tools", "Contract Management", "Governance, Risk &
	// Compliance (GRC)", "IP & Trademark Management", "Legal Research & Intelligence",
	// "Compliance Training & Certification", "Whistleblower & Ethics Reporting",
	// "Mobile & Wireless Networks (3G/4G/5G)", "Broadband & Fiber Internet",
	// "Satellite & Space-Based Communications", "Network Equipment & Infrastructure",
	// "Telecom Billing & OSS/BSS Systems", "VoIP & Unified Communications", "Internet
	// Service Providers (ISPs)", "Edge Computing & Network Virtualization", "IoT
	// Connectivity Platforms", "Precision Agriculture & AgTech", "Crop & Livestock
	// Production", "Food & Beverage Manufacturing & Processing", "Food Distribution",
	// "Restaurants & Food Service", "Agricultural Inputs & Equipment", "Sustainable &
	// Regenerative Agriculture", "Seafood & Aquaculture", "Management Consulting",
	// "Marketing & Advertising Agencies", "Design, Branding & Creative Studios", "IT
	// Services & Managed Services", "Staffing, Recruiting & Talent", "Accounting & Tax
	// Firms", "Public Relations & Communications", "Business Process Outsourcing
	// (BPO)", "Professional Training & Coaching", "Specialty Chemicals", "Commodity &
	// Petrochemicals", "Polymers, Plastics & Rubber", "Coatings, Adhesives &
	// Sealants", "Industrial Gases", "Advanced Materials & Composites", "Battery
	// Materials & Energy Storage", "Electronic Materials & Semiconductor Chemicals",
	// "Agrochemicals & Fertilizers", "Freight & Transportation Tech", "Last-Mile
	// Delivery", "Warehouse Automation", "Supply Chain Visibility Platforms",
	// "Logistics Marketplaces", "Shipping & Freight Forwarding", "Cold Chain
	// Logistics", "Reverse Logistics & Returns", "Cross-Border Trade Tech",
	// "Transportation Management Systems (TMS)", "Hotels & Accommodation", "Vacation
	// Rentals & Short-Term Stays", "Restaurant Tech & Management", "Travel Booking
	// Platforms", "Tourism Experiences & Activities", "Cruise Lines & Marine Tourism",
	// "Hospitality Management Systems", "Event & Venue Management", "Corporate Travel
	// Management", "Travel Insurance & Protection", "Construction Management
	// Software", "BIM/CAD & Design Tools", "Construction Marketplaces", "Equipment
	// Rental & Management", "Building Materials & Procurement", "Construction
	// Workforce Management", "Project Estimation & Bidding", "Modular & Prefab
	// Construction", "Construction Safety & Compliance", "Smart Building Technology",
	// "Food & Beverage CPG", "Home & Personal Care CPG", "CPG Analytics & Insights",
	// "Direct-to-Consumer CPG Brands", "CPG Supply Chain & Distribution", "Private
	// Label Manufacturing", "CPG Retail Intelligence", "Sustainable CPG & Packaging",
	// "Beauty & Cosmetics CPG", "Health & Wellness CPG".
	Subindustry string `json:"subindustry" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Industry    respjson.Field
		Subindustry respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandIndustriesEic) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandIndustriesEic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Key pages on the brand's website.
type BrandGetResponseBrandLinks struct {
	// URL of the blog or newsroom. `null` when not found.
	Blog string `json:"blog" api:"nullable"`
	// URL of the careers page. `null` when not found.
	Careers string `json:"careers" api:"nullable"`
	// URL of the contact page. `null` when not found.
	Contact string `json:"contact" api:"nullable"`
	// URL of the pricing page. `null` when not found.
	Pricing string `json:"pricing" api:"nullable"`
	// URL of the privacy policy. `null` when not found.
	Privacy string `json:"privacy" api:"nullable"`
	// URL of the terms of service. `null` when not found.
	Terms string `json:"terms" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blog        respjson.Field
		Careers     respjson.Field
		Contact     respjson.Field
		Pricing     respjson.Field
		Privacy     respjson.Field
		Terms       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandLinks) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandLinks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandLogo struct {
	// Colors in the logo.
	Colors []BrandGetResponseBrandLogoColor `json:"colors"`
	// `light` works best in light mode, `dark` works best in dark mode, and
	// `has_opaque_background` works in either because the image has its own
	// background.
	//
	// Any of "light", "dark", "has_opaque_background".
	Mode string `json:"mode"`
	// Size of the logo image.
	Resolution BrandGetResponseBrandLogoResolution `json:"resolution"`
	// Whether the image is an `icon` or a full `logo`, based on its dimensions.
	//
	// Any of "icon", "logo".
	Type string `json:"type"`
	// URL of the hosted logo image.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Colors      respjson.Field
		Mode        respjson.Field
		Resolution  respjson.Field
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandLogo) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandLogo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandLogoColor struct {
	// Hex color code, such as `#635BFF`.
	Hex string `json:"hex"`
	// Human-readable color name.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandLogoColor) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandLogoColor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Size of the logo image.
type BrandGetResponseBrandLogoResolution struct {
	// Aspect ratio, as width divided by height.
	AspectRatio float64 `json:"aspect_ratio"`
	// Height, in pixels.
	Height int64 `json:"height"`
	// Width, in pixels.
	Width int64 `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AspectRatio respjson.Field
		Height      respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandLogoResolution) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandLogoResolution) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetResponseBrandSocial struct {
	// Social platform.
	//
	// Any of "x", "facebook", "instagram", "linkedin", "youtube", "pinterest",
	// "tiktok", "dribbble", "github", "behance", "snapchat", "whatsapp", "telegram",
	// "line", "discord", "twitch", "vimeo", "imdb", "tumblr", "flickr", "giphy",
	// "medium", "spotify", "soundcloud", "tripadvisor", "yelp", "producthunt",
	// "reddit", "crunchbase", "appstore", "playstore".
	Type string `json:"type"`
	// URL of the brand's profile on that platform.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandSocial) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandSocial) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Stock listing. Omitted when the company is not publicly traded.
type BrandGetResponseBrandStock struct {
	// Exchange the stock trades on.
	Exchange string `json:"exchange"`
	// Stock ticker symbol.
	Ticker string `json:"ticker"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exchange    respjson.Field
		Ticker      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseBrandStock) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseBrandStock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cache status of this response.
type BrandGetResponseCacheMetadata struct {
	// Age of the cached data, in milliseconds. `0` for `miss` and `zdr`.
	AgeMs int64 `json:"age_ms" api:"required"`
	// `hit` when served from cache, `miss` when fetched fresh, `zdr` when zero data
	// retention bypassed the cache.
	//
	// Any of "hit", "miss", "zdr".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AgeMs       respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseCacheMetadata) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseCacheMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type BrandGetResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandGetResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *BrandGetResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponse struct {
	// The brand's identity, visual assets, website styles, and company details. Every
	// field is always present: unknown values are `null` and empty lists are `[]`.
	Brand BrandLookupResponseBrand `json:"brand" api:"required"`
	// Cache status of this response.
	CacheMetadata BrandLookupResponseCacheMetadata `json:"cache_metadata" api:"required"`
	// `true` when the `timeoutOpts` deadline ended processing early. Unfinished fields
	// are `null` or empty.
	Partial bool `json:"partial" api:"required"`
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// Credits this request used and your remaining balance.
	KeyMetadata BrandLookupResponseKeyMetadata `json:"key_metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand         respjson.Field
		CacheMetadata respjson.Field
		Partial       respjson.Field
		RequestID     respjson.Field
		KeyMetadata   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponse) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The brand's identity, visual assets, website styles, and company details. Every
// field is always present: unknown values are `null` and empty lists are `[]`.
type BrandLookupResponseBrand struct {
	// Physical address of the brand.
	Address BrandLookupResponseBrandAddress `json:"address" api:"required"`
	// Backdrop images, such as social profile banners.
	Backdrops []BrandLookupResponseBrandBackdrop `json:"backdrops" api:"required"`
	// Brand colors.
	Colors BrandLookupResponseBrandColors `json:"colors" api:"required"`
	// Short description of the brand.
	Description string `json:"description" api:"required"`
	// Domain of the brand.
	Domain string `json:"domain" api:"required"`
	// Contact email address.
	Email string `json:"email" api:"required"`
	// Employee headcount.
	Employees BrandLookupResponseBrandEmployees `json:"employees" api:"required"`
	// Icon browsers show in the tab of the brand's website. `null` when the website
	// has none of its own.
	Favicon BrandLookupResponseBrandFavicon `json:"favicon" api:"required"`
	// Fonts the website uses.
	Fonts []BrandLookupResponseBrandFont `json:"fonts" api:"required"`
	// Best square icon for each background.
	Icon BrandLookupResponseBrandIcon `json:"icon" api:"required"`
	// Industries the brand operates in.
	Industries []BrandLookupResponseBrandIndustry `json:"industries" api:"required"`
	// Whether the content is not safe for work (NSFW).
	IsNsfw bool `json:"is_nsfw" api:"required"`
	// Language code of the brand's website, such as `en`.
	Language string `json:"language" api:"required"`
	// Key pages on the brand's website.
	Links BrandLookupResponseBrandLinks `json:"links" api:"required"`
	// Best wide logo for each background.
	Logo BrandLookupResponseBrandLogo `json:"logo" api:"required"`
	// Every logo and icon found, best first.
	Logos []LogoAsset `json:"logos" api:"required"`
	// Brand name.
	Name string `json:"name" api:"required"`
	// Contact phone number.
	Phone string `json:"phone" api:"required"`
	// Brand slogan or tagline.
	Slogan string `json:"slogan" api:"required"`
	// Social profile URLs by platform. Only platforms the brand is on are present.
	Socials BrandLookupResponseBrandSocials `json:"socials" api:"required"`
	// Stock listing. `null` when the company is not publicly traded.
	Stock BrandLookupResponseBrandStock `json:"stock" api:"required"`
	// Styles measured on the website. A style the website does not use is `null`, and
	// so is the whole styleguide when the website could not be read.
	Styleguide BrandLookupResponseBrandStyleguide `json:"styleguide" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Backdrops   respjson.Field
		Colors      respjson.Field
		Description respjson.Field
		Domain      respjson.Field
		Email       respjson.Field
		Employees   respjson.Field
		Favicon     respjson.Field
		Fonts       respjson.Field
		Icon        respjson.Field
		Industries  respjson.Field
		IsNsfw      respjson.Field
		Language    respjson.Field
		Links       respjson.Field
		Logo        respjson.Field
		Logos       respjson.Field
		Name        respjson.Field
		Phone       respjson.Field
		Slogan      respjson.Field
		Socials     respjson.Field
		Stock       respjson.Field
		Styleguide  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrand) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Physical address of the brand.
type BrandLookupResponseBrandAddress struct {
	// City.
	City string `json:"city" api:"required"`
	// Country name.
	Country string `json:"country" api:"required"`
	// ISO 3166-1 alpha-2 country code, such as `US`.
	CountryCode string `json:"country_code" api:"required"`
	// Postal code.
	PostalCode string `json:"postal_code" api:"required"`
	// State or region.
	Region string `json:"region" api:"required"`
	// State or region code, such as `CA`.
	RegionCode string `json:"region_code" api:"required"`
	// Street address.
	StreetAddress string `json:"street_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City          respjson.Field
		Country       respjson.Field
		CountryCode   respjson.Field
		PostalCode    respjson.Field
		Region        respjson.Field
		RegionCode    respjson.Field
		StreetAddress respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandAddress) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandBackdrop struct {
	// Colors in the image.
	Colors []BrandLookupResponseBrandBackdropColor `json:"colors" api:"required"`
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Colors      respjson.Field
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandBackdrop) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandBackdrop) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandBackdropColor struct {
	// Hex color code, such as `#533afd`.
	Hex string `json:"hex" api:"required"`
	// Human-readable color name.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandBackdropColor) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandBackdropColor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Brand colors.
type BrandLookupResponseBrandColors struct {
	// Background color of the brand's website, in hex.
	Background string `json:"background" api:"required"`
	// Every brand color found.
	Palette []BrandLookupResponseBrandColorsPalette `json:"palette" api:"required"`
	// Main brand color, in hex.
	Primary string `json:"primary" api:"required"`
	// Text color of the brand's website, in hex.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Background  respjson.Field
		Palette     respjson.Field
		Primary     respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandColors) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandColors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandColorsPalette struct {
	// Hex color code, such as `#533afd`.
	Hex string `json:"hex" api:"required"`
	// Human-readable color name.
	Name string `json:"name" api:"required"`
	// Whether the color comes from the website or from a logo.
	//
	// Any of "site", "logo".
	Source string `json:"source" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hex         respjson.Field
		Name        respjson.Field
		Source      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandColorsPalette) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandColorsPalette) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Employee headcount.
type BrandLookupResponseBrandEmployees struct {
	// Exact employee count.
	Count int64 `json:"count" api:"required"`
	// Upper bound of the headcount range. `null` for open-ended ranges.
	Max int64 `json:"max" api:"required"`
	// Lower bound of the headcount range.
	Min int64 `json:"min" api:"required"`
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
func (r BrandLookupResponseBrandEmployees) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandEmployees) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Icon browsers show in the tab of the brand's website. `null` when the website
// has none of its own.
type BrandLookupResponseBrandFavicon struct {
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandFavicon) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandFavicon) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandFont struct {
	// Font files, ready for `@font-face`.
	Faces []BrandLookupResponseBrandFontFace `json:"faces" api:"required"`
	// Font family name, as it appears in `font_family`.
	Family string `json:"family" api:"required"`
	// `google` for Google Fonts, `custom` for any other font file. `null` when the
	// font has no file, such as a system font.
	//
	// Any of "google", "custom".
	Source string `json:"source" api:"required"`
	// Where the website uses the font.
	//
	// Any of "h1", "h2", "h3", "h4", "p", "button".
	UsedFor []string `json:"used_for" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Faces       respjson.Field
		Family      respjson.Field
		Source      respjson.Field
		UsedFor     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandFont) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandFont) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandFontFace struct {
	// CSS `font-style`, such as `normal` or `italic`.
	Style string `json:"style" api:"required"`
	// CSS `unicode-range`, when the file covers only some characters.
	UnicodeRange string `json:"unicode_range" api:"required"`
	// URL of the font file, or an inline data URL.
	URL string `json:"url" api:"required"`
	// CSS `font-weight`. A variable font has a range, such as `300 500`.
	Weight string `json:"weight" api:"required"`
	// CSS `font-stretch`, when the font sets one.
	Width string `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Style        respjson.Field
		UnicodeRange respjson.Field
		URL          respjson.Field
		Weight       respjson.Field
		Width        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandFontFace) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandFontFace) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Best square icon for each background.
type BrandLookupResponseBrandIcon struct {
	// Image to place on a dark background.
	Dark BrandLookupResponseBrandIconDark `json:"dark" api:"required"`
	// Image to place on a light background.
	Light BrandLookupResponseBrandIconLight `json:"light" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Dark        respjson.Field
		Light       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandIcon) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandIcon) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image to place on a dark background.
type BrandLookupResponseBrandIconDark struct {
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandIconDark) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandIconDark) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image to place on a light background.
type BrandLookupResponseBrandIconLight struct {
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandIconLight) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandIconLight) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandIndustry struct {
	// Top-level industry in the Easy Industry Classification (EIC).
	//
	// Any of "Aerospace & Defense", "Technology", "Finance", "Healthcare", "Retail &
	// E-commerce", "Entertainment", "Education", "Government & Nonprofit", "Industrial
	// & Energy", "Automotive & Transportation", "Lifestyle & Leisure", "Luxury &
	// Fashion", "News & Media", "Sports", "Real Estate & PropTech", "Legal &
	// Compliance", "Telecommunications", "Agriculture & Food", "Professional Services
	// & Agencies", "Chemicals & Materials", "Logistics & Supply Chain", "Hospitality &
	// Tourism", "Construction & Built Environment", "Consumer Packaged Goods (CPG)".
	Industry string `json:"industry" api:"required"`
	// Subindustry in the Easy Industry Classification (EIC).
	//
	// Any of "Defense Systems & Military Hardware", "Aerospace Manufacturing",
	// "Avionics & Navigation Technology", "Subsea & Naval Defense Systems", "Space &
	// Satellite Technology", "Defense IT & Systems Integration", "Software (B2B)",
	// "Software (B2C)", "Cloud Infrastructure & DevOps", "Cybersecurity", "Artificial
	// Intelligence & Machine Learning", "Data Infrastructure & Analytics", "Hardware &
	// Semiconductors", "Fintech Infrastructure", "eCommerce & Marketplace Platforms",
	// "Developer Tools & APIs", "Web3 & Blockchain", "XR & Spatial Computing",
	// "Banking & Lending", "Investment Management & WealthTech", "Insurance &
	// InsurTech", "Payments & Money Movement", "Accounting, Tax & Financial Planning
	// Tools", "Capital Markets & Trading Platforms", "Financial Infrastructure &
	// APIs", "Credit Scoring & Risk Management", "Cryptocurrency & Digital Assets",
	// "BNPL & Alternative Financing", "Healthcare Providers & Services",
	// "Pharmaceuticals & Drug Development", "Medical Devices & Diagnostics",
	// "Biotechnology & Genomics", "Digital Health & Telemedicine", "Health Insurance &
	// Benefits Tech", "Clinical Trials & Research Platforms", "Mental Health &
	// Wellness", "Healthcare IT & EHR Systems", "Consumer Health & Wellness Products",
	// "Online Marketplaces", "Direct-to-Consumer (DTC) Brands", "Retail Tech &
	// Point-of-Sale Systems", "Omnichannel & In-Store Retail", "E-commerce Enablement
	// & Infrastructure", "Subscription & Membership Commerce", "Social Commerce &
	// Influencer Platforms", "Fashion & Apparel Retail", "Food, Beverage & Grocery
	// E-commerce", "Streaming Platforms (Video, Music, Audio)", "Gaming & Interactive
	// Entertainment", "Creator Economy & Influencer Platforms", "Film, TV & Production
	// Studios", "Events, Venues & Live Entertainment", "Virtual Worlds & Metaverse
	// Experiences", "K-12 Education Platforms & Tools", "Higher Education & University
	// Tech", "Online Learning & MOOCs", "Test Prep & Certification", "Corporate
	// Training & Upskilling", "Tutoring & Supplemental Learning", "Education
	// Management Systems (LMS/SIS)", "Language Learning", "Creator-Led & Cohort-Based
	// Courses", "Special Education & Accessibility Tools", "Government Technology &
	// Digital Services", "Civic Engagement & Policy Platforms", "International
	// Development & Humanitarian Aid", "Philanthropy & Grantmaking", "Nonprofit
	// Operations & Fundraising Tools", "Public Health & Social Services", "Education &
	// Youth Development Programs", "Environmental & Climate Action Organizations",
	// "Legal Aid & Social Justice Advocacy", "Municipal & Infrastructure Services",
	// "Manufacturing & Industrial Automation", "Energy Production (Oil, Gas,
	// Nuclear)", "Renewable Energy & Cleantech", "Utilities & Grid Infrastructure",
	// "Industrial IoT & Monitoring Systems", "Construction & Heavy Equipment", "Mining
	// & Natural Resources", "Environmental Engineering & Sustainability", "Energy
	// Storage & Battery Technology", "Automotive OEMs & Vehicle Manufacturing",
	// "Electric Vehicles (EVs) & Charging Infrastructure", "Mobility-as-a-Service
	// (MaaS)", "Fleet Management", "Public Transit & Urban Mobility", "Autonomous
	// Vehicles & ADAS", "Aftermarket Parts & Services", "Telematics & Vehicle
	// Connectivity", "Aviation & Aerospace Transport", "Maritime Shipping", "Fitness &
	// Wellness", "Beauty & Personal Care", "Home & Living", "Dating & Relationships",
	// "Hobbies, Crafts & DIY", "Outdoor & Recreational Gear", "Events, Experiences &
	// Ticketing Platforms", "Designer & Luxury Apparel", "Accessories, Jewelry &
	// Watches", "Footwear & Leather Goods", "Beauty, Fragrance & Skincare", "Fashion
	// Marketplaces & Retail Platforms", "Sustainable & Ethical Fashion", "Resale,
	// Vintage & Circular Fashion", "Fashion Tech & Virtual Try-Ons", "Streetwear &
	// Emerging Luxury", "Couture & Made-to-Measure", "News Publishing & Journalism",
	// "Advertising, Adtech & Media Buying", "Digital Media & Content Platforms",
	// "Broadcasting (TV & Radio)", "Podcasting & Audio Media", "News Aggregators &
	// Curation Tools", "Independent & Creator-Led Media", "Newsletters &
	// Substack-Style Platforms", "Political & Investigative Media", "Trade & Niche
	// Publications", "Media Monitoring & Analytics", "Professional Teams & Leagues",
	// "Sports Media & Broadcasting", "Sports Betting & Fantasy Sports", "Fitness &
	// Athletic Training Platforms", "Sportswear & Equipment", "Esports & Competitive
	// Gaming", "Sports Venues & Event Management", "Athlete Management & Talent
	// Agencies", "Sports Tech & Performance Analytics", "Youth, Amateur & Collegiate
	// Sports", "Real Estate Marketplaces", "Property Management Software", "Rental
	// Platforms", "Mortgage & Lending Tech", "Real Estate Investment Platforms", "Law
	// Firms & Legal Services", "Legal Tech & Automation", "Regulatory Compliance",
	// "E-Discovery & Litigation Tools", "Contract Management", "Governance, Risk &
	// Compliance (GRC)", "IP & Trademark Management", "Legal Research & Intelligence",
	// "Compliance Training & Certification", "Whistleblower & Ethics Reporting",
	// "Mobile & Wireless Networks (3G/4G/5G)", "Broadband & Fiber Internet",
	// "Satellite & Space-Based Communications", "Network Equipment & Infrastructure",
	// "Telecom Billing & OSS/BSS Systems", "VoIP & Unified Communications", "Internet
	// Service Providers (ISPs)", "Edge Computing & Network Virtualization", "IoT
	// Connectivity Platforms", "Precision Agriculture & AgTech", "Crop & Livestock
	// Production", "Food & Beverage Manufacturing & Processing", "Food Distribution",
	// "Restaurants & Food Service", "Agricultural Inputs & Equipment", "Sustainable &
	// Regenerative Agriculture", "Seafood & Aquaculture", "Management Consulting",
	// "Marketing & Advertising Agencies", "Design, Branding & Creative Studios", "IT
	// Services & Managed Services", "Staffing, Recruiting & Talent", "Accounting & Tax
	// Firms", "Public Relations & Communications", "Business Process Outsourcing
	// (BPO)", "Professional Training & Coaching", "Specialty Chemicals", "Commodity &
	// Petrochemicals", "Polymers, Plastics & Rubber", "Coatings, Adhesives &
	// Sealants", "Industrial Gases", "Advanced Materials & Composites", "Battery
	// Materials & Energy Storage", "Electronic Materials & Semiconductor Chemicals",
	// "Agrochemicals & Fertilizers", "Freight & Transportation Tech", "Last-Mile
	// Delivery", "Warehouse Automation", "Supply Chain Visibility Platforms",
	// "Logistics Marketplaces", "Shipping & Freight Forwarding", "Cold Chain
	// Logistics", "Reverse Logistics & Returns", "Cross-Border Trade Tech",
	// "Transportation Management Systems (TMS)", "Hotels & Accommodation", "Vacation
	// Rentals & Short-Term Stays", "Restaurant Tech & Management", "Travel Booking
	// Platforms", "Tourism Experiences & Activities", "Cruise Lines & Marine Tourism",
	// "Hospitality Management Systems", "Event & Venue Management", "Corporate Travel
	// Management", "Travel Insurance & Protection", "Construction Management
	// Software", "BIM/CAD & Design Tools", "Construction Marketplaces", "Equipment
	// Rental & Management", "Building Materials & Procurement", "Construction
	// Workforce Management", "Project Estimation & Bidding", "Modular & Prefab
	// Construction", "Construction Safety & Compliance", "Smart Building Technology",
	// "Food & Beverage CPG", "Home & Personal Care CPG", "CPG Analytics & Insights",
	// "Direct-to-Consumer CPG Brands", "CPG Supply Chain & Distribution", "Private
	// Label Manufacturing", "CPG Retail Intelligence", "Sustainable CPG & Packaging",
	// "Beauty & Cosmetics CPG", "Health & Wellness CPG".
	Subindustry string `json:"subindustry" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Industry    respjson.Field
		Subindustry respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandIndustry) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandIndustry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Key pages on the brand's website.
type BrandLookupResponseBrandLinks struct {
	// URL of the blog or newsroom.
	Blog string `json:"blog" api:"required"`
	// URL of the careers page.
	Careers string `json:"careers" api:"required"`
	// URL of the contact page.
	Contact string `json:"contact" api:"required"`
	// URL of the pricing page.
	Pricing string `json:"pricing" api:"required"`
	// URL of the privacy policy.
	Privacy string `json:"privacy" api:"required"`
	// URL of the terms of service.
	Terms string `json:"terms" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blog        respjson.Field
		Careers     respjson.Field
		Contact     respjson.Field
		Pricing     respjson.Field
		Privacy     respjson.Field
		Terms       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandLinks) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandLinks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Best wide logo for each background.
type BrandLookupResponseBrandLogo struct {
	// Image to place on a dark background.
	Dark BrandLookupResponseBrandLogoDark `json:"dark" api:"required"`
	// Image to place on a light background.
	Light BrandLookupResponseBrandLogoLight `json:"light" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Dark        respjson.Field
		Light       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandLogo) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandLogo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image to place on a dark background.
type BrandLookupResponseBrandLogoDark struct {
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandLogoDark) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandLogoDark) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image to place on a light background.
type BrandLookupResponseBrandLogoLight struct {
	// Height, in pixels.
	Height int64 `json:"height" api:"required"`
	// URL of the hosted image.
	URL string `json:"url" api:"required"`
	// Width, in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandLogoLight) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandLogoLight) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Social profile URLs by platform. Only platforms the brand is on are present.
type BrandLookupResponseBrandSocials struct {
	Appstore    string `json:"appstore"`
	Behance     string `json:"behance"`
	Crunchbase  string `json:"crunchbase"`
	Discord     string `json:"discord"`
	Dribbble    string `json:"dribbble"`
	Facebook    string `json:"facebook"`
	Flickr      string `json:"flickr"`
	Giphy       string `json:"giphy"`
	GitHub      string `json:"github"`
	Imdb        string `json:"imdb"`
	Instagram   string `json:"instagram"`
	Line        string `json:"line"`
	Linkedin    string `json:"linkedin"`
	Medium      string `json:"medium"`
	Pinterest   string `json:"pinterest"`
	Playstore   string `json:"playstore"`
	Producthunt string `json:"producthunt"`
	Reddit      string `json:"reddit"`
	Snapchat    string `json:"snapchat"`
	Soundcloud  string `json:"soundcloud"`
	Spotify     string `json:"spotify"`
	Telegram    string `json:"telegram"`
	Tiktok      string `json:"tiktok"`
	Tripadvisor string `json:"tripadvisor"`
	Tumblr      string `json:"tumblr"`
	Twitch      string `json:"twitch"`
	Vimeo       string `json:"vimeo"`
	Whatsapp    string `json:"whatsapp"`
	X           string `json:"x"`
	Yelp        string `json:"yelp"`
	Youtube     string `json:"youtube"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Appstore    respjson.Field
		Behance     respjson.Field
		Crunchbase  respjson.Field
		Discord     respjson.Field
		Dribbble    respjson.Field
		Facebook    respjson.Field
		Flickr      respjson.Field
		Giphy       respjson.Field
		GitHub      respjson.Field
		Imdb        respjson.Field
		Instagram   respjson.Field
		Line        respjson.Field
		Linkedin    respjson.Field
		Medium      respjson.Field
		Pinterest   respjson.Field
		Playstore   respjson.Field
		Producthunt respjson.Field
		Reddit      respjson.Field
		Snapchat    respjson.Field
		Soundcloud  respjson.Field
		Spotify     respjson.Field
		Telegram    respjson.Field
		Tiktok      respjson.Field
		Tripadvisor respjson.Field
		Tumblr      respjson.Field
		Twitch      respjson.Field
		Vimeo       respjson.Field
		Whatsapp    respjson.Field
		X           respjson.Field
		Yelp        respjson.Field
		Youtube     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandSocials) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandSocials) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Stock listing. `null` when the company is not publicly traded.
type BrandLookupResponseBrandStock struct {
	// Exchange the stock trades on.
	Exchange string `json:"exchange" api:"required"`
	// Stock ticker symbol.
	Ticker string `json:"ticker" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exchange    respjson.Field
		Ticker      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStock) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Styles measured on the website. A style the website does not use is `null`, and
// so is the whole styleguide when the website could not be read.
type BrandLookupResponseBrandStyleguide struct {
	// Component styles.
	Components BrandLookupResponseBrandStyleguideComponents `json:"components" api:"required"`
	// Whether the website is mainly light or dark.
	//
	// Any of "light", "dark".
	Mode string `json:"mode" api:"required"`
	// Box shadow scale, plus the inset shadow.
	Shadows BrandLookupResponseBrandStyleguideShadows `json:"shadows" api:"required"`
	// Spacing scale.
	Spacing BrandLookupResponseBrandStyleguideSpacing `json:"spacing" api:"required"`
	// Heading and paragraph styles.
	Typography BrandLookupResponseBrandStyleguideTypography `json:"typography" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Components  respjson.Field
		Mode        respjson.Field
		Shadows     respjson.Field
		Spacing     respjson.Field
		Typography  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguide) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguide) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Component styles.
type BrandLookupResponseBrandStyleguideComponents struct {
	// Button and text link styles.
	Button BrandLookupResponseBrandStyleguideComponentsButton `json:"button" api:"required"`
	// Card style.
	Card BrandLookupResponseBrandStyleguideComponentsCard `json:"card" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Button      respjson.Field
		Card        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponents) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideComponents) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Button and text link styles.
type BrandLookupResponseBrandStyleguideComponentsButton struct {
	Link      BrandLookupResponseBrandStyleguideComponentsButtonLink      `json:"link" api:"required"`
	Primary   BrandLookupResponseBrandStyleguideComponentsButtonPrimary   `json:"primary" api:"required"`
	Secondary BrandLookupResponseBrandStyleguideComponentsButtonSecondary `json:"secondary" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Link        respjson.Field
		Primary     respjson.Field
		Secondary   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponentsButton) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideComponentsButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideComponentsButtonLink struct {
	BackgroundColor string `json:"background_color" api:"required"`
	BorderColor     string `json:"border_color" api:"required"`
	BorderRadius    string `json:"border_radius" api:"required"`
	BorderStyle     string `json:"border_style" api:"required"`
	BorderWidth     string `json:"border_width" api:"required"`
	BoxShadow       string `json:"box_shadow" api:"required"`
	// Text color.
	Color string `json:"color" api:"required"`
	// Ready-to-use CSS declarations for this style.
	Css string `json:"css" api:"required"`
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily     string  `json:"font_family" api:"required"`
	FontSize       string  `json:"font_size" api:"required"`
	FontWeight     float64 `json:"font_weight" api:"required"`
	MinHeight      string  `json:"min_height" api:"required"`
	MinWidth       string  `json:"min_width" api:"required"`
	Padding        string  `json:"padding" api:"required"`
	TextDecoration string  `json:"text_decoration" api:"required"`
	// Underline color, when it differs from the text color.
	TextDecorationColor string `json:"text_decoration_color" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BackgroundColor     respjson.Field
		BorderColor         respjson.Field
		BorderRadius        respjson.Field
		BorderStyle         respjson.Field
		BorderWidth         respjson.Field
		BoxShadow           respjson.Field
		Color               respjson.Field
		Css                 respjson.Field
		FontFallbacks       respjson.Field
		FontFamily          respjson.Field
		FontSize            respjson.Field
		FontWeight          respjson.Field
		MinHeight           respjson.Field
		MinWidth            respjson.Field
		Padding             respjson.Field
		TextDecoration      respjson.Field
		TextDecorationColor respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponentsButtonLink) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideComponentsButtonLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideComponentsButtonPrimary struct {
	BackgroundColor string `json:"background_color" api:"required"`
	BorderColor     string `json:"border_color" api:"required"`
	BorderRadius    string `json:"border_radius" api:"required"`
	BorderStyle     string `json:"border_style" api:"required"`
	BorderWidth     string `json:"border_width" api:"required"`
	BoxShadow       string `json:"box_shadow" api:"required"`
	// Text color.
	Color string `json:"color" api:"required"`
	// Ready-to-use CSS declarations for this style.
	Css string `json:"css" api:"required"`
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily     string  `json:"font_family" api:"required"`
	FontSize       string  `json:"font_size" api:"required"`
	FontWeight     float64 `json:"font_weight" api:"required"`
	MinHeight      string  `json:"min_height" api:"required"`
	MinWidth       string  `json:"min_width" api:"required"`
	Padding        string  `json:"padding" api:"required"`
	TextDecoration string  `json:"text_decoration" api:"required"`
	// Underline color, when it differs from the text color.
	TextDecorationColor string `json:"text_decoration_color" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BackgroundColor     respjson.Field
		BorderColor         respjson.Field
		BorderRadius        respjson.Field
		BorderStyle         respjson.Field
		BorderWidth         respjson.Field
		BoxShadow           respjson.Field
		Color               respjson.Field
		Css                 respjson.Field
		FontFallbacks       respjson.Field
		FontFamily          respjson.Field
		FontSize            respjson.Field
		FontWeight          respjson.Field
		MinHeight           respjson.Field
		MinWidth            respjson.Field
		Padding             respjson.Field
		TextDecoration      respjson.Field
		TextDecorationColor respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponentsButtonPrimary) RawJSON() string {
	return r.JSON.raw
}
func (r *BrandLookupResponseBrandStyleguideComponentsButtonPrimary) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideComponentsButtonSecondary struct {
	BackgroundColor string `json:"background_color" api:"required"`
	BorderColor     string `json:"border_color" api:"required"`
	BorderRadius    string `json:"border_radius" api:"required"`
	BorderStyle     string `json:"border_style" api:"required"`
	BorderWidth     string `json:"border_width" api:"required"`
	BoxShadow       string `json:"box_shadow" api:"required"`
	// Text color.
	Color string `json:"color" api:"required"`
	// Ready-to-use CSS declarations for this style.
	Css string `json:"css" api:"required"`
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily     string  `json:"font_family" api:"required"`
	FontSize       string  `json:"font_size" api:"required"`
	FontWeight     float64 `json:"font_weight" api:"required"`
	MinHeight      string  `json:"min_height" api:"required"`
	MinWidth       string  `json:"min_width" api:"required"`
	Padding        string  `json:"padding" api:"required"`
	TextDecoration string  `json:"text_decoration" api:"required"`
	// Underline color, when it differs from the text color.
	TextDecorationColor string `json:"text_decoration_color" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BackgroundColor     respjson.Field
		BorderColor         respjson.Field
		BorderRadius        respjson.Field
		BorderStyle         respjson.Field
		BorderWidth         respjson.Field
		BoxShadow           respjson.Field
		Color               respjson.Field
		Css                 respjson.Field
		FontFallbacks       respjson.Field
		FontFamily          respjson.Field
		FontSize            respjson.Field
		FontWeight          respjson.Field
		MinHeight           respjson.Field
		MinWidth            respjson.Field
		Padding             respjson.Field
		TextDecoration      respjson.Field
		TextDecorationColor respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponentsButtonSecondary) RawJSON() string {
	return r.JSON.raw
}
func (r *BrandLookupResponseBrandStyleguideComponentsButtonSecondary) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Card style.
type BrandLookupResponseBrandStyleguideComponentsCard struct {
	BackgroundColor string `json:"background_color" api:"required"`
	BorderColor     string `json:"border_color" api:"required"`
	BorderRadius    string `json:"border_radius" api:"required"`
	BorderStyle     string `json:"border_style" api:"required"`
	BorderWidth     string `json:"border_width" api:"required"`
	BoxShadow       string `json:"box_shadow" api:"required"`
	// Text color.
	Color string `json:"color" api:"required"`
	// Ready-to-use CSS declarations for this style.
	Css     string `json:"css" api:"required"`
	Padding string `json:"padding" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BackgroundColor respjson.Field
		BorderColor     respjson.Field
		BorderRadius    respjson.Field
		BorderStyle     respjson.Field
		BorderWidth     respjson.Field
		BoxShadow       respjson.Field
		Color           respjson.Field
		Css             respjson.Field
		Padding         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideComponentsCard) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideComponentsCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Box shadow scale, plus the inset shadow.
type BrandLookupResponseBrandStyleguideShadows struct {
	Inner string `json:"inner" api:"required"`
	Lg    string `json:"lg" api:"required"`
	Md    string `json:"md" api:"required"`
	Sm    string `json:"sm" api:"required"`
	Xl    string `json:"xl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Inner       respjson.Field
		Lg          respjson.Field
		Md          respjson.Field
		Sm          respjson.Field
		Xl          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideShadows) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideShadows) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Spacing scale.
type BrandLookupResponseBrandStyleguideSpacing struct {
	Lg string `json:"lg" api:"required"`
	Md string `json:"md" api:"required"`
	Sm string `json:"sm" api:"required"`
	Xl string `json:"xl" api:"required"`
	Xs string `json:"xs" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lg          respjson.Field
		Md          respjson.Field
		Sm          respjson.Field
		Xl          respjson.Field
		Xs          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideSpacing) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideSpacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Heading and paragraph styles.
type BrandLookupResponseBrandStyleguideTypography struct {
	H1 BrandLookupResponseBrandStyleguideTypographyH1 `json:"h1" api:"required"`
	H2 BrandLookupResponseBrandStyleguideTypographyH2 `json:"h2" api:"required"`
	H3 BrandLookupResponseBrandStyleguideTypographyH3 `json:"h3" api:"required"`
	H4 BrandLookupResponseBrandStyleguideTypographyH4 `json:"h4" api:"required"`
	P  BrandLookupResponseBrandStyleguideTypographyP  `json:"p" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H1          respjson.Field
		H2          respjson.Field
		H3          respjson.Field
		H4          respjson.Field
		P           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypography) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypography) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideTypographyH1 struct {
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily    string  `json:"font_family" api:"required"`
	FontSize      string  `json:"font_size" api:"required"`
	FontWeight    float64 `json:"font_weight" api:"required"`
	LetterSpacing string  `json:"letter_spacing" api:"required"`
	LineHeight    string  `json:"line_height" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FontFallbacks respjson.Field
		FontFamily    respjson.Field
		FontSize      respjson.Field
		FontWeight    respjson.Field
		LetterSpacing respjson.Field
		LineHeight    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypographyH1) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypographyH1) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideTypographyH2 struct {
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily    string  `json:"font_family" api:"required"`
	FontSize      string  `json:"font_size" api:"required"`
	FontWeight    float64 `json:"font_weight" api:"required"`
	LetterSpacing string  `json:"letter_spacing" api:"required"`
	LineHeight    string  `json:"line_height" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FontFallbacks respjson.Field
		FontFamily    respjson.Field
		FontSize      respjson.Field
		FontWeight    respjson.Field
		LetterSpacing respjson.Field
		LineHeight    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypographyH2) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypographyH2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideTypographyH3 struct {
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily    string  `json:"font_family" api:"required"`
	FontSize      string  `json:"font_size" api:"required"`
	FontWeight    float64 `json:"font_weight" api:"required"`
	LetterSpacing string  `json:"letter_spacing" api:"required"`
	LineHeight    string  `json:"line_height" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FontFallbacks respjson.Field
		FontFamily    respjson.Field
		FontSize      respjson.Field
		FontWeight    respjson.Field
		LetterSpacing respjson.Field
		LineHeight    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypographyH3) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypographyH3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideTypographyH4 struct {
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily    string  `json:"font_family" api:"required"`
	FontSize      string  `json:"font_size" api:"required"`
	FontWeight    float64 `json:"font_weight" api:"required"`
	LetterSpacing string  `json:"letter_spacing" api:"required"`
	LineHeight    string  `json:"line_height" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FontFallbacks respjson.Field
		FontFamily    respjson.Field
		FontSize      respjson.Field
		FontWeight    respjson.Field
		LetterSpacing respjson.Field
		LineHeight    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypographyH4) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypographyH4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandLookupResponseBrandStyleguideTypographyP struct {
	// Full font stack, in order.
	FontFallbacks []string `json:"font_fallbacks" api:"required"`
	// First font in the stack.
	FontFamily    string  `json:"font_family" api:"required"`
	FontSize      string  `json:"font_size" api:"required"`
	FontWeight    float64 `json:"font_weight" api:"required"`
	LetterSpacing string  `json:"letter_spacing" api:"required"`
	LineHeight    string  `json:"line_height" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FontFallbacks respjson.Field
		FontFamily    respjson.Field
		FontSize      respjson.Field
		FontWeight    respjson.Field
		LetterSpacing respjson.Field
		LineHeight    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseBrandStyleguideTypographyP) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseBrandStyleguideTypographyP) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cache status of this response.
type BrandLookupResponseCacheMetadata struct {
	// Age of the cached data, in milliseconds. `0` for `miss` and `zdr`.
	AgeMs int64 `json:"age_ms" api:"required"`
	// `hit` when served from cache, `miss` when fetched fresh, `zdr` when zero data
	// retention bypassed the cache.
	//
	// Any of "hit", "miss", "zdr".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AgeMs       respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseCacheMetadata) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseCacheMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type BrandLookupResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandLookupResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *BrandLookupResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandSearchResponse struct {
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// Up to 10 matching brands: name matches first, then domain matches, each group
	// ordered by popularity. Empty when nothing matches.
	Results []BrandSearchResponseResult `json:"results" api:"required"`
	// Credits this request used and your remaining balance.
	KeyMetadata BrandSearchResponseKeyMetadata `json:"key_metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RequestID   respjson.Field
		Results     respjson.Field
		KeyMetadata respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandSearchResponse) RawJSON() string { return r.JSON.raw }
func (r *BrandSearchResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandSearchResponseResult struct {
	// Domain of the brand.
	Domain string `json:"domain" api:"required"`
	// Logo Link URL that serves the brand's logo with your organization's client ID.
	// Use it directly as an image source.
	Logo string `json:"logo" api:"required"`
	// Name of the brand. Empty string when unknown.
	Name string `json:"name" api:"required"`
	// Country of the brand, as an uppercase ISO 3166-1 alpha-2 code. Omitted when
	// unknown.
	//
	// Any of "AD", "AE", "AF", "AG", "AI", "AL", "AM", "AO", "AQ", "AR", "AS", "AT",
	// "AU", "AW", "AX", "AZ", "BA", "BB", "BD", "BE", "BF", "BG", "BH", "BI", "BJ",
	// "BL", "BM", "BN", "BO", "BQ", "BR", "BS", "BT", "BV", "BW", "BY", "BZ", "CA",
	// "CC", "CD", "CF", "CG", "CH", "CI", "CK", "CL", "CM", "CN", "CO", "CR", "CU",
	// "CV", "CW", "CX", "CY", "CZ", "DE", "DJ", "DK", "DM", "DO", "DZ", "EC", "EE",
	// "EG", "EH", "ER", "ES", "ET", "FI", "FJ", "FK", "FM", "FO", "FR", "GA", "GB",
	// "GD", "GE", "GF", "GG", "GH", "GI", "GL", "GM", "GN", "GP", "GQ", "GR", "GS",
	// "GT", "GU", "GW", "GY", "HK", "HM", "HN", "HR", "HT", "HU", "ID", "IE", "IL",
	// "IM", "IN", "IO", "IQ", "IR", "IS", "IT", "JE", "JM", "JO", "JP", "KE", "KG",
	// "KH", "KI", "KM", "KN", "KP", "KR", "KW", "KY", "KZ", "LA", "LB", "LC", "LI",
	// "LK", "LR", "LS", "LT", "LU", "LV", "LY", "MA", "MC", "MD", "ME", "MF", "MG",
	// "MH", "MK", "ML", "MM", "MN", "MO", "MP", "MQ", "MR", "MS", "MT", "MU", "MV",
	// "MW", "MX", "MY", "MZ", "NA", "NC", "NE", "NF", "NG", "NI", "NL", "NO", "NP",
	// "NR", "NU", "NZ", "OM", "PA", "PE", "PF", "PG", "PH", "PK", "PL", "PM", "PN",
	// "PR", "PS", "PT", "PW", "PY", "QA", "RE", "RO", "RS", "RU", "RW", "SA", "SB",
	// "SC", "SD", "SE", "SG", "SH", "SI", "SJ", "SK", "SL", "SM", "SN", "SO", "SR",
	// "SS", "ST", "SV", "SX", "SY", "SZ", "TC", "TD", "TF", "TG", "TH", "TJ", "TK",
	// "TL", "TM", "TN", "TO", "TR", "TT", "TV", "TW", "TZ", "UA", "UG", "UM", "US",
	// "UY", "UZ", "VA", "VC", "VE", "VG", "VI", "VN", "VU", "WF", "WS", "YE", "YT",
	// "ZA", "ZM", "ZW".
	Country string `json:"country"`
	// Short description of the brand. Omitted when unknown.
	Description string `json:"description"`
	// Primary language of the brand. Omitted when unknown.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	Language string `json:"language"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain      respjson.Field
		Logo        respjson.Field
		Name        respjson.Field
		Country     respjson.Field
		Description respjson.Field
		Language    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandSearchResponseResult) RawJSON() string { return r.JSON.raw }
func (r *BrandSearchResponseResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type BrandSearchResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BrandSearchResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *BrandSearchResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BrandGetParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set. Look up
	// a brand by its domain.
	OfByDomain *BrandGetParamsBodyByDomain `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a brand by company name.
	OfByName *BrandGetParamsBodyByName `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a brand from a work email address. Free and disposable email providers
	// return 422.
	OfByEmail *BrandGetParamsBodyByEmail `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a publicly traded company by stock ticker.
	OfByTicker *BrandGetParamsBodyByTicker `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Extract
	// brand data from a single page. Only that URL is read, and no data from other
	// sources is added.
	OfByDirectURL *BrandGetParamsBodyByDirectURL `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Identify the merchant behind a card or bank transaction descriptor.
	OfByTransaction *BrandGetParamsBodyByTransaction `json:",inline"`

	paramObj
}

func (u BrandGetParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfByDomain,
		u.OfByName,
		u.OfByEmail,
		u.OfByTicker,
		u.OfByDirectURL,
		u.OfByTransaction)
}
func (r *BrandGetParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Look up a brand by its domain.
//
// The properties Domain, Type are required.
type BrandGetParamsBodyByDomain struct {
	// Domain of the brand, such as `stripe.com`.
	Domain string `json:"domain" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByDomainTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_domain` to look up a brand by domain.
	//
	// This field can be elided, and will marshal its zero value as "by_domain".
	Type constant.ByDomain `json:"type" default:"by_domain"`
	paramObj
}

func (r BrandGetParamsBodyByDomain) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByDomain
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByDomain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByDomain](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByDomain](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByDomainTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByDomainTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByDomainTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByDomainTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByDomainTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a brand by company name.
//
// The properties Name, Type are required.
type BrandGetParamsBodyByName struct {
	// Company name, such as `Apple Inc`.
	Name string `json:"name" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Lowercase ISO 3166-1 alpha-2 country code, such as `us`.
	//
	// Any of "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw",
	// "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt",
	// "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca",
	// "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck",
	// "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv",
	// "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga",
	// "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw",
	// "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie",
	// "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la",
	// "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my",
	// "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn",
	// "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne",
	// "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe",
	// "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc",
	// "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si",
	// "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy",
	// "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc",
	// "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg",
	// "vi", "wf", "eh", "ye", "zm", "zw".
	Country string `json:"country,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByNameTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_name` to look up a brand by company name.
	//
	// This field can be elided, and will marshal its zero value as "by_name".
	Type constant.ByName `json:"type" default:"by_name"`
	paramObj
}

func (r BrandGetParamsBodyByName) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByName](
		"country", "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw", "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt", "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca", "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck", "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv", "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga", "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw", "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie", "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la", "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my", "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn", "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne", "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe", "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc", "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si", "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy", "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc", "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg", "vi", "wf", "eh", "ye", "zm", "zw",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByName](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByName](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByNameTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByNameTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByNameTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByNameTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByNameTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a brand from a work email address. Free and disposable email providers
// return 422.
//
// The properties Email, Type are required.
type BrandGetParamsBodyByEmail struct {
	// Work email address, such as `jane@stripe.com`. The brand is looked up from its
	// domain.
	Email string `json:"email" api:"required" format:"email"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByEmailTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_email` to look up a brand from a work email address.
	//
	// This field can be elided, and will marshal its zero value as "by_email".
	Type constant.ByEmail `json:"type" default:"by_email"`
	paramObj
}

func (r BrandGetParamsBodyByEmail) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByEmail
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByEmail](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByEmail](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByEmailTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByEmailTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByEmailTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByEmailTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByEmailTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a publicly traded company by stock ticker.
//
// The properties Ticker, Type are required.
type BrandGetParamsBodyByTicker struct {
	// Stock ticker symbol, such as `AAPL`.
	Ticker string `json:"ticker" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Stock exchange code, such as `NASDAQ` or `LSE`.
	//
	// Any of "AMEX", "AMS", "AQS", "ASX", "ATH", "BER", "BME", "BRU", "BSE", "BUD",
	// "BUE", "BVC", "CBOE", "CNQ", "CPH", "DFM", "DOH", "DUB", "DUS", "DXE", "EGX",
	// "FSX", "HAM", "HEL", "HKSE", "HOSE", "ICE", "IOB", "IST", "JKT", "JNB", "JPX",
	// "KLS", "KOE", "KSC", "KUW", "LIS", "LSE", "MCX", "MEX", "MIL", "MUN", "NASDAQ",
	// "NEO", "NSE", "NYSE", "NZE", "OSL", "OTC", "PAR", "PNK", "PRA", "RIS", "SAO",
	// "SAU", "SES", "SET", "SGO", "SHH", "SHZ", "SIX", "STO", "STU", "TAI", "TAL",
	// "TLV", "TSX", "TSXV", "TWO", "VIE", "WSE", "XETRA".
	TickerExchange string `json:"ticker_exchange,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByTickerTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_ticker` to look up a brand by stock ticker.
	//
	// This field can be elided, and will marshal its zero value as "by_ticker".
	Type constant.ByTicker `json:"type" default:"by_ticker"`
	paramObj
}

func (r BrandGetParamsBodyByTicker) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByTicker
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByTicker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTicker](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTicker](
		"ticker_exchange", "AMEX", "AMS", "AQS", "ASX", "ATH", "BER", "BME", "BRU", "BSE", "BUD", "BUE", "BVC", "CBOE", "CNQ", "CPH", "DFM", "DOH", "DUB", "DUS", "DXE", "EGX", "FSX", "HAM", "HEL", "HKSE", "HOSE", "ICE", "IOB", "IST", "JKT", "JNB", "JPX", "KLS", "KOE", "KSC", "KUW", "LIS", "LSE", "MCX", "MEX", "MIL", "MUN", "NASDAQ", "NEO", "NSE", "NYSE", "NZE", "OSL", "OTC", "PAR", "PNK", "PRA", "RIS", "SAO", "SAU", "SES", "SET", "SGO", "SHH", "SHZ", "SIX", "STO", "STU", "TAI", "TAL", "TLV", "TSX", "TSXV", "TWO", "VIE", "WSE", "XETRA",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTicker](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByTickerTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByTickerTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByTickerTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByTickerTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTickerTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Extract brand data from a single page. Only that URL is read, and no data from
// other sources is added.
//
// The properties DirectURL, Type are required.
type BrandGetParamsBodyByDirectURL struct {
	// Full `http` or `https` URL of the page to read, such as
	// `https://stripe.com/enterprise`. Only this page is fetched.
	DirectURL string `json:"direct_url" api:"required" format:"uri"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByDirectURLTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_direct_url` to extract brand data from a single page.
	//
	// This field can be elided, and will marshal its zero value as "by_direct_url".
	Type constant.ByDirectURL `json:"type" default:"by_direct_url"`
	paramObj
}

func (r BrandGetParamsBodyByDirectURL) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByDirectURL
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByDirectURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByDirectURL](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByDirectURLTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByDirectURLTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByDirectURLTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByDirectURLTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByDirectURLTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Identify the merchant behind a card or bank transaction descriptor.
//
// The properties TransactionInfo, Type are required.
type BrandGetParamsBodyByTransaction struct {
	// Transaction descriptor from a card or bank statement, such as `SQ *COFFEE SHOP`.
	TransactionInfo string `json:"transaction_info" api:"required"`
	// City where the transaction took place. Brands in this city are preferred.
	City param.Opt[string] `json:"city,omitzero"`
	// Run extra verification so the returned brand matches the transaction with high
	// confidence.
	HighConfidenceOnly param.Opt[bool] `json:"high_confidence_only,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Lowercase ISO 3166-1 alpha-2 country code, such as `us`.
	//
	// Any of "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw",
	// "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt",
	// "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca",
	// "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck",
	// "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv",
	// "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga",
	// "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw",
	// "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie",
	// "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la",
	// "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my",
	// "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn",
	// "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne",
	// "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe",
	// "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc",
	// "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si",
	// "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy",
	// "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc",
	// "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg",
	// "vi", "wf", "eh", "ye", "zm", "zw".
	Country string `json:"country,omitzero"`
	// Merchant Category Code (MCC) from the transaction. Helps identify the type of
	// business.
	Mcc BrandGetParamsBodyByTransactionMccUnion `json:"mcc,omitzero"`
	// Merchant phone number from the transaction. Helps confirm the match.
	Phone BrandGetParamsBodyByTransactionPhoneUnion `json:"phone,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandGetParamsBodyByTransactionTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_transaction` to identify the merchant behind a transaction
	// descriptor.
	//
	// This field can be elided, and will marshal its zero value as "by_transaction".
	Type constant.ByTransaction `json:"type" default:"by_transaction"`
	paramObj
}

func (r BrandGetParamsBodyByTransaction) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByTransaction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTransaction](
		"country", "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw", "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt", "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca", "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck", "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv", "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga", "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw", "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie", "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la", "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my", "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn", "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne", "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe", "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc", "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si", "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy", "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc", "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg", "vi", "wf", "eh", "ye", "zm", "zw",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTransaction](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTransaction](
		"zdr", "enabled", "disabled",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BrandGetParamsBodyByTransactionMccUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	paramUnion
}

func (u BrandGetParamsBodyByTransactionMccUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat)
}
func (u *BrandGetParamsBodyByTransactionMccUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BrandGetParamsBodyByTransactionPhoneUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	paramUnion
}

func (u BrandGetParamsBodyByTransactionPhoneUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat)
}
func (u *BrandGetParamsBodyByTransactionPhoneUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandGetParamsBodyByTransactionTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandGetParamsBodyByTransactionTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandGetParamsBodyByTransactionTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandGetParamsBodyByTransactionTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandGetParamsBodyByTransactionTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

type BrandLookupParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set. Look up
	// a brand by its domain.
	OfByDomain *BrandLookupParamsBodyByDomain `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a brand by company name.
	OfByName *BrandLookupParamsBodyByName `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a brand from a work email address. Free and disposable email providers
	// return 422.
	OfByEmail *BrandLookupParamsBodyByEmail `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Look up
	// a publicly traded company by stock ticker.
	OfByTicker *BrandLookupParamsBodyByTicker `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Extract
	// brand data from a single page. Only that URL is read, and no data from other
	// sources is added.
	OfByDirectURL *BrandLookupParamsBodyByDirectURL `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Identify the merchant behind a card or bank transaction descriptor.
	OfByTransaction *BrandLookupParamsBodyByTransaction `json:",inline"`

	paramObj
}

func (u BrandLookupParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfByDomain,
		u.OfByName,
		u.OfByEmail,
		u.OfByTicker,
		u.OfByDirectURL,
		u.OfByTransaction)
}
func (r *BrandLookupParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Look up a brand by its domain.
//
// The properties Domain, Type are required.
type BrandLookupParamsBodyByDomain struct {
	// Domain of the brand, such as `stripe.com`.
	Domain string `json:"domain" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByDomainTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_domain` to look up a brand by domain.
	//
	// This field can be elided, and will marshal its zero value as "by_domain".
	Type constant.ByDomain `json:"type" default:"by_domain"`
	paramObj
}

func (r BrandLookupParamsBodyByDomain) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByDomain
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByDomain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByDomain](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByDomain](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByDomainTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByDomainTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByDomainTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByDomainTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByDomainTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a brand by company name.
//
// The properties Name, Type are required.
type BrandLookupParamsBodyByName struct {
	// Company name, such as `Apple Inc`.
	Name string `json:"name" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Lowercase ISO 3166-1 alpha-2 country code, such as `us`.
	//
	// Any of "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw",
	// "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt",
	// "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca",
	// "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck",
	// "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv",
	// "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga",
	// "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw",
	// "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie",
	// "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la",
	// "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my",
	// "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn",
	// "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne",
	// "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe",
	// "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc",
	// "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si",
	// "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy",
	// "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc",
	// "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg",
	// "vi", "wf", "eh", "ye", "zm", "zw".
	Country string `json:"country,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByNameTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_name` to look up a brand by company name.
	//
	// This field can be elided, and will marshal its zero value as "by_name".
	Type constant.ByName `json:"type" default:"by_name"`
	paramObj
}

func (r BrandLookupParamsBodyByName) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByName](
		"country", "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw", "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt", "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca", "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck", "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv", "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga", "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw", "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie", "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la", "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my", "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn", "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne", "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe", "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc", "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si", "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy", "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc", "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg", "vi", "wf", "eh", "ye", "zm", "zw",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByName](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByName](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByNameTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByNameTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByNameTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByNameTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByNameTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a brand from a work email address. Free and disposable email providers
// return 422.
//
// The properties Email, Type are required.
type BrandLookupParamsBodyByEmail struct {
	// Work email address, such as `jane@stripe.com`. The brand is looked up from its
	// domain.
	Email string `json:"email" api:"required" format:"email"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByEmailTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_email` to look up a brand from a work email address.
	//
	// This field can be elided, and will marshal its zero value as "by_email".
	Type constant.ByEmail `json:"type" default:"by_email"`
	paramObj
}

func (r BrandLookupParamsBodyByEmail) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByEmail
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByEmail](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByEmail](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByEmailTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByEmailTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByEmailTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByEmailTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByEmailTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Look up a publicly traded company by stock ticker.
//
// The properties Ticker, Type are required.
type BrandLookupParamsBodyByTicker struct {
	// Stock ticker symbol, such as `AAPL`.
	Ticker string `json:"ticker" api:"required"`
	// Maximum age of cached brand data, in milliseconds. `0` always fetches fresh.
	// Defaults to 90 days (7776000000 ms). Values above 1 year (31536000000 ms) are
	// capped at 1 year.
	MaxAgeMs param.Opt[int64] `json:"maxAgeMs,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Stock exchange code, such as `NASDAQ` or `LSE`.
	//
	// Any of "AMEX", "AMS", "AQS", "ASX", "ATH", "BER", "BME", "BRU", "BSE", "BUD",
	// "BUE", "BVC", "CBOE", "CNQ", "CPH", "DFM", "DOH", "DUB", "DUS", "DXE", "EGX",
	// "FSX", "HAM", "HEL", "HKSE", "HOSE", "ICE", "IOB", "IST", "JKT", "JNB", "JPX",
	// "KLS", "KOE", "KSC", "KUW", "LIS", "LSE", "MCX", "MEX", "MIL", "MUN", "NASDAQ",
	// "NEO", "NSE", "NYSE", "NZE", "OSL", "OTC", "PAR", "PNK", "PRA", "RIS", "SAO",
	// "SAU", "SES", "SET", "SGO", "SHH", "SHZ", "SIX", "STO", "STU", "TAI", "TAL",
	// "TLV", "TSX", "TSXV", "TWO", "VIE", "WSE", "XETRA".
	TickerExchange string `json:"ticker_exchange,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByTickerTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_ticker` to look up a brand by stock ticker.
	//
	// This field can be elided, and will marshal its zero value as "by_ticker".
	Type constant.ByTicker `json:"type" default:"by_ticker"`
	paramObj
}

func (r BrandLookupParamsBodyByTicker) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByTicker
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByTicker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTicker](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTicker](
		"ticker_exchange", "AMEX", "AMS", "AQS", "ASX", "ATH", "BER", "BME", "BRU", "BSE", "BUD", "BUE", "BVC", "CBOE", "CNQ", "CPH", "DFM", "DOH", "DUB", "DUS", "DXE", "EGX", "FSX", "HAM", "HEL", "HKSE", "HOSE", "ICE", "IOB", "IST", "JKT", "JNB", "JPX", "KLS", "KOE", "KSC", "KUW", "LIS", "LSE", "MCX", "MEX", "MIL", "MUN", "NASDAQ", "NEO", "NSE", "NYSE", "NZE", "OSL", "OTC", "PAR", "PNK", "PRA", "RIS", "SAO", "SAU", "SES", "SET", "SGO", "SHH", "SHZ", "SIX", "STO", "STU", "TAI", "TAL", "TLV", "TSX", "TSXV", "TWO", "VIE", "WSE", "XETRA",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTicker](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByTickerTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByTickerTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByTickerTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByTickerTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTickerTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Extract brand data from a single page. Only that URL is read, and no data from
// other sources is added.
//
// The properties DirectURL, Type are required.
type BrandLookupParamsBodyByDirectURL struct {
	// Full `http` or `https` URL of the page to read, such as
	// `https://stripe.com/enterprise`. Only this page is fetched.
	DirectURL string `json:"direct_url" api:"required" format:"uri"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByDirectURLTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_direct_url` to extract brand data from a single page.
	//
	// This field can be elided, and will marshal its zero value as "by_direct_url".
	Type constant.ByDirectURL `json:"type" default:"by_direct_url"`
	paramObj
}

func (r BrandLookupParamsBodyByDirectURL) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByDirectURL
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByDirectURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByDirectURL](
		"zdr", "enabled", "disabled",
	)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByDirectURLTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByDirectURLTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByDirectURLTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByDirectURLTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByDirectURLTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

// Identify the merchant behind a card or bank transaction descriptor.
//
// The properties TransactionInfo, Type are required.
type BrandLookupParamsBodyByTransaction struct {
	// Transaction descriptor from a card or bank statement, such as `SQ *COFFEE SHOP`.
	TransactionInfo string `json:"transaction_info" api:"required"`
	// City where the transaction took place. Brands in this city are preferred.
	City param.Opt[string] `json:"city,omitzero"`
	// Run extra verification so the returned brand matches the transaction with high
	// confidence.
	HighConfidenceOnly param.Opt[bool] `json:"high_confidence_only,omitzero"`
	// Skip slower enrichment steps for a faster, less detailed response.
	MaxSpeed param.Opt[bool] `json:"maxSpeed,omitzero"`
	// Translate the brand's `title`, `description`, and `slogan` into this language.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	ForceLanguage string `json:"force_language,omitzero"`
	// Lowercase ISO 3166-1 alpha-2 country code, such as `us`.
	//
	// Any of "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw",
	// "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt",
	// "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca",
	// "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck",
	// "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv",
	// "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga",
	// "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw",
	// "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie",
	// "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la",
	// "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my",
	// "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn",
	// "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne",
	// "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe",
	// "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc",
	// "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si",
	// "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy",
	// "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc",
	// "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg",
	// "vi", "wf", "eh", "ye", "zm", "zw".
	Country string `json:"country,omitzero"`
	// Merchant Category Code (MCC) from the transaction. Helps identify the type of
	// business.
	Mcc BrandLookupParamsBodyByTransactionMccUnion `json:"mcc,omitzero"`
	// Merchant phone number from the transaction. Helps confirm the match.
	Phone BrandLookupParamsBodyByTransactionPhoneUnion `json:"phone,omitzero"`
	// Access policy IDs to apply; each URL must pass all of them. Requires access
	// policies enabled for your organization; otherwise returns
	// `ACCESS_POLICIES_NOT_ENABLED`.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and request logs by them in the dashboard
	// or with `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Request deadline and what to return when it passes.
	TimeoutOpts BrandLookupParamsBodyByTransactionTimeoutOpts `json:"timeoutOpts,omitzero"`
	// `enabled` turns off request logs and traces and keeps request and response
	// content out of usage logs. Brand data and hosted assets may still be stored.
	// Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr string `json:"zdr,omitzero"`
	// Set to `by_transaction` to identify the merchant behind a transaction
	// descriptor.
	//
	// This field can be elided, and will marshal its zero value as "by_transaction".
	Type constant.ByTransaction `json:"type" default:"by_transaction"`
	paramObj
}

func (r BrandLookupParamsBodyByTransaction) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByTransaction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTransaction](
		"country", "af", "al", "dz", "as", "ad", "ao", "ai", "aq", "ag", "ar", "am", "aw", "au", "at", "az", "bs", "bh", "bd", "bb", "by", "be", "bz", "bj", "bm", "bt", "bo", "ba", "bw", "bv", "br", "io", "bn", "bg", "bf", "bi", "kh", "cm", "ca", "cv", "ky", "cf", "td", "cl", "cn", "cx", "cc", "co", "km", "cg", "cd", "ck", "cr", "ci", "hr", "cu", "cy", "cz", "dk", "dj", "dm", "do", "ec", "eg", "sv", "gq", "er", "ee", "et", "fk", "fo", "fj", "fi", "fr", "gf", "pf", "tf", "ga", "gm", "ge", "de", "gh", "gi", "gr", "gl", "gd", "gp", "gu", "gt", "gn", "gw", "gy", "ht", "hm", "va", "hn", "hk", "hu", "is", "in", "id", "ir", "iq", "ie", "il", "it", "jm", "jp", "jo", "kz", "ke", "ki", "kp", "kr", "kw", "kg", "la", "lv", "lb", "ls", "lr", "ly", "li", "lt", "lu", "mo", "mk", "mg", "mw", "my", "mv", "ml", "mt", "mh", "mq", "mr", "mu", "yt", "mx", "fm", "md", "mc", "mn", "ms", "ma", "mz", "mm", "na", "nr", "np", "nl", "an", "nc", "nz", "ni", "ne", "ng", "nu", "nf", "mp", "no", "om", "pk", "pw", "ps", "pa", "pg", "py", "pe", "ph", "pn", "pl", "pt", "pr", "qa", "re", "ro", "ru", "rw", "sh", "kn", "lc", "pm", "vc", "ws", "sm", "st", "sa", "sn", "rs", "sc", "sl", "sg", "sk", "si", "sb", "so", "za", "gs", "es", "lk", "sd", "sr", "sj", "sz", "se", "ch", "sy", "tw", "tj", "tz", "th", "tl", "tg", "tk", "to", "tt", "tn", "tr", "tm", "tc", "tv", "ug", "ua", "ae", "gb", "us", "um", "uy", "uz", "vu", "ve", "vn", "vg", "vi", "wf", "eh", "ye", "zm", "zw",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTransaction](
		"force_language", "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese", "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian", "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian", "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi", "fijian", "finnish", "french", "galician", "georgian", "german", "greek", "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi", "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian", "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean", "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian", "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese", "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo", "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian", "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi", "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili", "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan", "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu", "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba", "zulu",
	)
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTransaction](
		"zdr", "enabled", "disabled",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BrandLookupParamsBodyByTransactionMccUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	paramUnion
}

func (u BrandLookupParamsBodyByTransactionMccUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat)
}
func (u *BrandLookupParamsBodyByTransactionMccUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BrandLookupParamsBodyByTransactionPhoneUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	paramUnion
}

func (u BrandLookupParamsBodyByTransactionPhoneUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat)
}
func (u *BrandLookupParamsBodyByTransactionPhoneUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Request deadline and what to return when it passes.
//
// The property Milliseconds is required.
type BrandLookupParamsBodyByTransactionTimeoutOpts struct {
	// Deadline in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// `fail` returns 408 at the deadline. `return-partial` returns the results
	// collected so far and marks the response as partial.
	//
	// Any of "fail", "return-partial".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r BrandLookupParamsBodyByTransactionTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow BrandLookupParamsBodyByTransactionTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BrandLookupParamsBodyByTransactionTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BrandLookupParamsBodyByTransactionTimeoutOpts](
		"behavior", "fail", "return-partial",
	)
}

type BrandSearchParams struct {
	// Search term, matched against the fields in `queryBy`, such as `nike`,
	// `nike.com`, or `nik`.
	Query string `query:"query" api:"required" json:"-"`
	// Match the search term as a prefix, so `nik` matches Nike while the user is still
	// typing. Set to `false` to match whole words only.
	Autocomplete param.Opt[bool] `query:"autocomplete,omitzero" json:"-"`
	// Maximum number of typos to tolerate when matching. `0` requires exact spelling.
	TypoTolerance param.Opt[int64] `query:"typoTolerance,omitzero" json:"-"`
	// Only return brands in this country, as an uppercase ISO 3166-1 alpha-2 code such
	// as `US` or `GB`.
	//
	// Any of "AD", "AE", "AF", "AG", "AI", "AL", "AM", "AO", "AQ", "AR", "AS", "AT",
	// "AU", "AW", "AX", "AZ", "BA", "BB", "BD", "BE", "BF", "BG", "BH", "BI", "BJ",
	// "BL", "BM", "BN", "BO", "BQ", "BR", "BS", "BT", "BV", "BW", "BY", "BZ", "CA",
	// "CC", "CD", "CF", "CG", "CH", "CI", "CK", "CL", "CM", "CN", "CO", "CR", "CU",
	// "CV", "CW", "CX", "CY", "CZ", "DE", "DJ", "DK", "DM", "DO", "DZ", "EC", "EE",
	// "EG", "EH", "ER", "ES", "ET", "FI", "FJ", "FK", "FM", "FO", "FR", "GA", "GB",
	// "GD", "GE", "GF", "GG", "GH", "GI", "GL", "GM", "GN", "GP", "GQ", "GR", "GS",
	// "GT", "GU", "GW", "GY", "HK", "HM", "HN", "HR", "HT", "HU", "ID", "IE", "IL",
	// "IM", "IN", "IO", "IQ", "IR", "IS", "IT", "JE", "JM", "JO", "JP", "KE", "KG",
	// "KH", "KI", "KM", "KN", "KP", "KR", "KW", "KY", "KZ", "LA", "LB", "LC", "LI",
	// "LK", "LR", "LS", "LT", "LU", "LV", "LY", "MA", "MC", "MD", "ME", "MF", "MG",
	// "MH", "MK", "ML", "MM", "MN", "MO", "MP", "MQ", "MR", "MS", "MT", "MU", "MV",
	// "MW", "MX", "MY", "MZ", "NA", "NC", "NE", "NF", "NG", "NI", "NL", "NO", "NP",
	// "NR", "NU", "NZ", "OM", "PA", "PE", "PF", "PG", "PH", "PK", "PL", "PM", "PN",
	// "PR", "PS", "PT", "PW", "PY", "QA", "RE", "RO", "RS", "RU", "RW", "SA", "SB",
	// "SC", "SD", "SE", "SG", "SH", "SI", "SJ", "SK", "SL", "SM", "SN", "SO", "SR",
	// "SS", "ST", "SV", "SX", "SY", "SZ", "TC", "TD", "TF", "TG", "TH", "TJ", "TK",
	// "TL", "TM", "TN", "TO", "TR", "TT", "TV", "TW", "TZ", "UA", "UG", "UM", "US",
	// "UY", "UZ", "VA", "VC", "VE", "VG", "VI", "VN", "VU", "WF", "WS", "YE", "YT",
	// "ZA", "ZM", "ZW".
	Country BrandSearchParamsCountry `query:"country,omitzero" json:"-"`
	// Only return brands with this primary language, such as `english` or `french`.
	//
	// Any of "afrikaans", "albanian", "amharic", "arabic", "armenian", "assamese",
	// "aymara", "azeri", "basque", "belarusian", "bengali", "bosnian", "bulgarian",
	// "burmese", "cantonese", "catalan", "cebuano", "chinese", "corsican", "croatian",
	// "czech", "danish", "dutch", "english", "esperanto", "estonian", "farsi",
	// "fijian", "finnish", "french", "galician", "georgian", "german", "greek",
	// "guarani", "gujarati", "haitian-creole", "hausa", "hawaiian", "hebrew", "hindi",
	// "hmong", "hungarian", "icelandic", "igbo", "indonesian", "irish", "italian",
	// "japanese", "javanese", "kannada", "kazakh", "khmer", "kinyarwanda", "korean",
	// "kurdish", "kyrgyz", "lao", "latin", "latvian", "lingala", "lithuanian",
	// "luxembourgish", "macedonian", "malagasy", "malay", "malayalam", "maltese",
	// "maori", "marathi", "mongolian", "nepali", "norwegian", "odia", "oromo",
	// "pashto", "pidgin", "polish", "portuguese", "punjabi", "quechua", "romanian",
	// "russian", "samoan", "scottish-gaelic", "serbian", "sesotho", "shona", "sindhi",
	// "sinhala", "slovak", "slovene", "somali", "spanish", "sundanese", "swahili",
	// "swedish", "tagalog", "tajik", "tamil", "tatar", "telugu", "thai", "tibetan",
	// "tigrinya", "tongan", "tswana", "turkish", "turkmen", "ukrainian", "urdu",
	// "uyghur", "uzbek", "vietnamese", "welsh", "wolof", "xhosa", "yiddish", "yoruba",
	// "zulu".
	Language BrandSearchParamsLanguage `query:"language,omitzero" json:"-"`
	// Fields to match the search term against: `name`, `domain`, or both. Send a
	// comma-separated list or repeat the parameter.
	//
	// Any of "name", "domain".
	QueryBy []string `query:"queryBy,omitzero" json:"-"`
	// Comma-separated labels for this request, such as `production,team-alpha`. Filter
	// usage and request logs by them.
	Tags []string `query:"tags,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BrandSearchParams]'s query parameters as `url.Values`.
func (r BrandSearchParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only return brands in this country, as an uppercase ISO 3166-1 alpha-2 code such
// as `US` or `GB`.
type BrandSearchParamsCountry string

const (
	BrandSearchParamsCountryAd BrandSearchParamsCountry = "AD"
	BrandSearchParamsCountryAe BrandSearchParamsCountry = "AE"
	BrandSearchParamsCountryAf BrandSearchParamsCountry = "AF"
	BrandSearchParamsCountryAg BrandSearchParamsCountry = "AG"
	BrandSearchParamsCountryAI BrandSearchParamsCountry = "AI"
	BrandSearchParamsCountryAl BrandSearchParamsCountry = "AL"
	BrandSearchParamsCountryAm BrandSearchParamsCountry = "AM"
	BrandSearchParamsCountryAo BrandSearchParamsCountry = "AO"
	BrandSearchParamsCountryAq BrandSearchParamsCountry = "AQ"
	BrandSearchParamsCountryAr BrandSearchParamsCountry = "AR"
	BrandSearchParamsCountryAs BrandSearchParamsCountry = "AS"
	BrandSearchParamsCountryAt BrandSearchParamsCountry = "AT"
	BrandSearchParamsCountryAu BrandSearchParamsCountry = "AU"
	BrandSearchParamsCountryAw BrandSearchParamsCountry = "AW"
	BrandSearchParamsCountryAx BrandSearchParamsCountry = "AX"
	BrandSearchParamsCountryAz BrandSearchParamsCountry = "AZ"
	BrandSearchParamsCountryBa BrandSearchParamsCountry = "BA"
	BrandSearchParamsCountryBb BrandSearchParamsCountry = "BB"
	BrandSearchParamsCountryBd BrandSearchParamsCountry = "BD"
	BrandSearchParamsCountryBe BrandSearchParamsCountry = "BE"
	BrandSearchParamsCountryBf BrandSearchParamsCountry = "BF"
	BrandSearchParamsCountryBg BrandSearchParamsCountry = "BG"
	BrandSearchParamsCountryBh BrandSearchParamsCountry = "BH"
	BrandSearchParamsCountryBi BrandSearchParamsCountry = "BI"
	BrandSearchParamsCountryBj BrandSearchParamsCountry = "BJ"
	BrandSearchParamsCountryBl BrandSearchParamsCountry = "BL"
	BrandSearchParamsCountryBm BrandSearchParamsCountry = "BM"
	BrandSearchParamsCountryBn BrandSearchParamsCountry = "BN"
	BrandSearchParamsCountryBo BrandSearchParamsCountry = "BO"
	BrandSearchParamsCountryBq BrandSearchParamsCountry = "BQ"
	BrandSearchParamsCountryBr BrandSearchParamsCountry = "BR"
	BrandSearchParamsCountryBs BrandSearchParamsCountry = "BS"
	BrandSearchParamsCountryBt BrandSearchParamsCountry = "BT"
	BrandSearchParamsCountryBv BrandSearchParamsCountry = "BV"
	BrandSearchParamsCountryBw BrandSearchParamsCountry = "BW"
	BrandSearchParamsCountryBy BrandSearchParamsCountry = "BY"
	BrandSearchParamsCountryBz BrandSearchParamsCountry = "BZ"
	BrandSearchParamsCountryCa BrandSearchParamsCountry = "CA"
	BrandSearchParamsCountryCc BrandSearchParamsCountry = "CC"
	BrandSearchParamsCountryCd BrandSearchParamsCountry = "CD"
	BrandSearchParamsCountryCf BrandSearchParamsCountry = "CF"
	BrandSearchParamsCountryCg BrandSearchParamsCountry = "CG"
	BrandSearchParamsCountryCh BrandSearchParamsCountry = "CH"
	BrandSearchParamsCountryCi BrandSearchParamsCountry = "CI"
	BrandSearchParamsCountryCk BrandSearchParamsCountry = "CK"
	BrandSearchParamsCountryCl BrandSearchParamsCountry = "CL"
	BrandSearchParamsCountryCm BrandSearchParamsCountry = "CM"
	BrandSearchParamsCountryCn BrandSearchParamsCountry = "CN"
	BrandSearchParamsCountryCo BrandSearchParamsCountry = "CO"
	BrandSearchParamsCountryCr BrandSearchParamsCountry = "CR"
	BrandSearchParamsCountryCu BrandSearchParamsCountry = "CU"
	BrandSearchParamsCountryCv BrandSearchParamsCountry = "CV"
	BrandSearchParamsCountryCw BrandSearchParamsCountry = "CW"
	BrandSearchParamsCountryCx BrandSearchParamsCountry = "CX"
	BrandSearchParamsCountryCy BrandSearchParamsCountry = "CY"
	BrandSearchParamsCountryCz BrandSearchParamsCountry = "CZ"
	BrandSearchParamsCountryDe BrandSearchParamsCountry = "DE"
	BrandSearchParamsCountryDj BrandSearchParamsCountry = "DJ"
	BrandSearchParamsCountryDk BrandSearchParamsCountry = "DK"
	BrandSearchParamsCountryDm BrandSearchParamsCountry = "DM"
	BrandSearchParamsCountryDo BrandSearchParamsCountry = "DO"
	BrandSearchParamsCountryDz BrandSearchParamsCountry = "DZ"
	BrandSearchParamsCountryEc BrandSearchParamsCountry = "EC"
	BrandSearchParamsCountryEe BrandSearchParamsCountry = "EE"
	BrandSearchParamsCountryEg BrandSearchParamsCountry = "EG"
	BrandSearchParamsCountryEh BrandSearchParamsCountry = "EH"
	BrandSearchParamsCountryEr BrandSearchParamsCountry = "ER"
	BrandSearchParamsCountryEs BrandSearchParamsCountry = "ES"
	BrandSearchParamsCountryEt BrandSearchParamsCountry = "ET"
	BrandSearchParamsCountryFi BrandSearchParamsCountry = "FI"
	BrandSearchParamsCountryFj BrandSearchParamsCountry = "FJ"
	BrandSearchParamsCountryFk BrandSearchParamsCountry = "FK"
	BrandSearchParamsCountryFm BrandSearchParamsCountry = "FM"
	BrandSearchParamsCountryFo BrandSearchParamsCountry = "FO"
	BrandSearchParamsCountryFr BrandSearchParamsCountry = "FR"
	BrandSearchParamsCountryGa BrandSearchParamsCountry = "GA"
	BrandSearchParamsCountryGB BrandSearchParamsCountry = "GB"
	BrandSearchParamsCountryGd BrandSearchParamsCountry = "GD"
	BrandSearchParamsCountryGe BrandSearchParamsCountry = "GE"
	BrandSearchParamsCountryGf BrandSearchParamsCountry = "GF"
	BrandSearchParamsCountryGg BrandSearchParamsCountry = "GG"
	BrandSearchParamsCountryGh BrandSearchParamsCountry = "GH"
	BrandSearchParamsCountryGi BrandSearchParamsCountry = "GI"
	BrandSearchParamsCountryGl BrandSearchParamsCountry = "GL"
	BrandSearchParamsCountryGm BrandSearchParamsCountry = "GM"
	BrandSearchParamsCountryGn BrandSearchParamsCountry = "GN"
	BrandSearchParamsCountryGp BrandSearchParamsCountry = "GP"
	BrandSearchParamsCountryGq BrandSearchParamsCountry = "GQ"
	BrandSearchParamsCountryGr BrandSearchParamsCountry = "GR"
	BrandSearchParamsCountryGs BrandSearchParamsCountry = "GS"
	BrandSearchParamsCountryGt BrandSearchParamsCountry = "GT"
	BrandSearchParamsCountryGu BrandSearchParamsCountry = "GU"
	BrandSearchParamsCountryGw BrandSearchParamsCountry = "GW"
	BrandSearchParamsCountryGy BrandSearchParamsCountry = "GY"
	BrandSearchParamsCountryHk BrandSearchParamsCountry = "HK"
	BrandSearchParamsCountryHm BrandSearchParamsCountry = "HM"
	BrandSearchParamsCountryHn BrandSearchParamsCountry = "HN"
	BrandSearchParamsCountryHr BrandSearchParamsCountry = "HR"
	BrandSearchParamsCountryHt BrandSearchParamsCountry = "HT"
	BrandSearchParamsCountryHu BrandSearchParamsCountry = "HU"
	BrandSearchParamsCountryID BrandSearchParamsCountry = "ID"
	BrandSearchParamsCountryIe BrandSearchParamsCountry = "IE"
	BrandSearchParamsCountryIl BrandSearchParamsCountry = "IL"
	BrandSearchParamsCountryIm BrandSearchParamsCountry = "IM"
	BrandSearchParamsCountryIn BrandSearchParamsCountry = "IN"
	BrandSearchParamsCountryIo BrandSearchParamsCountry = "IO"
	BrandSearchParamsCountryIq BrandSearchParamsCountry = "IQ"
	BrandSearchParamsCountryIr BrandSearchParamsCountry = "IR"
	BrandSearchParamsCountryIs BrandSearchParamsCountry = "IS"
	BrandSearchParamsCountryIt BrandSearchParamsCountry = "IT"
	BrandSearchParamsCountryJe BrandSearchParamsCountry = "JE"
	BrandSearchParamsCountryJm BrandSearchParamsCountry = "JM"
	BrandSearchParamsCountryJo BrandSearchParamsCountry = "JO"
	BrandSearchParamsCountryJp BrandSearchParamsCountry = "JP"
	BrandSearchParamsCountryKe BrandSearchParamsCountry = "KE"
	BrandSearchParamsCountryKg BrandSearchParamsCountry = "KG"
	BrandSearchParamsCountryKh BrandSearchParamsCountry = "KH"
	BrandSearchParamsCountryKi BrandSearchParamsCountry = "KI"
	BrandSearchParamsCountryKm BrandSearchParamsCountry = "KM"
	BrandSearchParamsCountryKn BrandSearchParamsCountry = "KN"
	BrandSearchParamsCountryKp BrandSearchParamsCountry = "KP"
	BrandSearchParamsCountryKr BrandSearchParamsCountry = "KR"
	BrandSearchParamsCountryKw BrandSearchParamsCountry = "KW"
	BrandSearchParamsCountryKy BrandSearchParamsCountry = "KY"
	BrandSearchParamsCountryKz BrandSearchParamsCountry = "KZ"
	BrandSearchParamsCountryLa BrandSearchParamsCountry = "LA"
	BrandSearchParamsCountryLb BrandSearchParamsCountry = "LB"
	BrandSearchParamsCountryLc BrandSearchParamsCountry = "LC"
	BrandSearchParamsCountryLi BrandSearchParamsCountry = "LI"
	BrandSearchParamsCountryLk BrandSearchParamsCountry = "LK"
	BrandSearchParamsCountryLr BrandSearchParamsCountry = "LR"
	BrandSearchParamsCountryLs BrandSearchParamsCountry = "LS"
	BrandSearchParamsCountryLt BrandSearchParamsCountry = "LT"
	BrandSearchParamsCountryLu BrandSearchParamsCountry = "LU"
	BrandSearchParamsCountryLv BrandSearchParamsCountry = "LV"
	BrandSearchParamsCountryLy BrandSearchParamsCountry = "LY"
	BrandSearchParamsCountryMa BrandSearchParamsCountry = "MA"
	BrandSearchParamsCountryMc BrandSearchParamsCountry = "MC"
	BrandSearchParamsCountryMd BrandSearchParamsCountry = "MD"
	BrandSearchParamsCountryMe BrandSearchParamsCountry = "ME"
	BrandSearchParamsCountryMf BrandSearchParamsCountry = "MF"
	BrandSearchParamsCountryMg BrandSearchParamsCountry = "MG"
	BrandSearchParamsCountryMh BrandSearchParamsCountry = "MH"
	BrandSearchParamsCountryMk BrandSearchParamsCountry = "MK"
	BrandSearchParamsCountryMl BrandSearchParamsCountry = "ML"
	BrandSearchParamsCountryMm BrandSearchParamsCountry = "MM"
	BrandSearchParamsCountryMn BrandSearchParamsCountry = "MN"
	BrandSearchParamsCountryMo BrandSearchParamsCountry = "MO"
	BrandSearchParamsCountryMp BrandSearchParamsCountry = "MP"
	BrandSearchParamsCountryMq BrandSearchParamsCountry = "MQ"
	BrandSearchParamsCountryMr BrandSearchParamsCountry = "MR"
	BrandSearchParamsCountryMs BrandSearchParamsCountry = "MS"
	BrandSearchParamsCountryMt BrandSearchParamsCountry = "MT"
	BrandSearchParamsCountryMu BrandSearchParamsCountry = "MU"
	BrandSearchParamsCountryMv BrandSearchParamsCountry = "MV"
	BrandSearchParamsCountryMw BrandSearchParamsCountry = "MW"
	BrandSearchParamsCountryMx BrandSearchParamsCountry = "MX"
	BrandSearchParamsCountryMy BrandSearchParamsCountry = "MY"
	BrandSearchParamsCountryMz BrandSearchParamsCountry = "MZ"
	BrandSearchParamsCountryNa BrandSearchParamsCountry = "NA"
	BrandSearchParamsCountryNc BrandSearchParamsCountry = "NC"
	BrandSearchParamsCountryNe BrandSearchParamsCountry = "NE"
	BrandSearchParamsCountryNf BrandSearchParamsCountry = "NF"
	BrandSearchParamsCountryNg BrandSearchParamsCountry = "NG"
	BrandSearchParamsCountryNi BrandSearchParamsCountry = "NI"
	BrandSearchParamsCountryNl BrandSearchParamsCountry = "NL"
	BrandSearchParamsCountryNo BrandSearchParamsCountry = "NO"
	BrandSearchParamsCountryNp BrandSearchParamsCountry = "NP"
	BrandSearchParamsCountryNr BrandSearchParamsCountry = "NR"
	BrandSearchParamsCountryNu BrandSearchParamsCountry = "NU"
	BrandSearchParamsCountryNz BrandSearchParamsCountry = "NZ"
	BrandSearchParamsCountryOm BrandSearchParamsCountry = "OM"
	BrandSearchParamsCountryPa BrandSearchParamsCountry = "PA"
	BrandSearchParamsCountryPe BrandSearchParamsCountry = "PE"
	BrandSearchParamsCountryPf BrandSearchParamsCountry = "PF"
	BrandSearchParamsCountryPg BrandSearchParamsCountry = "PG"
	BrandSearchParamsCountryPh BrandSearchParamsCountry = "PH"
	BrandSearchParamsCountryPk BrandSearchParamsCountry = "PK"
	BrandSearchParamsCountryPl BrandSearchParamsCountry = "PL"
	BrandSearchParamsCountryPm BrandSearchParamsCountry = "PM"
	BrandSearchParamsCountryPn BrandSearchParamsCountry = "PN"
	BrandSearchParamsCountryPr BrandSearchParamsCountry = "PR"
	BrandSearchParamsCountryPs BrandSearchParamsCountry = "PS"
	BrandSearchParamsCountryPt BrandSearchParamsCountry = "PT"
	BrandSearchParamsCountryPw BrandSearchParamsCountry = "PW"
	BrandSearchParamsCountryPy BrandSearchParamsCountry = "PY"
	BrandSearchParamsCountryQa BrandSearchParamsCountry = "QA"
	BrandSearchParamsCountryRe BrandSearchParamsCountry = "RE"
	BrandSearchParamsCountryRo BrandSearchParamsCountry = "RO"
	BrandSearchParamsCountryRs BrandSearchParamsCountry = "RS"
	BrandSearchParamsCountryRu BrandSearchParamsCountry = "RU"
	BrandSearchParamsCountryRw BrandSearchParamsCountry = "RW"
	BrandSearchParamsCountrySa BrandSearchParamsCountry = "SA"
	BrandSearchParamsCountrySb BrandSearchParamsCountry = "SB"
	BrandSearchParamsCountrySc BrandSearchParamsCountry = "SC"
	BrandSearchParamsCountrySd BrandSearchParamsCountry = "SD"
	BrandSearchParamsCountrySe BrandSearchParamsCountry = "SE"
	BrandSearchParamsCountrySg BrandSearchParamsCountry = "SG"
	BrandSearchParamsCountrySh BrandSearchParamsCountry = "SH"
	BrandSearchParamsCountrySi BrandSearchParamsCountry = "SI"
	BrandSearchParamsCountrySj BrandSearchParamsCountry = "SJ"
	BrandSearchParamsCountrySk BrandSearchParamsCountry = "SK"
	BrandSearchParamsCountrySl BrandSearchParamsCountry = "SL"
	BrandSearchParamsCountrySm BrandSearchParamsCountry = "SM"
	BrandSearchParamsCountrySn BrandSearchParamsCountry = "SN"
	BrandSearchParamsCountrySo BrandSearchParamsCountry = "SO"
	BrandSearchParamsCountrySr BrandSearchParamsCountry = "SR"
	BrandSearchParamsCountrySS BrandSearchParamsCountry = "SS"
	BrandSearchParamsCountrySt BrandSearchParamsCountry = "ST"
	BrandSearchParamsCountrySv BrandSearchParamsCountry = "SV"
	BrandSearchParamsCountrySx BrandSearchParamsCountry = "SX"
	BrandSearchParamsCountrySy BrandSearchParamsCountry = "SY"
	BrandSearchParamsCountrySz BrandSearchParamsCountry = "SZ"
	BrandSearchParamsCountryTc BrandSearchParamsCountry = "TC"
	BrandSearchParamsCountryTd BrandSearchParamsCountry = "TD"
	BrandSearchParamsCountryTf BrandSearchParamsCountry = "TF"
	BrandSearchParamsCountryTg BrandSearchParamsCountry = "TG"
	BrandSearchParamsCountryTh BrandSearchParamsCountry = "TH"
	BrandSearchParamsCountryTj BrandSearchParamsCountry = "TJ"
	BrandSearchParamsCountryTk BrandSearchParamsCountry = "TK"
	BrandSearchParamsCountryTl BrandSearchParamsCountry = "TL"
	BrandSearchParamsCountryTm BrandSearchParamsCountry = "TM"
	BrandSearchParamsCountryTn BrandSearchParamsCountry = "TN"
	BrandSearchParamsCountryTo BrandSearchParamsCountry = "TO"
	BrandSearchParamsCountryTr BrandSearchParamsCountry = "TR"
	BrandSearchParamsCountryTt BrandSearchParamsCountry = "TT"
	BrandSearchParamsCountryTv BrandSearchParamsCountry = "TV"
	BrandSearchParamsCountryTw BrandSearchParamsCountry = "TW"
	BrandSearchParamsCountryTz BrandSearchParamsCountry = "TZ"
	BrandSearchParamsCountryUa BrandSearchParamsCountry = "UA"
	BrandSearchParamsCountryUg BrandSearchParamsCountry = "UG"
	BrandSearchParamsCountryUm BrandSearchParamsCountry = "UM"
	BrandSearchParamsCountryUs BrandSearchParamsCountry = "US"
	BrandSearchParamsCountryUy BrandSearchParamsCountry = "UY"
	BrandSearchParamsCountryUz BrandSearchParamsCountry = "UZ"
	BrandSearchParamsCountryVa BrandSearchParamsCountry = "VA"
	BrandSearchParamsCountryVc BrandSearchParamsCountry = "VC"
	BrandSearchParamsCountryVe BrandSearchParamsCountry = "VE"
	BrandSearchParamsCountryVg BrandSearchParamsCountry = "VG"
	BrandSearchParamsCountryVi BrandSearchParamsCountry = "VI"
	BrandSearchParamsCountryVn BrandSearchParamsCountry = "VN"
	BrandSearchParamsCountryVu BrandSearchParamsCountry = "VU"
	BrandSearchParamsCountryWf BrandSearchParamsCountry = "WF"
	BrandSearchParamsCountryWs BrandSearchParamsCountry = "WS"
	BrandSearchParamsCountryYe BrandSearchParamsCountry = "YE"
	BrandSearchParamsCountryYt BrandSearchParamsCountry = "YT"
	BrandSearchParamsCountryZa BrandSearchParamsCountry = "ZA"
	BrandSearchParamsCountryZm BrandSearchParamsCountry = "ZM"
	BrandSearchParamsCountryZw BrandSearchParamsCountry = "ZW"
)

// Only return brands with this primary language, such as `english` or `french`.
type BrandSearchParamsLanguage string

const (
	BrandSearchParamsLanguageAfrikaans      BrandSearchParamsLanguage = "afrikaans"
	BrandSearchParamsLanguageAlbanian       BrandSearchParamsLanguage = "albanian"
	BrandSearchParamsLanguageAmharic        BrandSearchParamsLanguage = "amharic"
	BrandSearchParamsLanguageArabic         BrandSearchParamsLanguage = "arabic"
	BrandSearchParamsLanguageArmenian       BrandSearchParamsLanguage = "armenian"
	BrandSearchParamsLanguageAssamese       BrandSearchParamsLanguage = "assamese"
	BrandSearchParamsLanguageAymara         BrandSearchParamsLanguage = "aymara"
	BrandSearchParamsLanguageAzeri          BrandSearchParamsLanguage = "azeri"
	BrandSearchParamsLanguageBasque         BrandSearchParamsLanguage = "basque"
	BrandSearchParamsLanguageBelarusian     BrandSearchParamsLanguage = "belarusian"
	BrandSearchParamsLanguageBengali        BrandSearchParamsLanguage = "bengali"
	BrandSearchParamsLanguageBosnian        BrandSearchParamsLanguage = "bosnian"
	BrandSearchParamsLanguageBulgarian      BrandSearchParamsLanguage = "bulgarian"
	BrandSearchParamsLanguageBurmese        BrandSearchParamsLanguage = "burmese"
	BrandSearchParamsLanguageCantonese      BrandSearchParamsLanguage = "cantonese"
	BrandSearchParamsLanguageCatalan        BrandSearchParamsLanguage = "catalan"
	BrandSearchParamsLanguageCebuano        BrandSearchParamsLanguage = "cebuano"
	BrandSearchParamsLanguageChinese        BrandSearchParamsLanguage = "chinese"
	BrandSearchParamsLanguageCorsican       BrandSearchParamsLanguage = "corsican"
	BrandSearchParamsLanguageCroatian       BrandSearchParamsLanguage = "croatian"
	BrandSearchParamsLanguageCzech          BrandSearchParamsLanguage = "czech"
	BrandSearchParamsLanguageDanish         BrandSearchParamsLanguage = "danish"
	BrandSearchParamsLanguageDutch          BrandSearchParamsLanguage = "dutch"
	BrandSearchParamsLanguageEnglish        BrandSearchParamsLanguage = "english"
	BrandSearchParamsLanguageEsperanto      BrandSearchParamsLanguage = "esperanto"
	BrandSearchParamsLanguageEstonian       BrandSearchParamsLanguage = "estonian"
	BrandSearchParamsLanguageFarsi          BrandSearchParamsLanguage = "farsi"
	BrandSearchParamsLanguageFijian         BrandSearchParamsLanguage = "fijian"
	BrandSearchParamsLanguageFinnish        BrandSearchParamsLanguage = "finnish"
	BrandSearchParamsLanguageFrench         BrandSearchParamsLanguage = "french"
	BrandSearchParamsLanguageGalician       BrandSearchParamsLanguage = "galician"
	BrandSearchParamsLanguageGeorgian       BrandSearchParamsLanguage = "georgian"
	BrandSearchParamsLanguageGerman         BrandSearchParamsLanguage = "german"
	BrandSearchParamsLanguageGreek          BrandSearchParamsLanguage = "greek"
	BrandSearchParamsLanguageGuarani        BrandSearchParamsLanguage = "guarani"
	BrandSearchParamsLanguageGujarati       BrandSearchParamsLanguage = "gujarati"
	BrandSearchParamsLanguageHaitianCreole  BrandSearchParamsLanguage = "haitian-creole"
	BrandSearchParamsLanguageHausa          BrandSearchParamsLanguage = "hausa"
	BrandSearchParamsLanguageHawaiian       BrandSearchParamsLanguage = "hawaiian"
	BrandSearchParamsLanguageHebrew         BrandSearchParamsLanguage = "hebrew"
	BrandSearchParamsLanguageHindi          BrandSearchParamsLanguage = "hindi"
	BrandSearchParamsLanguageHmong          BrandSearchParamsLanguage = "hmong"
	BrandSearchParamsLanguageHungarian      BrandSearchParamsLanguage = "hungarian"
	BrandSearchParamsLanguageIcelandic      BrandSearchParamsLanguage = "icelandic"
	BrandSearchParamsLanguageIgbo           BrandSearchParamsLanguage = "igbo"
	BrandSearchParamsLanguageIndonesian     BrandSearchParamsLanguage = "indonesian"
	BrandSearchParamsLanguageIrish          BrandSearchParamsLanguage = "irish"
	BrandSearchParamsLanguageItalian        BrandSearchParamsLanguage = "italian"
	BrandSearchParamsLanguageJapanese       BrandSearchParamsLanguage = "japanese"
	BrandSearchParamsLanguageJavanese       BrandSearchParamsLanguage = "javanese"
	BrandSearchParamsLanguageKannada        BrandSearchParamsLanguage = "kannada"
	BrandSearchParamsLanguageKazakh         BrandSearchParamsLanguage = "kazakh"
	BrandSearchParamsLanguageKhmer          BrandSearchParamsLanguage = "khmer"
	BrandSearchParamsLanguageKinyarwanda    BrandSearchParamsLanguage = "kinyarwanda"
	BrandSearchParamsLanguageKorean         BrandSearchParamsLanguage = "korean"
	BrandSearchParamsLanguageKurdish        BrandSearchParamsLanguage = "kurdish"
	BrandSearchParamsLanguageKyrgyz         BrandSearchParamsLanguage = "kyrgyz"
	BrandSearchParamsLanguageLao            BrandSearchParamsLanguage = "lao"
	BrandSearchParamsLanguageLatin          BrandSearchParamsLanguage = "latin"
	BrandSearchParamsLanguageLatvian        BrandSearchParamsLanguage = "latvian"
	BrandSearchParamsLanguageLingala        BrandSearchParamsLanguage = "lingala"
	BrandSearchParamsLanguageLithuanian     BrandSearchParamsLanguage = "lithuanian"
	BrandSearchParamsLanguageLuxembourgish  BrandSearchParamsLanguage = "luxembourgish"
	BrandSearchParamsLanguageMacedonian     BrandSearchParamsLanguage = "macedonian"
	BrandSearchParamsLanguageMalagasy       BrandSearchParamsLanguage = "malagasy"
	BrandSearchParamsLanguageMalay          BrandSearchParamsLanguage = "malay"
	BrandSearchParamsLanguageMalayalam      BrandSearchParamsLanguage = "malayalam"
	BrandSearchParamsLanguageMaltese        BrandSearchParamsLanguage = "maltese"
	BrandSearchParamsLanguageMaori          BrandSearchParamsLanguage = "maori"
	BrandSearchParamsLanguageMarathi        BrandSearchParamsLanguage = "marathi"
	BrandSearchParamsLanguageMongolian      BrandSearchParamsLanguage = "mongolian"
	BrandSearchParamsLanguageNepali         BrandSearchParamsLanguage = "nepali"
	BrandSearchParamsLanguageNorwegian      BrandSearchParamsLanguage = "norwegian"
	BrandSearchParamsLanguageOdia           BrandSearchParamsLanguage = "odia"
	BrandSearchParamsLanguageOromo          BrandSearchParamsLanguage = "oromo"
	BrandSearchParamsLanguagePashto         BrandSearchParamsLanguage = "pashto"
	BrandSearchParamsLanguagePidgin         BrandSearchParamsLanguage = "pidgin"
	BrandSearchParamsLanguagePolish         BrandSearchParamsLanguage = "polish"
	BrandSearchParamsLanguagePortuguese     BrandSearchParamsLanguage = "portuguese"
	BrandSearchParamsLanguagePunjabi        BrandSearchParamsLanguage = "punjabi"
	BrandSearchParamsLanguageQuechua        BrandSearchParamsLanguage = "quechua"
	BrandSearchParamsLanguageRomanian       BrandSearchParamsLanguage = "romanian"
	BrandSearchParamsLanguageRussian        BrandSearchParamsLanguage = "russian"
	BrandSearchParamsLanguageSamoan         BrandSearchParamsLanguage = "samoan"
	BrandSearchParamsLanguageScottishGaelic BrandSearchParamsLanguage = "scottish-gaelic"
	BrandSearchParamsLanguageSerbian        BrandSearchParamsLanguage = "serbian"
	BrandSearchParamsLanguageSesotho        BrandSearchParamsLanguage = "sesotho"
	BrandSearchParamsLanguageShona          BrandSearchParamsLanguage = "shona"
	BrandSearchParamsLanguageSindhi         BrandSearchParamsLanguage = "sindhi"
	BrandSearchParamsLanguageSinhala        BrandSearchParamsLanguage = "sinhala"
	BrandSearchParamsLanguageSlovak         BrandSearchParamsLanguage = "slovak"
	BrandSearchParamsLanguageSlovene        BrandSearchParamsLanguage = "slovene"
	BrandSearchParamsLanguageSomali         BrandSearchParamsLanguage = "somali"
	BrandSearchParamsLanguageSpanish        BrandSearchParamsLanguage = "spanish"
	BrandSearchParamsLanguageSundanese      BrandSearchParamsLanguage = "sundanese"
	BrandSearchParamsLanguageSwahili        BrandSearchParamsLanguage = "swahili"
	BrandSearchParamsLanguageSwedish        BrandSearchParamsLanguage = "swedish"
	BrandSearchParamsLanguageTagalog        BrandSearchParamsLanguage = "tagalog"
	BrandSearchParamsLanguageTajik          BrandSearchParamsLanguage = "tajik"
	BrandSearchParamsLanguageTamil          BrandSearchParamsLanguage = "tamil"
	BrandSearchParamsLanguageTatar          BrandSearchParamsLanguage = "tatar"
	BrandSearchParamsLanguageTelugu         BrandSearchParamsLanguage = "telugu"
	BrandSearchParamsLanguageThai           BrandSearchParamsLanguage = "thai"
	BrandSearchParamsLanguageTibetan        BrandSearchParamsLanguage = "tibetan"
	BrandSearchParamsLanguageTigrinya       BrandSearchParamsLanguage = "tigrinya"
	BrandSearchParamsLanguageTongan         BrandSearchParamsLanguage = "tongan"
	BrandSearchParamsLanguageTswana         BrandSearchParamsLanguage = "tswana"
	BrandSearchParamsLanguageTurkish        BrandSearchParamsLanguage = "turkish"
	BrandSearchParamsLanguageTurkmen        BrandSearchParamsLanguage = "turkmen"
	BrandSearchParamsLanguageUkrainian      BrandSearchParamsLanguage = "ukrainian"
	BrandSearchParamsLanguageUrdu           BrandSearchParamsLanguage = "urdu"
	BrandSearchParamsLanguageUyghur         BrandSearchParamsLanguage = "uyghur"
	BrandSearchParamsLanguageUzbek          BrandSearchParamsLanguage = "uzbek"
	BrandSearchParamsLanguageVietnamese     BrandSearchParamsLanguage = "vietnamese"
	BrandSearchParamsLanguageWelsh          BrandSearchParamsLanguage = "welsh"
	BrandSearchParamsLanguageWolof          BrandSearchParamsLanguage = "wolof"
	BrandSearchParamsLanguageXhosa          BrandSearchParamsLanguage = "xhosa"
	BrandSearchParamsLanguageYiddish        BrandSearchParamsLanguage = "yiddish"
	BrandSearchParamsLanguageYoruba         BrandSearchParamsLanguage = "yoruba"
	BrandSearchParamsLanguageZulu           BrandSearchParamsLanguage = "zulu"
)
