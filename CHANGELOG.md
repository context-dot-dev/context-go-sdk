# Changelog

## [2.70.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.69.2...v2.70.0) (2026-12-31)


### Features

* **scrape:** add opt-in Amazon product ad retries and a search keyword ([#5138](https://github.com/context-dot-dev/context-go-sdk/issues/5138)) ([69d9fac](https://github.com/context-dot-dev/context-go-sdk/commit/69d9facf8dc6d7d7d1c21c70aee6f4c56141f072))

## [2.69.2](https://github.com/context-dot-dev/context-go-sdk/compare/v2.69.1...v2.69.2) (2026-12-29)


### Bug Fixes

* **amazon:** fetch product pages on Amazon's mobile path and keep ZIP retries localized ([#4926](https://github.com/context-dot-dev/context-go-sdk/issues/4926)) ([5f0bc62](https://github.com/context-dot-dev/context-go-sdk/commit/5f0bc62285a5bd12f8f7fd39648c8fcd7577255a))

## [2.69.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.69.0...v2.69.1) (2026-12-28)


### Bug Fixes

* **scrape:** report ShopGoodwill shipping quoted at checkout as null ([93008b5](https://github.com/context-dot-dev/context-go-sdk/commit/93008b53820e0994665333d318729d8a096055f8))


### Refactors

* **scrape:** reuse positiveOrNull for ShopGoodwill shipping ([93008b5](https://github.com/context-dot-dev/context-go-sdk/commit/93008b53820e0994665333d318729d8a096055f8))

## [2.69.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.68.0...v2.69.0) (2026-12-28)


### Features

* **scrape:** return and bill requested captures after failed actions ([#4862](https://github.com/context-dot-dev/context-go-sdk/issues/4862)) ([ce8a013](https://github.com/context-dot-dev/context-go-sdk/commit/ce8a0138eb14478884e4a6f2d71dd8a6de8f63ed))

## [2.68.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.67.0...v2.68.0) (2026-12-27)


### Features

* **scrape:** add farfetch-product and farfetch-search prebuilt parsers ([b45be8d](https://github.com/context-dot-dev/context-go-sdk/commit/b45be8d2fe8f5cfb8dad6a5dab777da3bc9dc8f3))
* **scrape:** add goat-product and goat-search prebuilt parsers ([9df9cb3](https://github.com/context-dot-dev/context-go-sdk/commit/9df9cb39e42f7adbff99da4d5603839852c23531))
* **scrape:** add poshmark-listing and poshmark-search prebuilt parsers ([0e66365](https://github.com/context-dot-dev/context-go-sdk/commit/0e66365856fbb7b38da57a0deae77a2e3d137395))
* **scrape:** add shopgoodwill-item and shopgoodwill-search prebuilt parsers ([9df9cb3](https://github.com/context-dot-dev/context-go-sdk/commit/9df9cb39e42f7adbff99da4d5603839852c23531))
* **scrape:** add stockx-product and stockx-search prebuilt parsers ([b45be8d](https://github.com/context-dot-dev/context-go-sdk/commit/b45be8d2fe8f5cfb8dad6a5dab777da3bc9dc8f3))
* **scrape:** add the eBay listing parser after the other marketplace parsers ([b45be8d](https://github.com/context-dot-dev/context-go-sdk/commit/b45be8d2fe8f5cfb8dad6a5dab777da3bc9dc8f3))
* **scrape:** add the ebay-search parser for eBay result pages ([c222d1a](https://github.com/context-dot-dev/context-go-sdk/commit/c222d1adc14cca4e3b0f88348b1f5328f63cf847))
* **scrape:** support amazon.co.jp in the Amazon search and product parsers ([#4823](https://github.com/context-dot-dev/context-go-sdk/issues/4823)) ([050649f](https://github.com/context-dot-dev/context-go-sdk/commit/050649f6623c4ad9a1dc2521c57dbfabb4b84266))


### Refactors

* **crawler:** preserve external link admission across scheduler partitions ([050649f](https://github.com/context-dot-dev/context-go-sdk/commit/050649f6623c4ad9a1dc2521c57dbfabb4b84266))
* **crawler:** retain scheduler limits with playback transitions ([050649f](https://github.com/context-dot-dev/context-go-sdk/commit/050649f6623c4ad9a1dc2521c57dbfabb4b84266))
* **infra:** integrate the crawler external link changes ([050649f](https://github.com/context-dot-dev/context-go-sdk/commit/050649f6623c4ad9a1dc2521c57dbfabb4b84266))
* **infra:** read scheduler runs from the selected workload ([050649f](https://github.com/context-dot-dev/context-go-sdk/commit/050649f6623c4ad9a1dc2521c57dbfabb4b84266))

## [2.67.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.66.0...v2.67.0) (2026-12-25)


### Features

* **web-search:** return each result's publication date as published_at ([#4468](https://github.com/context-dot-dev/context-go-sdk/issues/4468)) ([d524c57](https://github.com/context-dot-dev/context-go-sdk/commit/d524c5742d1fb5a6dcbeed09eb8f057cd3d94eda))


### Documentation

* **scholar:** name the sources searched by abstract only ([#4031](https://github.com/context-dot-dev/context-go-sdk/issues/4031)) ([845b84c](https://github.com/context-dot-dev/context-go-sdk/commit/845b84cb2501c2f47e81b0106b0eca73b8089c2e))

## [2.66.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.65.0...v2.66.0) (2026-12-23)


### Features

* **swarm:** distribute search results and reuse equivalent scrapes across agents ([#4245](https://github.com/context-dot-dev/context-go-sdk/issues/4245)) ([76dba84](https://github.com/context-dot-dev/context-go-sdk/commit/76dba84db8bdd034f008d712a156f0bcd4323b40))

## [2.65.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.64.0...v2.65.0) (2026-12-22)


### Features

* **scrape:** return supported keyless formats on opt-in mixed requests ([40440d4](https://github.com/context-dot-dev/context-go-sdk/commit/40440d41ef4ff6e28de7a953a2f0838523a1183b))


### Bug Fixes

* **api:** keep keyless guidance additive for existing error clients ([40440d4](https://github.com/context-dot-dev/context-go-sdk/commit/40440d41ef4ff6e28de7a953a2f0838523a1183b))
* **keyless:** distinguish daily exhaustion from temporary 429s across the API and edge ([40440d4](https://github.com/context-dot-dev/context-go-sdk/commit/40440d41ef4ff6e28de7a953a2f0838523a1183b))

## [2.64.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.63.1...v2.64.0) (2026-12-22)


### Features

* **api:** allow browser actions, login profiles and prefetch on PAYG ([#4349](https://github.com/context-dot-dev/context-go-sdk/issues/4349)) ([713e6d0](https://github.com/context-dot-dev/context-go-sdk/commit/713e6d095e5a2dbe5f68bada57cb99bf582910c6))
* **batch:** add scraped_at to every batch result row ([#4388](https://github.com/context-dot-dev/context-go-sdk/issues/4388)) ([713e6d0](https://github.com/context-dot-dev/context-go-sdk/commit/713e6d095e5a2dbe5f68bada57cb99bf582910c6))


### Chores

* **crawler:** reconcile worker writes with shared Parquet rules ([713e6d0](https://github.com/context-dot-dev/context-go-sdk/commit/713e6d095e5a2dbe5f68bada57cb99bf582910c6))

## [2.63.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.63.0...v2.63.1) (2026-12-19)


### Documentation

* center README badges and reorder social links ([84560a9](https://github.com/context-dot-dev/context-go-sdk/commit/84560a9e66eaefbef55b9d4f101b6f9660f99f38))
* fit all three README links on narrow mobile screens ([7e7dfec](https://github.com/context-dot-dev/context-go-sdk/commit/7e7dfec9318633397e1f3ebd724c77ac47ff3dba))
* refresh README badges and add Context.dev and social links ([5e1573e](https://github.com/context-dot-dev/context-go-sdk/commit/5e1573eb7140d5a48bfc86ac0565dd213845cfb6))

## [2.63.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.62.2...v2.63.0) (2026-12-19)


### Features

* **batch:** publish S3 delivery and organization defaults in OpenAPI and SDKs ([#4265](https://github.com/context-dot-dev/context-go-sdk/issues/4265)) ([2346dfe](https://github.com/context-dot-dev/context-go-sdk/commit/2346dfe0d4b8a98247191e3529befc79e1202d05))
* **batch:** support S3 delivery and organization defaults ([5347ba3](https://github.com/context-dot-dev/context-go-sdk/commit/5347ba3543e83a3b78802dfd9b964bcfc94a23e5))
* **scrape:** return every ad on amazon search pages with Amazon's ad, campaign and advertiser IDs ([#4246](https://github.com/context-dot-dev/context-go-sdk/issues/4246)) ([2346dfe](https://github.com/context-dot-dev/context-go-sdk/commit/2346dfe0d4b8a98247191e3529befc79e1202d05))

## [2.62.2](https://github.com/context-dot-dev/context-go-sdk/compare/v2.62.1...v2.62.2) (2026-12-19)


### Documentation

* adopt the TypeScript README format and license the SDK under MIT ([fcd29cf](https://github.com/context-dot-dev/context-go-sdk/commit/fcd29cf7844e234d3fcbb52e2a70af0fd71fbc48))
* direct security reports to security@context.dev ([03fdfdf](https://github.com/context-dot-dev/context-go-sdk/commit/03fdfdfa7b90eabea8a4bb0d090e5a6c663cb251))
* show Go deadlines, typed errors and optional request fields ([faf7a8c](https://github.com/context-dot-dev/context-go-sdk/commit/faf7a8cd1aa4a315b118f19ed0db7a337d06ef3a))

## [2.62.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.62.0...v2.62.1) (2026-12-19)


### Documentation

* update the Context.dev Go SDK README banner ([ad960f6](https://github.com/context-dot-dev/context-go-sdk/commit/ad960f65c90c06e4a0a76afbb0c8e7a18aa51f3a))

## [2.62.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.61.1...v2.62.0) (2026-12-19)


### Features

* **api:** enable burst concurrency at signup and charge 2× for burst requests ([#4243](https://github.com/context-dot-dev/context-go-sdk/issues/4243)) ([2651328](https://github.com/context-dot-dev/context-go-sdk/commit/2651328bf92372d951632fbd7bbfc4546785143b))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-bestsellers ([#4170](https://github.com/context-dot-dev/context-go-sdk/issues/4170)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-pricing ([#4167](https://github.com/context-dot-dev/context-go-sdk/issues/4167)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-product ([#4161](https://github.com/context-dot-dev/context-go-sdk/issues/4161)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-reviews ([#4171](https://github.com/context-dot-dev/context-go-sdk/issues/4171)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-search ([#4160](https://github.com/context-dot-dev/context-go-sdk/issues/4160)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** support amazon.ca, amazon.co.uk, and amazon.de on amazon-seller ([#4172](https://github.com/context-dot-dev/context-go-sdk/issues/4172)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))


### Bug Fixes

* **reddit:** build reddit-user profiles without the about endpoint Reddit now refuses ([#4155](https://github.com/context-dot-dev/context-go-sdk/issues/4155)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** read google play apps missing from the requested storefront from another one ([#4156](https://github.com/context-dot-dev/context-go-sdk/issues/4156)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))
* **scrape:** return amazon search html, report ads from paid results, and rotate checkpointed sessions ([#4148](https://github.com/context-dot-dev/context-go-sdk/issues/4148)) ([84a642b](https://github.com/context-dot-dev/context-go-sdk/commit/84a642b527a42e0e661fe2b616a2fc9a3716cb58))

## [2.61.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.61.0...v2.61.1) (2026-12-18)


### Bug Fixes

* **search:** improve quoted and OR queries, publication dates and company news ([#4190](https://github.com/context-dot-dev/context-go-sdk/issues/4190)) ([61a7d0d](https://github.com/context-dot-dev/context-go-sdk/commit/61a7d0d01793564981156cb74808786db963adba))

## [2.61.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.60.1...v2.61.0) (2026-12-17)


### Features

* **news:** allow seven more publisher countries in search ([#4134](https://github.com/context-dot-dev/context-go-sdk/issues/4134)) ([e57100c](https://github.com/context-dot-dev/context-go-sdk/commit/e57100c61a2706399852e977be50ac48c8767084))


### Chores

* **ml:** merge main and use shared TEI authentication for Modal ingestion ([e57100c](https://github.com/context-dot-dev/context-go-sdk/commit/e57100c61a2706399852e977be50ac48c8767084))


### Refactors

* **scholar:** keep the ingestion deployment separate in the shared Modal script ([e57100c](https://github.com/context-dot-dev/context-go-sdk/commit/e57100c61a2706399852e977be50ac48c8767084))

## [2.60.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.60.0...v2.60.1) (2026-12-17)


### Bug Fixes

* **scrape:** compare short Doxygen pages beside large menus ([#4126](https://github.com/context-dot-dev/context-go-sdk/issues/4126)) ([8881b03](https://github.com/context-dot-dev/context-go-sdk/commit/8881b03348cac676853ca6e81589a9f18de5ebfc))

## [2.60.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.59.0...v2.60.0) (2026-12-17)


### Features

* **scrape:** add amazon-bestsellers parser for ranked category lists ([#4108](https://github.com/context-dot-dev/context-go-sdk/issues/4108)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))
* **scrape:** add amazon-pricing parser for every seller offer on a product ([#4087](https://github.com/context-dot-dev/context-go-sdk/issues/4087)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))
* **scrape:** add amazon-product parser with ZIP-localized delivery ([#4084](https://github.com/context-dot-dev/context-go-sdk/issues/4084)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))
* **scrape:** add amazon-reviews parser for rating histogram and review insights ([#4110](https://github.com/context-dot-dev/context-go-sdk/issues/4110)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))
* **scrape:** add amazon-search parser with ZIP targeting and full sponsored results ([#4083](https://github.com/context-dot-dev/context-go-sdk/issues/4083)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))
* **scrape:** add amazon-seller parser for seller profiles ([#4109](https://github.com/context-dot-dev/context-go-sdk/issues/4109)) ([7b18c8f](https://github.com/context-dot-dev/context-go-sdk/commit/7b18c8fbfb254d70e1956e18790dea2632988900))

## [2.59.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.58.0...v2.59.0) (2026-12-17)


### Features

* **brand:** return the site's favicon from POST /v1/brand ([#4088](https://github.com/context-dot-dev/context-go-sdk/issues/4088)) ([6312290](https://github.com/context-dot-dev/context-go-sdk/commit/6312290411033820ce96379cc22899f074360d70))


### Documentation

* **openapi:** rewrite public API descriptions for customers ([#4092](https://github.com/context-dot-dev/context-go-sdk/issues/4092)) ([c09abc1](https://github.com/context-dot-dev/context-go-sdk/commit/c09abc165d50b51fc5b7c84dee50081e9260ea9e))

## [2.58.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.57.0...v2.58.0) (2026-12-16)


### Features

* **brand:** add POST /brand returning a brand with its styleguide ([#4038](https://github.com/context-dot-dev/context-go-sdk/issues/4038)) ([dbe9bae](https://github.com/context-dot-dev/context-go-sdk/commit/dbe9bae3bff92f9dfdce6cec923f72f86865f7f6))

## [2.57.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.56.1...v2.57.0) (2026-12-15)


### Features

* **search:** add POST /search for web, news, scholar, people and companies ([#4024](https://github.com/context-dot-dev/context-go-sdk/issues/4024)) ([200b189](https://github.com/context-dot-dev/context-go-sdk/commit/200b1899edb9248cc0efe8ea265265f9d5eba793))

## [2.56.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.56.0...v2.56.1) (2026-12-15)


### Refactors

* **parse:** declare each parse format once and derive the extension, MIME and response-type tables from it ([#4007](https://github.com/context-dot-dev/context-go-sdk/issues/4007)) ([d0d954b](https://github.com/context-dot-dev/context-go-sdk/commit/d0d954b0d4917b25ed579afbc19866a4189585ef))

## [2.56.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.55.1...v2.56.0) (2026-12-14)


### Features

* **web-urls:** serve a site's URL list from a shared cache with maxAgeMs ([#3965](https://github.com/context-dot-dev/context-go-sdk/issues/3965)) ([e2d7e7d](https://github.com/context-dot-dev/context-go-sdk/commit/e2d7e7de88c9717376782252aa4e1c75b700eef6))

## [2.55.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.55.0...v2.55.1) (2026-12-13)


### Bug Fixes

* **news:** reject probable epoch-second date filters ([#3912](https://github.com/context-dot-dev/context-go-sdk/issues/3912)) ([0003e1d](https://github.com/context-dot-dev/context-go-sdk/commit/0003e1dce9e58a7dd3aa6f1a7f3d01f5fe3bfee1))


### Documentation

* **web-search:** clarify highlights use the search query ([#3925](https://github.com/context-dot-dev/context-go-sdk/issues/3925)) ([5379b76](https://github.com/context-dot-dev/context-go-sdk/commit/5379b76f4bada24ea7f64415313d0ffea49b4da1))

## [2.55.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.54.0...v2.55.0) (2026-12-12)


### Features

* **scrape:** choose which checks decide whether a page changed ([#3891](https://github.com/context-dot-dev/context-go-sdk/issues/3891)) ([cb64970](https://github.com/context-dot-dev/context-go-sdk/commit/cb649700c4c12b465338dcb29fd5615f7ebd5a61))

## [2.54.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.53.0...v2.54.0) (2026-12-11)


### Features

* **scrape:** report whether a page changed since the last scrape ([#3867](https://github.com/context-dot-dev/context-go-sdk/issues/3867)) ([e06578f](https://github.com/context-dot-dev/context-go-sdk/commit/e06578fc2b9417a493313235b6da85a6c4ffe2d4))

## [2.53.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.52.0...v2.53.0) (2026-12-11)


### Features

* **scrape:** return background network responses matching URL patterns ([#3859](https://github.com/context-dot-dev/context-go-sdk/issues/3859)) ([a4096b0](https://github.com/context-dot-dev/context-go-sdk/commit/a4096b0c78a647cb3be89dfdf04ee8304ef72a2a))

## [2.52.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.51.0...v2.52.0) (2026-12-11)


### Features

* **scrape:** report whether markdown was published by the site or converted from html ([#3819](https://github.com/context-dot-dev/context-go-sdk/issues/3819)) ([ff7d2de](https://github.com/context-dot-dev/context-go-sdk/commit/ff7d2dec245007b28978d0007c963cb9fd3b2cd8))

## [2.51.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.50.2...v2.51.0) (2026-12-09)


### Features

* **parse:** describe pdf charts, diagrams and pictures with a vision model on request ([#3806](https://github.com/context-dot-dev/context-go-sdk/issues/3806)) ([39e0345](https://github.com/context-dot-dev/context-go-sdk/commit/39e03453c2761f1e0310a631dceb32349ceba0e4))

## [2.50.2](https://github.com/context-dot-dev/context-go-sdk/compare/v2.50.1...v2.50.2) (2026-12-09)


### Bug Fixes

* **parse:** ocr pdf pages whose text layer is garbage and add forceOcr ([#3766](https://github.com/context-dot-dev/context-go-sdk/issues/3766)) ([67fee51](https://github.com/context-dot-dev/context-go-sdk/commit/67fee515dc36c09855d5e9e92612f6fadbeff9b0))

## [2.50.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.50.0...v2.50.1) (2026-12-08)


### Bug Fixes

* **scrape:** fail and stop billing scrapes whose browser actions did not apply ([#3721](https://github.com/context-dot-dev/context-go-sdk/issues/3721)) ([de8bc2b](https://github.com/context-dot-dev/context-go-sdk/commit/de8bc2b9b805d022c3a90a04437a01b50407239e))

## [2.50.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.49.0...v2.50.0) (2026-12-07)


### Features

* agent-friendly keyless refusals, default scrape formats, optional auth in the spec ([#3529](https://github.com/context-dot-dev/context-go-sdk/issues/3529)) ([c0e9306](https://github.com/context-dot-dev/context-go-sdk/commit/c0e9306654f9b41603a63f2fab73076f06e7f346))
* **answers:** limit research to listed sources with controls ([#3252](https://github.com/context-dot-dev/context-go-sdk/issues/3252)) ([55fa40f](https://github.com/context-dot-dev/context-go-sdk/commit/55fa40fe6d443810f4c5709cd4087ac090a89ea9))
* **batch:** add follow, scrape and exclude crawl rules ([#3244](https://github.com/context-dot-dev/context-go-sdk/issues/3244)) ([1db9dda](https://github.com/context-dot-dev/context-go-sdk/commit/1db9dda751a2810bf5aacbfa159cee7f876330c3))
* **crawl:** say why a crawled page failed ([#3130](https://github.com/context-dot-dev/context-go-sdk/issues/3130)) ([94864a9](https://github.com/context-dot-dev/context-go-sdk/commit/94864a9ff8ed5b9fd7775584802e37e078f286e0))
* **feedback:** add bad_brand feedback category ([#3136](https://github.com/context-dot-dev/context-go-sdk/issues/3136)) ([6178c16](https://github.com/context-dot-dev/context-go-sdk/commit/6178c1627f5c90d33ba2a8afcb8687b0dc7a6c19))
* **monitors:** filter monitor credit usage by tag ([#3077](https://github.com/context-dot-dev/context-go-sdk/issues/3077)) ([b255ba1](https://github.com/context-dot-dev/context-go-sdk/commit/b255ba1544b50323b3ba631bddd6cdd651851558))
* **people:** add explicit filter search to people search ([#3354](https://github.com/context-dot-dev/context-go-sdk/issues/3354)) ([95e9980](https://github.com/context-dot-dev/context-go-sdk/commit/95e99807a68b29e2f4e91baae881077bd6b996d1))
* **scholar:** add POST /scholar/search endpoint ([#2997](https://github.com/context-dot-dev/context-go-sdk/issues/2997)) ([15f62d5](https://github.com/context-dot-dev/context-go-sdk/commit/15f62d5ed4f9e3948cda8f8449a85576f98209aa))
* **scrape:** accept includeFrames auto and make it the default ([#3280](https://github.com/context-dot-dev/context-go-sdk/issues/3280)) ([47ed1f5](https://github.com/context-dot-dev/context-go-sdk/commit/47ed1f5cd1543e230646871b31b3b884b761c64a))
* **scrape:** accept the caller's own proxy as customProxy ([#3356](https://github.com/context-dot-dev/context-go-sdk/issues/3356)) ([e3ef7c9](https://github.com/context-dot-dev/context-go-sdk/commit/e3ef7c9bd4f323ed513eed7ddcc7308b52f5aac0))
* **scrape:** add a car-rental-locations parser for avis and budget branches ([#3021](https://github.com/context-dot-dev/context-go-sdk/issues/3021)) ([7ca773f](https://github.com/context-dot-dev/context-go-sdk/commit/7ca773f32c71743b49ea4c699e1ff1cdd7da5b72))
* **scrape:** fetch through customProxy on map URLs, crawl and unified batches ([#3407](https://github.com/context-dot-dev/context-go-sdk/issues/3407)) ([78c8b3e](https://github.com/context-dot-dev/context-go-sdk/commit/78c8b3ebca67fe29bf66ab0fb7ba4ef3c4a17285))
* **scrape:** include price and availability on product variants ([#3113](https://github.com/context-dot-dev/context-go-sdk/issues/3113)) ([94864a9](https://github.com/context-dot-dev/context-go-sdk/commit/94864a9ff8ed5b9fd7775584802e37e078f286e0))
* **scrape:** return the URL a blocked scrape reached ([#3365](https://github.com/context-dot-dev/context-go-sdk/issues/3365)) ([dba0dcd](https://github.com/context-dot-dev/context-go-sdk/commit/dba0dcdb1fa803937f8b4fbf5dde2493d6b84927))


### Bug Fixes

* **access-policies:** tell callers to drop `policies` when the feature is off ([#3090](https://github.com/context-dot-dev/context-go-sdk/issues/3090)) ([9974144](https://github.com/context-dot-dev/context-go-sdk/commit/9974144836d961833cf44360d31b69999e65a891))
* **answers:** flag list items that came back unresearched and send incomplete answers back once ([#3145](https://github.com/context-dot-dev/context-go-sdk/issues/3145)) ([b1b183a](https://github.com/context-dot-dev/context-go-sdk/commit/b1b183a53997b707d15c7a599a4e2cc0dfc47047))
* **batch:** list every batch and remove shouldIncludeUnified ([#3322](https://github.com/context-dot-dev/context-go-sdk/issues/3322)) ([0e537f2](https://github.com/context-dot-dev/context-go-sdk/commit/0e537f2bd2068ca8cc43ccad8c3ef15d0c8929f8))
* **brand:** rename country_gl to country and CountryGL to LowercaseCountryCode ([#3326](https://github.com/context-dot-dev/context-go-sdk/issues/3326)) ([0e8fa7c](https://github.com/context-dot-dev/context-go-sdk/commit/0e8fa7c0f36d2afee46df171685278063ea944c7))
* **google-maps:** search from the URL's country, merge two draws, and read the real primary category ([#3158](https://github.com/context-dot-dev/context-go-sdk/issues/3158)) ([681c012](https://github.com/context-dot-dev/context-go-sdk/commit/681c01289dc6b5667a4f49f5de6f96eee8d93aff))
* **instagram:** stop reporting the embed's view count as a reel's plays ([#3638](https://github.com/context-dot-dev/context-go-sdk/issues/3638)) ([cb71799](https://github.com/context-dot-dev/context-go-sdk/commit/cb71799ac38f739fc934fb38cd7d3472f636cbf8))
* **monitors:** report when an extract baseline's data was extracted as its captured_at ([#3617](https://github.com/context-dot-dev/context-go-sdk/issues/3617)) ([ac8f9f9](https://github.com/context-dot-dev/context-go-sdk/commit/ac8f9f97e69d296bcb99e314b87dc96b236af668))
* **scrape:** read google play ratings from the storefront that offers the app ([#3084](https://github.com/context-dot-dev/context-go-sdk/issues/3084)) ([b255ba1](https://github.com/context-dot-dev/context-go-sdk/commit/b255ba1544b50323b3ba631bddd6cdd651851558))
* **scrape:** stop publishing parser-specific sort and limit defaults ([#3598](https://github.com/context-dot-dev/context-go-sdk/issues/3598)) ([409dfb9](https://github.com/context-dot-dev/context-go-sdk/commit/409dfb9ca88ae6303bacbf6c5e856bd7176182f3))
* **web-search:** explain why a result's page content is missing ([#3074](https://github.com/context-dot-dev/context-go-sdk/issues/3074)) ([f610077](https://github.com/context-dot-dev/context-go-sdk/commit/f6100775a7165fd31632c62cd3988a1dd1202eb3))


### Chores

* **scrape:** describe customProxy port, username and password ([#3375](https://github.com/context-dot-dev/context-go-sdk/issues/3375)) ([adab225](https://github.com/context-dot-dev/context-go-sdk/commit/adab2259bbe915bd758de8d9d2e5fe0ee1bcb642))
* **scrape:** remove the car-rental parsers ([#3681](https://github.com/context-dot-dev/context-go-sdk/issues/3681)) ([6a03ffa](https://github.com/context-dot-dev/context-go-sdk/commit/6a03ffad5cb61cfee62b0c8822ca562bd734da66))


### Documentation

* **answers:** state the 2000-character task limit in its description ([#3137](https://github.com/context-dot-dev/context-go-sdk/issues/3137)) ([6178c16](https://github.com/context-dot-dev/context-go-sdk/commit/6178c1627f5c90d33ba2a8afcb8687b0dc7a6c19))
* **openapi:** hide superseded inputs and document missing 403 and 402 responses ([#3323](https://github.com/context-dot-dev/context-go-sdk/issues/3323)) ([c7c442d](https://github.com/context-dot-dev/context-go-sdk/commit/c7c442d20c7ebde05c964b796e54a2008d554213))
* **openapi:** rewrite public reference copy and normalize field order ([#3325](https://github.com/context-dot-dev/context-go-sdk/issues/3325)) ([198710b](https://github.com/context-dot-dev/context-go-sdk/commit/198710ba22dbe28582fdc3d52193f4274174ac92))
* **scrape:** describe how many places a google-maps search returns ([#3603](https://github.com/context-dot-dev/context-go-sdk/issues/3603)) ([8c73c9c](https://github.com/context-dot-dev/context-go-sdk/commit/8c73c9cc6c50ccc3fb4356f32ac731f3fe0448ce))
* **scrape:** describe late scrape outputs as per-output REQUEST_TIMEOUT in a 200 ([#3080](https://github.com/context-dot-dev/context-go-sdk/issues/3080)) ([318cb63](https://github.com/context-dot-dev/context-go-sdk/commit/318cb63154c6f34bedd1311657c8a13a69cb45ab))
* **scrape:** say instagram-profile business fields are null signed out ([#3640](https://github.com/context-dot-dev/context-go-sdk/issues/3640)) ([5af103d](https://github.com/context-dot-dev/context-go-sdk/commit/5af103da8428deedb260858b14b75e817e6be060))
* **scrape:** stop promising tiktok-feed search URLs and exact video counts ([#3633](https://github.com/context-dot-dev/context-go-sdk/issues/3633)) ([b5dcff4](https://github.com/context-dot-dev/context-go-sdk/commit/b5dcff494e82577d3412c283e94e0e0d6072e369))

## [2.49.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.48.0...v2.49.0) (2026-11-17)


### Features

* **billing:** report plan facts in usage and limit errors ([#2897](https://github.com/context-dot-dev/context-go-sdk/issues/2897)) ([855f99c](https://github.com/context-dot-dev/context-go-sdk/commit/855f99c4d3e363e670883e542da039978af53e8f))


### Chores

* run release-please centrally from brand-dev-server ([9d8a01d](https://github.com/context-dot-dev/context-go-sdk/commit/9d8a01de27a6b34f260e670d7001aa54337c0279))


### Documentation

* **scrape:** mention transcripts on the Markdown format ([#2903](https://github.com/context-dot-dev/context-go-sdk/issues/2903)) ([855f99c](https://github.com/context-dot-dev/context-go-sdk/commit/855f99c4d3e363e670883e542da039978af53e8f))

## [2.48.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.47.0...v2.48.0) (2026-11-12)


### Features

* **zdr:** accept zero data retention on people search and company search ([#2852](https://github.com/context-dot-dev/context-go-sdk/issues/2852)) ([c871bc5](https://github.com/context-dot-dev/context-go-sdk/commit/c871bc58a30d3d189a722b8c77e4af0bdd268671))

## [2.47.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.46.0...v2.47.0) (2026-11-09)


### Features

* **parse:** support WARC archives in parsing and scraping ([#2761](https://github.com/context-dot-dev/context-go-sdk/issues/2761)) ([6538548](https://github.com/context-dot-dev/context-go-sdk/commit/65385482af8d59c2650daf94be2d5da210116006))

## [2.46.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.45.0...v2.46.0) (2026-11-09)


### Features

* **batches:** let sitemap crawls choose which paths count as non-pages ([#2796](https://github.com/context-dot-dev/context-go-sdk/issues/2796)) ([263367e](https://github.com/context-dot-dev/context-go-sdk/commit/263367e934cf0efd6397b221564e8dc03ccd1c5f))

## [2.45.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.44.0...v2.45.0) (2026-11-08)


### Features

* **batch:** raise batch submissions to 2,500 per minute per organization ([#2734](https://github.com/context-dot-dev/context-go-sdk/issues/2734)) ([114d601](https://github.com/context-dot-dev/context-go-sdk/commit/114d60168c4e0f6d347ed03cf1a9e9dc8a6cbfbb))

## [2.44.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.43.1...v2.44.0) (2026-11-07)


### Features

* **batch:** accept lightweight submissions and queue pending work ([#2683](https://github.com/context-dot-dev/context-go-sdk/issues/2683)) ([da43b61](https://github.com/context-dot-dev/context-go-sdk/commit/da43b613229253f5381a58a021db1faa9e0ad69b))

## [2.43.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.43.0...v2.43.1) (2026-11-05)


### Documentation

* **logs:** say that a request log appears a few seconds after the request ([#2564](https://github.com/context-dot-dev/context-go-sdk/issues/2564)) ([1027dc4](https://github.com/context-dot-dev/context-go-sdk/commit/1027dc4ec545df2d4adab867575515a55159c33a))

## [2.43.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.42.1...v2.43.0) (2026-11-05)


### Features

* **scrape:** add Tripadvisor reviews parser ([#2508](https://github.com/context-dot-dev/context-go-sdk/issues/2508)) ([b567ef4](https://github.com/context-dot-dev/context-go-sdk/commit/b567ef4f53e8075fb3b6c1d39cf3744db598a1d8))

## [2.42.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.42.0...v2.42.1) (2026-11-04)


### Refactors

* **fonts:** share font link schemas and inferred types ([ab693a1](https://github.com/context-dot-dev/context-go-sdk/commit/ab693a1d6d90b13ce205e864d12a4914b03f1a4b))

## [2.42.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.41.0...v2.42.0) (2026-11-02)


### Features

* **scrape:** read framework-embedded page data in the json format ([#2405](https://github.com/context-dot-dev/context-go-sdk/issues/2405)) ([5895e70](https://github.com/context-dot-dev/context-go-sdk/commit/5895e708da53d3d5103678923dacaaf3179119d3))

## [2.41.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.40.0...v2.41.0) (2026-11-01)


### Features

* **scrape:** return Yelp reviewer id and profile url in yelp-reviews ([#2402](https://github.com/context-dot-dev/context-go-sdk/issues/2402)) ([5926151](https://github.com/context-dot-dev/context-go-sdk/commit/59261518661c82111f4ab226b620307a950060ec))

## [2.40.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.39.0...v2.40.0) (2026-10-31)


### Features

* **scrape:** add reddit-post prebuilt parser with full comment trees ([#2217](https://github.com/context-dot-dev/context-go-sdk/issues/2217)) ([cc4ef94](https://github.com/context-dot-dev/context-go-sdk/commit/cc4ef94c8723287ae90343e3bcdc463aec2845c8))

## [2.39.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.38.1...v2.39.0) (2026-10-30)


### Features

* **scrape:** add Yelp reviews parser ([7c59199](https://github.com/context-dot-dev/context-go-sdk/commit/7c59199189e62393db15ba66ea0fd0fc004a5cee))
* **scrape:** add Yelp search parser ([144a9f6](https://github.com/context-dot-dev/context-go-sdk/commit/144a9f6928974b5c782704e17daeb9df63c055ec))

## [2.38.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.38.0...v2.38.1) (2026-10-29)


### Bug Fixes

* **scrape:** derive the /web/scrape request spec from its zod schema ([#2044](https://github.com/context-dot-dev/context-go-sdk/issues/2044)) ([3d2e38c](https://github.com/context-dot-dev/context-go-sdk/commit/3d2e38cc80f6ee1f3d2650cb510d7954d36f2bc3))

## [2.38.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.37.0...v2.38.0) (2026-10-28)


### Features

* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-go-sdk/issues/2213)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-go-sdk/issues/2213)) ([55b0939](https://github.com/context-dot-dev/context-go-sdk/commit/55b0939015fbfd998c27c527ed184cb67084c298))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-go-sdk/issues/2213)) ([881081b](https://github.com/context-dot-dev/context-go-sdk/commit/881081b259090340907146eac61b24a822c3548c))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-go-sdk/issues/2213)) ([9eb173b](https://github.com/context-dot-dev/context-go-sdk/commit/9eb173be8fd5943a57f75cdee52704a33b36ad55))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-go-sdk/issues/2213)) ([89343f5](https://github.com/context-dot-dev/context-go-sdk/commit/89343f5794bcb6d294aac5cf481f78077a8507d8))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-go-sdk/issues/2231)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-go-sdk/issues/2231)) ([55b0939](https://github.com/context-dot-dev/context-go-sdk/commit/55b0939015fbfd998c27c527ed184cb67084c298))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-go-sdk/issues/2231)) ([881081b](https://github.com/context-dot-dev/context-go-sdk/commit/881081b259090340907146eac61b24a822c3548c))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-go-sdk/issues/2231)) ([9eb173b](https://github.com/context-dot-dev/context-go-sdk/commit/9eb173be8fd5943a57f75cdee52704a33b36ad55))
* **monitors:** add search target to watch the web for new developments ([#2215](https://github.com/context-dot-dev/context-go-sdk/issues/2215)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))
* **monitors:** add search target to watch the web for new developments ([#2215](https://github.com/context-dot-dev/context-go-sdk/issues/2215)) ([55b0939](https://github.com/context-dot-dev/context-go-sdk/commit/55b0939015fbfd998c27c527ed184cb67084c298))


### Bug Fixes

* **brand:** keep metadata-only usage logs for ZDR brand requests ([#2234](https://github.com/context-dot-dev/context-go-sdk/issues/2234)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))
* **brand:** keep metadata-only usage logs for ZDR brand requests ([#2234](https://github.com/context-dot-dev/context-go-sdk/issues/2234)) ([55b0939](https://github.com/context-dot-dev/context-go-sdk/commit/55b0939015fbfd998c27c527ed184cb67084c298))
* **brand:** keep metadata-only usage logs for ZDR brand requests ([#2234](https://github.com/context-dot-dev/context-go-sdk/issues/2234)) ([881081b](https://github.com/context-dot-dev/context-go-sdk/commit/881081b259090340907146eac61b24a822c3548c))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([55b0939](https://github.com/context-dot-dev/context-go-sdk/commit/55b0939015fbfd998c27c527ed184cb67084c298))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([881081b](https://github.com/context-dot-dev/context-go-sdk/commit/881081b259090340907146eac61b24a822c3548c))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([9eb173b](https://github.com/context-dot-dev/context-go-sdk/commit/9eb173be8fd5943a57f75cdee52704a33b36ad55))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([89343f5](https://github.com/context-dot-dev/context-go-sdk/commit/89343f5794bcb6d294aac5cf481f78077a8507d8))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-go-sdk/issues/2225)) ([b17a5d7](https://github.com/context-dot-dev/context-go-sdk/commit/b17a5d7a001192dde4cdfde75cb67d3a98f9924f))
* **scrape:** restore Instagram profile posts from public pages ([#2233](https://github.com/context-dot-dev/context-go-sdk/issues/2233)) ([506944c](https://github.com/context-dot-dev/context-go-sdk/commit/506944cbed18c9d610884fb3b70353806124b44a))

## [2.37.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.36.1...v2.37.0) (2026-10-27)


### Features

* **parse:** mark PDF page numbers inline in Markdown with includeNumberedPages ([#2110](https://github.com/context-dot-dev/context-go-sdk/issues/2110)) ([880d536](https://github.com/context-dot-dev/context-go-sdk/commit/880d5366ad262b818a502bbb8c1ba33ae844f7fa))


### Bug Fixes

* **people:** split ultra people ranking on its strongest phrase signals ([#2209](https://github.com/context-dot-dev/context-go-sdk/issues/2209)) ([daf4837](https://github.com/context-dot-dev/context-go-sdk/commit/daf483782e86e408ac25ca51136b8331bc28c3c4))

## [2.36.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.36.0...v2.36.1) (2026-10-27)


### Documentation

* **people:** note that complex ultra people searches can take up to 60 seconds ([#2206](https://github.com/context-dot-dev/context-go-sdk/issues/2206)) ([07fa9e3](https://github.com/context-dot-dev/context-go-sdk/commit/07fa9e379dab68a6053dd2cbb5157180dcc8ef9f))

## [2.36.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.35.0...v2.36.0) (2026-10-27)


### Features

* **people:** add ultra mode to people search ([#2149](https://github.com/context-dot-dev/context-go-sdk/issues/2149)) ([adfc1ac](https://github.com/context-dot-dev/context-go-sdk/commit/adfc1acc1959570f3409a18fcf6b66a3ec1a0221))

## [2.35.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.34.0...v2.35.0) (2026-10-27)


### Features

* **api:** serve a public OpenAPI spec and generate the SDKs from it ([#2075](https://github.com/context-dot-dev/context-go-sdk/issues/2075)) ([820f564](https://github.com/context-dot-dev/context-go-sdk/commit/820f564b202adabcf0f3663c96593fc542494eba))

## [2.34.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.33.1...v2.34.0) (2026-10-23)


### Features

* **people:** publish people search in the API specification ([#2094](https://github.com/context-dot-dev/context-go-sdk/issues/2094)) ([460f00f](https://github.com/context-dot-dev/context-go-sdk/commit/460f00fb4573409e21ce1e200a88591ef9894d29))

## [2.33.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.33.0...v2.33.1) (2026-10-21)


### Documentation

* **openapi:** unify regex wording and shorten sourcePreference descriptions ([#2051](https://github.com/context-dot-dev/context-go-sdk/issues/2051)) ([a5c24d8](https://github.com/context-dot-dev/context-go-sdk/commit/a5c24d871ef3098f221e6346f9fad8747245d08e))

## [2.33.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.32.0...v2.33.0) (2026-10-21)


### Features

* **scrape:** add sourcePreference to choose between HTML conversion and published Markdown ([#2010](https://github.com/context-dot-dev/context-go-sdk/issues/2010)) ([66a4d8a](https://github.com/context-dot-dev/context-go-sdk/commit/66a4d8ab33642fec05dae50cdfc43a3b769bedbe))

## [2.32.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.31.3...v2.32.0) (2026-10-21)


### Features

* **batch:** follow only chosen languages in start_url crawls ([#2003](https://github.com/context-dot-dev/context-go-sdk/issues/2003)) ([6b3d5a2](https://github.com/context-dot-dev/context-go-sdk/commit/6b3d5a2119edcae65377d8bb9f7619ba3f2d78ee))

## [2.31.3](https://github.com/context-dot-dev/context-go-sdk/compare/v2.31.2...v2.31.3) (2026-10-21)


### Bug Fixes

* **openapi:** document request_id and key_metadata on every response in one place ([#2042](https://github.com/context-dot-dev/context-go-sdk/issues/2042)) ([e307e16](https://github.com/context-dot-dev/context-go-sdk/commit/e307e164fcec59668ae549c822a7eb5d44b720a6))

## [2.31.2](https://github.com/context-dot-dev/context-go-sdk/compare/v2.31.1...v2.31.2) (2026-10-21)


### Bug Fixes

* **answers:** document request_id in the /web/answers response ([#2040](https://github.com/context-dot-dev/context-go-sdk/issues/2040)) ([c9ebfdb](https://github.com/context-dot-dev/context-go-sdk/commit/c9ebfdb730b70fe82ba11c7d85157d1099ee41a6))

## [2.31.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.31.0...v2.31.1) (2026-10-21)


### Bug Fixes

* **news:** return extended descriptions for index search ([#2019](https://github.com/context-dot-dev/context-go-sdk/issues/2019)) ([e925dbb](https://github.com/context-dot-dev/context-go-sdk/commit/e925dbbdc55921594f6f19dd84c0ec9c50757304))

## [2.31.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.30.0...v2.31.0) (2026-10-19)


### Features

* **crawl:** add exclude URL regex to crawl and sitemap endpoints ([#1982](https://github.com/context-dot-dev/context-go-sdk/issues/1982)) ([1efbe07](https://github.com/context-dot-dev/context-go-sdk/commit/1efbe07316b9be0fc7b1bf398c9fda0dab55d4a7))

## [2.30.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.29.0...v2.30.0) (2026-10-19)


### Features

* **news:** add natural-language search to POST /news/search ([#1975](https://github.com/context-dot-dev/context-go-sdk/issues/1975)) ([f86c732](https://github.com/context-dot-dev/context-go-sdk/commit/f86c732c52e16974036e4b5da56c5f1360f5005e))

## [2.29.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.28.0...v2.29.0) (2026-10-18)


### Features

* **scrape:** add TikTok profile and video prebuilt parsers ([#1956](https://github.com/context-dot-dev/context-go-sdk/issues/1956)) ([c3763bb](https://github.com/context-dot-dev/context-go-sdk/commit/c3763bbd74070404ec6744acaa77e0e7404dcd15))

## [2.28.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.27.0...v2.28.0) (2026-10-18)


### Features

* **people:** allow enrichment on free plans ([#1961](https://github.com/context-dot-dev/context-go-sdk/issues/1961)) ([209d542](https://github.com/context-dot-dev/context-go-sdk/commit/209d5427f18c666fe63b7ed7e210c548ee731895))

## [2.27.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.26.0...v2.27.0) (2026-10-17)


### Features

* **brand:** add search metadata and country and language filters ([#1945](https://github.com/context-dot-dev/context-go-sdk/issues/1945)) ([e44e828](https://github.com/context-dot-dev/context-go-sdk/commit/e44e828911e0b7e78e04db151bc8b96497f1b307))
* **scrape:** add g2-reviews prebuilt parser ([#1933](https://github.com/context-dot-dev/context-go-sdk/issues/1933)) ([6ecae2f](https://github.com/context-dot-dev/context-go-sdk/commit/6ecae2f0073f3f9a2bf7ab3f1cbdbd06de4f1c35))
* **scrape:** add google-maps-reviews prebuilt parser with oldest-first sort ([#1928](https://github.com/context-dot-dev/context-go-sdk/issues/1928)) ([350a5a4](https://github.com/context-dot-dev/context-go-sdk/commit/350a5a4aa31a02e7aab61102d1338f34fe01893d))
* **scrape:** add Instagram profile, post, and feed prebuilt parsers ([#1905](https://github.com/context-dot-dev/context-go-sdk/issues/1905)) ([642b742](https://github.com/context-dot-dev/context-go-sdk/commit/642b742fbed0cb97004caa714f4166850eb9e4ab))
* **search:** add languages filter to web search ([#1833](https://github.com/context-dot-dev/context-go-sdk/issues/1833)) ([734bb49](https://github.com/context-dot-dev/context-go-sdk/commit/734bb491a0ecee207a43a8554563020db6948819))

## [2.26.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.25.0...v2.26.0) (2026-10-16)


### Features

* **batch:** support Scrape Anything batches up to 100k URLs ([#1883](https://github.com/context-dot-dev/context-go-sdk/issues/1883)) ([248f02c](https://github.com/context-dot-dev/context-go-sdk/commit/248f02c600c1ff32cca00836d6e2782b554ad228))
* **scrape:** add App Store app and reviews prebuilt parsers ([#1859](https://github.com/context-dot-dev/context-go-sdk/issues/1859)) ([819f520](https://github.com/context-dot-dev/context-go-sdk/commit/819f520a267f8dd9ee77492b7a48bb8aa0a79eed))
* **scrape:** add emails prebuilt parser ([#1862](https://github.com/context-dot-dev/context-go-sdk/issues/1862)) ([819f520](https://github.com/context-dot-dev/context-go-sdk/commit/819f520a267f8dd9ee77492b7a48bb8aa0a79eed))
* **scrape:** add Google Play app and reviews prebuilt parsers ([#1857](https://github.com/context-dot-dev/context-go-sdk/issues/1857)) ([819f520](https://github.com/context-dot-dev/context-go-sdk/commit/819f520a267f8dd9ee77492b7a48bb8aa0a79eed))
* **scrape:** add links prebuilt parser ([#1865](https://github.com/context-dot-dev/context-go-sdk/issues/1865)) ([819f520](https://github.com/context-dot-dev/context-go-sdk/commit/819f520a267f8dd9ee77492b7a48bb8aa0a79eed))
* **scrape:** add phone-numbers prebuilt parser ([#1863](https://github.com/context-dot-dev/context-go-sdk/issues/1863)) ([819f520](https://github.com/context-dot-dev/context-go-sdk/commit/819f520a267f8dd9ee77492b7a48bb8aa0a79eed))
* **scrape:** list browser profiles and label them with descriptions ([#1914](https://github.com/context-dot-dev/context-go-sdk/issues/1914)) ([f5f5fa5](https://github.com/context-dot-dev/context-go-sdk/commit/f5f5fa5147ad84c028df27d27adbc4bc53367abe))
* **search:** allow requesting a single result ([#1880](https://github.com/context-dot-dev/context-go-sdk/issues/1880)) ([0b26fce](https://github.com/context-dot-dev/context-go-sdk/commit/0b26fcef0e82e1195fd588fa447e1997d157a30a))

## [2.25.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.24.0...v2.25.0) (2026-10-14)


### Features

* **scrape:** add login profiles for authenticated scraping ([#1617](https://github.com/context-dot-dev/context-go-sdk/issues/1617)) ([950e7ff](https://github.com/context-dot-dev/context-go-sdk/commit/950e7ff31047383be473ef1101bf7127c8c448f4))
* **scrape:** add prebuilt Google Maps parsing ([#1824](https://github.com/context-dot-dev/context-go-sdk/issues/1824)) ([a7df2b5](https://github.com/context-dot-dev/context-go-sdk/commit/a7df2b50770913691ee32fafb3e022ecb40d8ab5))
* **web-search:** charge markdown per delivered page ([#1729](https://github.com/context-dot-dev/context-go-sdk/issues/1729)) ([6f9d584](https://github.com/context-dot-dev/context-go-sdk/commit/6f9d584636feb99773453a6c71505ca2de81a68b))


### Documentation

* demonstrate scraping formats throughout README ([2907ebc](https://github.com/context-dot-dev/context-go-sdk/commit/2907ebc60539e1e9c2ddd31addccde43a7a88a77))
* lead README with Context.dev capabilities ([9fbd853](https://github.com/context-dot-dev/context-go-sdk/commit/9fbd8538ac8cc9f40225d8db9b6ee5b5dae8d987))
* reconcile custom scraping README with generated examples ([813d0ce](https://github.com/context-dot-dev/context-go-sdk/commit/813d0ce2ed413a9eb3babe34c903866410861930))
* remove Stainless README attribution ([2b5f5d8](https://github.com/context-dot-dev/context-go-sdk/commit/2b5f5d8c7578fb2b4c2b2de53e2d1ff35e105beb))

## [2.24.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.23.0...v2.24.0) (2026-10-07)


### Features

* **batches:** keep batch result files for 180 days ([#1638](https://github.com/context-dot-dev/context-go-sdk/issues/1638)) ([04b5f2d](https://github.com/context-dot-dev/context-go-sdk/commit/04b5f2d3a16768bed1489e9fba3fcd00163e304d))
* **news:** add Google News sitemap feeds for 52 sites from the NEEDLE 4-star gaps ([#1612](https://github.com/context-dot-dev/context-go-sdk/issues/1612)) ([6e58bf5](https://github.com/context-dot-dev/context-go-sdk/commit/6e58bf59ee503be2964e57ce04061e102de5f8c6))
* **search:** /web/search - for news results extend description with matching passages from article. ([3feafed](https://github.com/context-dot-dev/context-go-sdk/commit/3feafedcdf1d0ea1ff4e7acb011b0a7dde451f27))


### Bug Fixes

* **answers:** keep page links for the agent and only cite URLs it actually saw ([#1571](https://github.com/context-dot-dev/context-go-sdk/issues/1571)) ([0d26eeb](https://github.com/context-dot-dev/context-go-sdk/commit/0d26eeb3e4e78d6e66a7919ab52a32b03e21cf16))
* **scrape:** keep the relevant sections of long pages for JSON extraction ([#1582](https://github.com/context-dot-dev/context-go-sdk/issues/1582)) ([370c460](https://github.com/context-dot-dev/context-go-sdk/commit/370c460665c4916628a3db08394cbfdd2ded1247))
* **search:** shorter default page-read budget and blocked-page codes for search results ([#1573](https://github.com/context-dot-dev/context-go-sdk/issues/1573)) ([15f91b0](https://github.com/context-dot-dev/context-go-sdk/commit/15f91b0cd75211f0dc5a8a4950ef4410a761a476))

## [2.23.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.22.0...v2.23.0) (2026-09-30)


### Features

* **logs:** serve request logs at /org/logs ([#1442](https://github.com/context-dot-dev/context-go-sdk/issues/1442)) ([e909afe](https://github.com/context-dot-dev/context-go-sdk/commit/e909afe7d4b55efea928ac6a36e327e73ba443b7))
* **scrape:** accept documents up to 50 MB ([#1436](https://github.com/context-dot-dev/context-go-sdk/issues/1436)) ([2a243f3](https://github.com/context-dot-dev/context-go-sdk/commit/2a243f335626c921c7db7332bfd1193f1dd79fd2))
* **scrape:** add productParams.dedupeImages, always run product AI fallback ([#1423](https://github.com/context-dot-dev/context-go-sdk/issues/1423)) ([cf4ebc1](https://github.com/context-dot-dev/context-go-sdk/commit/cf4ebc126edc2e566b32ccd74abb360c68ef131f))
* **scrape:** default POST /web/scrape deadline to 90s ([#1428](https://github.com/context-dot-dev/context-go-sdk/issues/1428)) ([52f3c75](https://github.com/context-dot-dev/context-go-sdk/commit/52f3c75c297c29c65d996db2d9976e1907d13207))


### Bug Fixes

* **api:** derive OpenAPI request docs from runtime Zod schemas ([#1421](https://github.com/context-dot-dev/context-go-sdk/issues/1421)) ([ea1be99](https://github.com/context-dot-dev/context-go-sdk/commit/ea1be99507800e33c6149d2244ac94ecf654407d))

## [2.22.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.21.0...v2.22.0) (2026-09-29)


### Features

* **answers:** route people and company research with faster answers ([#1336](https://github.com/context-dot-dev/context-go-sdk/issues/1336)) ([33c28b0](https://github.com/context-dot-dev/context-go-sdk/commit/33c28b0294d1056cb287f4803f30f51b22f3d013))
* **api:** explain failed scrape outputs and fix agent-reported bugs ([#1360](https://github.com/context-dot-dev/context-go-sdk/issues/1360)) ([df2a489](https://github.com/context-dot-dev/context-go-sdk/commit/df2a489b402b9cbebfdd2839cd8b3581b0e02921))
* **monitors:** support browser actions on page monitors ([#1365](https://github.com/context-dot-dev/context-go-sdk/issues/1365)) ([68d008e](https://github.com/context-dot-dev/context-go-sdk/commit/68d008e1764520e7b430b09ae2eb7ea50bcb3f39))
* **scrape:** default cache age to three days and allow one year ([#1339](https://github.com/context-dot-dev/context-go-sdk/issues/1339)) ([7b5c821](https://github.com/context-dot-dev/context-go-sdk/commit/7b5c821c217cd79485a1832556900f424579adc8))
* **search:** add highlights to web search and bill page reads per 10 results ([#1387](https://github.com/context-dot-dev/context-go-sdk/issues/1387)) ([fe55677](https://github.com/context-dot-dev/context-go-sdk/commit/fe556774b7ba47a1c2bce501c3a91d5c4a957ed7))
* **web-search:** extend page cache defaults ([#1408](https://github.com/context-dot-dev/context-go-sdk/issues/1408)) ([3235469](https://github.com/context-dot-dev/context-go-sdk/commit/323546996101884ca06cd410a87f974bf5edfe85))


### Bug Fixes

* **api:** document search domain limits and clarify scrape parameter errors ([#1388](https://github.com/context-dot-dev/context-go-sdk/issues/1388)) ([cd8384b](https://github.com/context-dot-dev/context-go-sdk/commit/cd8384b268eca348b29f8509b49609a5be27408e))
* **scrape:** resolve extracted URLs from source references ([#1333](https://github.com/context-dot-dev/context-go-sdk/issues/1333)) ([2976f62](https://github.com/context-dot-dev/context-go-sdk/commit/2976f626b9911c01b834eaffe0e1fb0e9e2a8104))


### Documentation

* **openapi:** complete concise API reference metadata ([#1329](https://github.com/context-dot-dev/context-go-sdk/issues/1329)) ([dac40cd](https://github.com/context-dot-dev/context-go-sdk/commit/dac40cd36f38e2c8c6e02cdf54a8fd28595b1ab8))
* **scrape:** rename endpoint to Scrape Anything ([#1341](https://github.com/context-dot-dev/context-go-sdk/issues/1341)) ([1ba05f0](https://github.com/context-dot-dev/context-go-sdk/commit/1ba05f093d30000873484d2bc14c6246c7d1947e))

## [2.21.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.20.0...v2.21.0) (2026-09-27)


### Features

* **feedback:** add agent feedback endpoint ([#1322](https://github.com/context-dot-dev/context-go-sdk/issues/1322)) ([00387d2](https://github.com/context-dot-dev/context-go-sdk/commit/00387d29a6389d555b88cbd2ae9199ccd9273673))
* **highlights:** preserve Markdown structure in scrape excerpts ([#1236](https://github.com/context-dot-dev/context-go-sdk/issues/1236)) ([8bbdc36](https://github.com/context-dot-dev/context-go-sdk/commit/8bbdc368106fda38e50672e78cfda4aaccdbf451))
* **scrape:** add highlights format to POST /web/scrape ([#1210](https://github.com/context-dot-dev/context-go-sdk/issues/1210)) ([974630c](https://github.com/context-dot-dev/context-go-sdk/commit/974630c8621a61690a607f7159f621b993a38da3))
* **scrape:** add json output format to POST /web/scrape ([#1213](https://github.com/context-dot-dev/context-go-sdk/issues/1213)) ([52d7632](https://github.com/context-dot-dev/context-go-sdk/commit/52d76324048f12da433feea55847d6a9547438a2))
* **scrape:** add product extraction format to POST /web/scrape ([#1212](https://github.com/context-dot-dev/context-go-sdk/issues/1212)) ([27d9979](https://github.com/context-dot-dev/context-go-sdk/commit/27d9979fb9da9ff256fc20a2e28b36d80aa584a8))
* **scrape:** enable highlights with zero data retention ([#1246](https://github.com/context-dot-dev/context-go-sdk/issues/1246)) ([a6c54dd](https://github.com/context-dot-dev/context-go-sdk/commit/a6c54dd771dcfcce27a6078c1a63cef480ca6109))


### Bug Fixes

* **openapi:** document exclusive news filters ([#1265](https://github.com/context-dot-dev/context-go-sdk/issues/1265)) ([745864a](https://github.com/context-dot-dev/context-go-sdk/commit/745864a5e09e3897a8bb02b253625b6c5257e7d7))
* **scrape:** only flag partial success when a requested format succeeds ([#1325](https://github.com/context-dot-dev/context-go-sdk/issues/1325)) ([52fc277](https://github.com/context-dot-dev/context-go-sdk/commit/52fc277df937f81b2864235fb79390dc207fc938))
* **scrape:** preserve successful formats when other outputs fail ([#1263](https://github.com/context-dot-dev/context-go-sdk/issues/1263)) ([5768952](https://github.com/context-dot-dev/context-go-sdk/commit/576895283f8b317654ad757ea762facfb8a990a5))
* **scrape:** retain highlight headings only when needed ([#1245](https://github.com/context-dot-dev/context-go-sdk/issues/1245)) ([e1c0795](https://github.com/context-dot-dev/context-go-sdk/commit/e1c0795810232442d39a93f7d803f1f0cf82006c))

## [2.20.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.19.0...v2.20.0) (2026-09-22)


### Features

* **answers:** add live web research with fast and ultra modes ([#954](https://github.com/context-dot-dev/context-go-sdk/issues/954)) ([8afed59](https://github.com/context-dot-dev/context-go-sdk/commit/8afed59792171c3b47ce6c7920c61ac1f7cb3eb5))
* **api-keys:** enforce scoped API key permissions ([#1038](https://github.com/context-dot-dev/context-go-sdk/issues/1038)) ([c57fd08](https://github.com/context-dot-dev/context-go-sdk/commit/c57fd08878279f1d26abdb028391e3d3e7e1520a))
* **api:** api update ([fb08dd1](https://github.com/context-dot-dev/context-go-sdk/commit/fb08dd17fc165a4027f58d346138a7e6fd2c04af))
* **api:** api update ([fa6ce4a](https://github.com/context-dot-dev/context-go-sdk/commit/fa6ce4add1573e8b1e663f93a770854a0cb91341))
* **api:** api update ([38af1ba](https://github.com/context-dot-dev/context-go-sdk/commit/38af1ba1e07bd6ca04baf4269cf8940d8facfe94))
* **api:** api update ([bf5cbe1](https://github.com/context-dot-dev/context-go-sdk/commit/bf5cbe15abd1593fb321ae5cfa99c2403f583aae))
* **api:** api update ([ba8f7e4](https://github.com/context-dot-dev/context-go-sdk/commit/ba8f7e4f992ec46bc2d279cbf1b5899852fe8382))
* **api:** api update ([0b8e3ed](https://github.com/context-dot-dev/context-go-sdk/commit/0b8e3ed35d100f2246c127c7f2fe7a4235ee90b2))
* **api:** api update ([8a66cc6](https://github.com/context-dot-dev/context-go-sdk/commit/8a66cc603ad04b2077a1ebdc7638c865ab68164b))
* **api:** api update ([d1d9fba](https://github.com/context-dot-dev/context-go-sdk/commit/d1d9fba95f6d932fd5f0d6bb6caf419e3a051237))
* **api:** api update ([6453b4d](https://github.com/context-dot-dev/context-go-sdk/commit/6453b4dae542900e7270bdcb1d570eee3ba06915))
* **api:** api update ([233dd0f](https://github.com/context-dot-dev/context-go-sdk/commit/233dd0f952bc623638bd3bafee7ed072541e67e1))
* **api:** api update ([678ec8a](https://github.com/context-dot-dev/context-go-sdk/commit/678ec8a06083f5d8a920ea7c6e8debb9172844eb))
* **api:** api update ([e65edd1](https://github.com/context-dot-dev/context-go-sdk/commit/e65edd1676b33ef36bdfd6f9bd73007b57819d00))
* **api:** api update ([4bcf678](https://github.com/context-dot-dev/context-go-sdk/commit/4bcf678f82a1f49dc7061e6f9f5984013fc1ed99))
* **api:** api update ([e1a197f](https://github.com/context-dot-dev/context-go-sdk/commit/e1a197fe3667d68af27bd368470f743eee85ec01))
* **api:** api update ([e4803c4](https://github.com/context-dot-dev/context-go-sdk/commit/e4803c4cf0aebf68aeb1653630e60e39caae68c1))
* **api:** api update ([46f18c2](https://github.com/context-dot-dev/context-go-sdk/commit/46f18c27fb20790758beb40150fba47971a91a5a))
* **api:** api update ([bd340b8](https://github.com/context-dot-dev/context-go-sdk/commit/bd340b8ad89d0530f3a8396d4ec3f380fc4137d5))
* **api:** api update ([e71dbb9](https://github.com/context-dot-dev/context-go-sdk/commit/e71dbb9625e935c311e8ab0f57bb112791b3b1cf))
* **api:** api update ([f15add2](https://github.com/context-dot-dev/context-go-sdk/commit/f15add299d50c81d179afdfdcda99eb9687aaa31))
* **api:** api update ([4c828e0](https://github.com/context-dot-dev/context-go-sdk/commit/4c828e0356eb08bae31f2e3d027c36f371f8f601))
* **api:** api update ([3caf6a2](https://github.com/context-dot-dev/context-go-sdk/commit/3caf6a2bd7c4f4f4d10d468dc6d8481f5532c4df))
* **api:** api update ([c68d11b](https://github.com/context-dot-dev/context-go-sdk/commit/c68d11b9b68dc1fb625ae620c9f66beafef8bb0e))
* **api:** api update ([406077c](https://github.com/context-dot-dev/context-go-sdk/commit/406077c9710998e29e21bd171d51c68823f3e9d3))
* **api:** api update ([429179f](https://github.com/context-dot-dev/context-go-sdk/commit/429179f178409b399131e3487bf700fb0437b1d3))
* **api:** api update ([8d33049](https://github.com/context-dot-dev/context-go-sdk/commit/8d3304944074536b1e602da3d2db89a885a07e0c))
* **api:** api update ([5b78bbb](https://github.com/context-dot-dev/context-go-sdk/commit/5b78bbb8adb906ed1d8f8134c13d26afa03eafdd))
* **api:** api update ([c0bdc14](https://github.com/context-dot-dev/context-go-sdk/commit/c0bdc141d92f4211cedf92b143544488569f7db4))
* **api:** api update ([6a11143](https://github.com/context-dot-dev/context-go-sdk/commit/6a1114374f33686faefa43314e5ab5eb9910b684))
* **api:** api update ([5f8b3b8](https://github.com/context-dot-dev/context-go-sdk/commit/5f8b3b88b5fc7303a9fd2470ef9f1722e4c83350))
* **api:** api update ([7d5e264](https://github.com/context-dot-dev/context-go-sdk/commit/7d5e26434fa5c61c25197e247e4469fcc8e80d34))
* **api:** api update ([9440d43](https://github.com/context-dot-dev/context-go-sdk/commit/9440d43b6b1e207d22d7bb97d2eb2306495136ee))
* **api:** api update ([533ef0c](https://github.com/context-dot-dev/context-go-sdk/commit/533ef0c9994e843f48bc3a73e5aca2247de860b1))
* **api:** api update ([315e065](https://github.com/context-dot-dev/context-go-sdk/commit/315e06525a23999f3f827eb370df436958ef79a5))
* **api:** api update ([d58b30f](https://github.com/context-dot-dev/context-go-sdk/commit/d58b30faedbb676b274b8d015be903e9413963d3))
* **api:** api update ([e0499f8](https://github.com/context-dot-dev/context-go-sdk/commit/e0499f815972a22fb78bea4fab108ff374a03699))
* **api:** api update ([a3f2a36](https://github.com/context-dot-dev/context-go-sdk/commit/a3f2a36a8eec95f86c2413a306163117e81a5aef))
* **api:** api update ([a329e8f](https://github.com/context-dot-dev/context-go-sdk/commit/a329e8fd82cb7daa96a57d34c64c0fdc173fcfe6))
* **api:** api update ([94c8657](https://github.com/context-dot-dev/context-go-sdk/commit/94c865717ba0322cfb6978f30451cedbc83024d3))
* **api:** api update ([a689b94](https://github.com/context-dot-dev/context-go-sdk/commit/a689b94cc1913c2521c6e8932cfe4cb35e07fff1))
* **api:** api update ([28e740f](https://github.com/context-dot-dev/context-go-sdk/commit/28e740f468b39810f2f5ca477e67bbcab358ae11))
* **api:** api update ([cea1ee4](https://github.com/context-dot-dev/context-go-sdk/commit/cea1ee4604ca3c5510d57f47afddc0c2f04a13bd))
* **api:** api update ([aafa2e6](https://github.com/context-dot-dev/context-go-sdk/commit/aafa2e61fa5abaf8285c092617e969b1c0315514))
* **api:** api update ([ef09fb9](https://github.com/context-dot-dev/context-go-sdk/commit/ef09fb997955ee4c0cb35809412ab4bb3a46a798))
* **api:** api update ([fe71712](https://github.com/context-dot-dev/context-go-sdk/commit/fe71712de5cfc8036b6ba54bfd832b9d97d5393b))
* **api:** api update ([4938107](https://github.com/context-dot-dev/context-go-sdk/commit/4938107e38ed6e3018a9548af353d8b409604fc2))
* **api:** api update ([20e8c26](https://github.com/context-dot-dev/context-go-sdk/commit/20e8c26e9bd19c65919ff1fb2e13f967cef4c060))
* **api:** api update ([68826ea](https://github.com/context-dot-dev/context-go-sdk/commit/68826ea12d631dd6abeb2ee4f2fcbc97269be350))
* **api:** api update ([8b09642](https://github.com/context-dot-dev/context-go-sdk/commit/8b096427d5805c17b9749fc463a83503f140c80c))
* **api:** api update ([6131a69](https://github.com/context-dot-dev/context-go-sdk/commit/6131a69f8d11c94182387700f13074e48a770eef))
* **api:** api update ([0d7368c](https://github.com/context-dot-dev/context-go-sdk/commit/0d7368c2981f4ecd8dd15957e73ae453b7962340))
* **api:** api update ([8c30ef5](https://github.com/context-dot-dev/context-go-sdk/commit/8c30ef5f7525b67783429273a28f897a2db25fb5))
* **api:** api update ([0d9e345](https://github.com/context-dot-dev/context-go-sdk/commit/0d9e345468078fd73d2e17bafe408cfaffa8e398))
* **api:** api update ([496c835](https://github.com/context-dot-dev/context-go-sdk/commit/496c83509c03d4b4a215c9711a847884727d84ac))
* **api:** api update ([e627d2a](https://github.com/context-dot-dev/context-go-sdk/commit/e627d2a8a7492fd50fef9c8f01ad6c1029615617))
* **api:** api update ([1fb7ec9](https://github.com/context-dot-dev/context-go-sdk/commit/1fb7ec927d04b3f4085732ee9ffa37013e3317b2))
* **api:** api update ([7fbcb5d](https://github.com/context-dot-dev/context-go-sdk/commit/7fbcb5d4d1133267a99de4122a3e2194820c4b00))
* **api:** api update ([0cc2b1c](https://github.com/context-dot-dev/context-go-sdk/commit/0cc2b1c650b0dbc4b646e24291b953c1785f89bb))
* **api:** api update ([a75e7ad](https://github.com/context-dot-dev/context-go-sdk/commit/a75e7addfd3c4cd01bf634e6398ffaa30c395f8a))
* **api:** api update ([4c07d79](https://github.com/context-dot-dev/context-go-sdk/commit/4c07d795a4b07012b672b1e2a98173895c97221e))
* **api:** api update ([76a75b8](https://github.com/context-dot-dev/context-go-sdk/commit/76a75b86e334aea8d837a84579a7bca9605f26ee))
* **api:** api update ([3e24bff](https://github.com/context-dot-dev/context-go-sdk/commit/3e24bffec3f7d99ce7e57c03be71c8e7d297308c))
* **api:** api update ([8099e85](https://github.com/context-dot-dev/context-go-sdk/commit/8099e856951a844228f02c3e7a3eb344ae5ace36))
* **api:** api update ([9a7519c](https://github.com/context-dot-dev/context-go-sdk/commit/9a7519cc257e12c5732a92c73f1f8c23a16364ba))
* **api:** api update ([f71a246](https://github.com/context-dot-dev/context-go-sdk/commit/f71a24682db157acda4644d0644c85007f18325b))
* **api:** api update ([3d183a0](https://github.com/context-dot-dev/context-go-sdk/commit/3d183a014e757dc955294900650138904b723b14))
* **api:** api update ([4bf80f0](https://github.com/context-dot-dev/context-go-sdk/commit/4bf80f0b2b58ec5106a567ac23c8d35582fad8d1))
* **api:** api update ([303b898](https://github.com/context-dot-dev/context-go-sdk/commit/303b898167b8f662580feb0c9f91e84593c5c056))
* **api:** api update ([a46bf94](https://github.com/context-dot-dev/context-go-sdk/commit/a46bf943a667a41163cf38703700b38574ed8542))
* **api:** api update ([2a7726d](https://github.com/context-dot-dev/context-go-sdk/commit/2a7726d550622a82207f2da4483e8597aafd25e0))
* **api:** api update ([1ecfb4c](https://github.com/context-dot-dev/context-go-sdk/commit/1ecfb4cc3c8c1807eab30e1af6de0fca9e4103c3))
* **api:** api update ([0a4d16b](https://github.com/context-dot-dev/context-go-sdk/commit/0a4d16be99e853d766883072e3e44320e8067326))
* **api:** api update ([b7bc97c](https://github.com/context-dot-dev/context-go-sdk/commit/b7bc97c2f651563f5748447416509583a3a4f409))
* **api:** api update ([39fbbac](https://github.com/context-dot-dev/context-go-sdk/commit/39fbbac47885fa77798b491cd8d4b56a7ad8affd))
* **api:** api update ([4b3f207](https://github.com/context-dot-dev/context-go-sdk/commit/4b3f207177f6c2d06e7ee0beb8ab5c985ab15be9))
* **api:** api update ([8d7e3d2](https://github.com/context-dot-dev/context-go-sdk/commit/8d7e3d2fb22fa4214de7c0167153790769d63f97))
* **api:** api update ([255605a](https://github.com/context-dot-dev/context-go-sdk/commit/255605ab9d935911d80bda6dae97ef8fb18fe731))
* **api:** enable ZDR on remaining AI endpoints via OpenAI ([#1099](https://github.com/context-dot-dev/context-go-sdk/issues/1099)) ([eb9b85a](https://github.com/context-dot-dev/context-go-sdk/commit/eb9b85a0f2547d9b9735bdc61ef14a416bcb286b))
* **api:** manual updates ([6b8c58b](https://github.com/context-dot-dev/context-go-sdk/commit/6b8c58b501b880367ded552ccfceebf2ae0c754a))
* **api:** manual updates ([3362570](https://github.com/context-dot-dev/context-go-sdk/commit/3362570a65bffd75adee223b860704feb4b90d6a))
* **api:** manual updates ([bbf6510](https://github.com/context-dot-dev/context-go-sdk/commit/bbf6510a615c1bb20ef80fe594b62e9faa1c3cd6))
* **api:** manual updates ([de18f04](https://github.com/context-dot-dev/context-go-sdk/commit/de18f040a005d246145ef25123eb92fe0909f688))
* **api:** manual updates ([2393444](https://github.com/context-dot-dev/context-go-sdk/commit/239344498e2419e37533abde86f3bdbd71de4cd9))
* **api:** manual updates ([8d816b0](https://github.com/context-dot-dev/context-go-sdk/commit/8d816b0540dde7b346e76870be8e2a5b68be3b2b))
* **api:** manual updates ([0da9b98](https://github.com/context-dot-dev/context-go-sdk/commit/0da9b986e78634c2e6cedf0ca9cb72d1d75f28c0))
* **api:** manual updates ([9bc5a5b](https://github.com/context-dot-dev/context-go-sdk/commit/9bc5a5b8c374dc3e2867d23a119f3cd52d5983af))
* **api:** manual updates ([24a27a6](https://github.com/context-dot-dev/context-go-sdk/commit/24a27a6cfeae1169c387ce748ccef3b41407a070))
* **api:** manual updates ([995cfa2](https://github.com/context-dot-dev/context-go-sdk/commit/995cfa2efcdd1cfb6671f337622741722e1fe676))
* **api:** manual updates ([5b46435](https://github.com/context-dot-dev/context-go-sdk/commit/5b46435f5dd722b0392852e7e3de7ebfb94b1f41))
* **api:** manual updates ([21129c6](https://github.com/context-dot-dev/context-go-sdk/commit/21129c676f7918f74c430a9ecf9479535b45d73a))
* **api:** return request_id on every response ([a427c33](https://github.com/context-dot-dev/context-go-sdk/commit/a427c3336c828a1a768c47aa1fd17b84bc116d1e))
* **api:** unify timeout configuration and return partial results ([#1030](https://github.com/context-dot-dev/context-go-sdk/issues/1030)) ([e97671f](https://github.com/context-dot-dev/context-go-sdk/commit/e97671f10a1ea4259b569857064cb5393a1f9e72))
* **billing:** charge for 404s and skip fraud accounting ([#1152](https://github.com/context-dot-dev/context-go-sdk/issues/1152)) ([525c932](https://github.com/context-dot-dev/context-go-sdk/commit/525c932dd8cd47684f6f2efbebc7444d0633b331))
* initial stlc build ([c2aa36e](https://github.com/context-dot-dev/context-go-sdk/commit/c2aa36ed6473d57d21250d6e3cffc64595217171))
* **logs:** expose request log endpoints in SDKs ([#1025](https://github.com/context-dot-dev/context-go-sdk/issues/1025)) ([b793378](https://github.com/context-dot-dev/context-go-sdk/commit/b79337824f94cd6db5dd6f8b997a3ad9723e73f3))
* **monitors:** add page selector filters ([#1037](https://github.com/context-dot-dev/context-go-sdk/issues/1037)) ([0ccb6f5](https://github.com/context-dot-dev/context-go-sdk/commit/0ccb6f50adf9d70df40431bfe871541d15352d5c))
* **products:** extract ProductGroup variants with images ([#1124](https://github.com/context-dot-dev/context-go-sdk/issues/1124)) ([9f390a9](https://github.com/context-dot-dev/context-go-sdk/commit/9f390a9c04ee0131146ae3dbd777e1ebcb2858d0))
* **scrape:** add cache age support to byte downloads ([#1171](https://github.com/context-dot-dev/context-go-sdk/issues/1171)) ([0ba45ff](https://github.com/context-dot-dev/context-go-sdk/commit/0ba45ff9fd363925c83db4fb3fce0bda6a42ad65))
* **scrape:** add CSS extraction rules to HTML scraping ([#1146](https://github.com/context-dot-dev/context-go-sdk/issues/1146)) ([09afaf5](https://github.com/context-dot-dev/context-go-sdk/commit/09afaf5ab115cc7fca6c11740e4b3acc949ff626))
* **scrape:** add unified scrape API ([#1182](https://github.com/context-dot-dev/context-go-sdk/issues/1182)) ([6c65b87](https://github.com/context-dot-dev/context-go-sdk/commit/6c65b871698ab3564c4ed69b6d9ffe000b61d830))
* **scrape:** align timeout options and public SDK methods ([#1207](https://github.com/context-dot-dev/context-go-sdk/issues/1207)) ([449e902](https://github.com/context-dot-dev/context-go-sdk/commit/449e902e37f7be4c7347d0831ddc70145a39021c))
* **scrape:** support country for image scraping ([#1172](https://github.com/context-dot-dev/context-go-sdk/issues/1172)) ([0ba45ff](https://github.com/context-dot-dev/context-go-sdk/commit/0ba45ff9fd363925c83db4fb3fce0bda6a42ad65))
* **scrape:** support custom screenshot headers ([#1169](https://github.com/context-dot-dev/context-go-sdk/issues/1169)) ([c674b6d](https://github.com/context-dot-dev/context-go-sdk/commit/c674b6d274bd2b4a2381c8f72b2383a63c376464))
* **scrape:** support waitForMs for byte downloads ([#1170](https://github.com/context-dot-dev/context-go-sdk/issues/1170)) ([16ac0d7](https://github.com/context-dot-dev/context-go-sdk/commit/16ac0d769c5253594b5464a6dd079043a1c5c60d))
* **sitemap:** add subdomain discovery ([25afd1a](https://github.com/context-dot-dev/context-go-sdk/commit/25afd1a8cc2c0114a076668b7777821ffa018bbc))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([d1d221e](https://github.com/context-dot-dev/context-go-sdk/commit/d1d221e22674292de1ba5e39d5ec6f4adf156850))
* **web:** add raw bytes scraping endpoint ([#1081](https://github.com/context-dot-dev/context-go-sdk/issues/1081)) ([be248db](https://github.com/context-dot-dev/context-go-sdk/commit/be248db1234fc2326c235a350b8c2ac8ee5e4e2b))
* **web:** add URL-based scrape screenshot endpoint ([#1150](https://github.com/context-dot-dev/context-go-sdk/issues/1150)) ([b559ff7](https://github.com/context-dot-dev/context-go-sdk/commit/b559ff71e64cfadcca87199422b6604c1ad9fe78))
* **webhooks:** add configurable retries and manual replay ([fd0248b](https://github.com/context-dot-dev/context-go-sdk/commit/fd0248b1eb93de5066c5ef2cad0122323b6f486e))
* **webhooks:** simplify delivery APIs ([40be01e](https://github.com/context-dot-dev/context-go-sdk/commit/40be01eb69ac498d7178d1b216c67a9d0b74b208))


### Bug Fixes

* **api:** guarantee search descriptions and align response types ([#1089](https://github.com/context-dot-dev/context-go-sdk/issues/1089)) ([4e5bb14](https://github.com/context-dot-dev/context-go-sdk/commit/4e5bb14fcbdd6b8aabf4272cafe6ebf8a475aaf0))
* **api:** honour maxAgeMs=0 on brand retrieve, styleguide and fonts endpoints ([#998](https://github.com/context-dot-dev/context-go-sdk/issues/998)) ([f6ad226](https://github.com/context-dot-dev/context-go-sdk/commit/f6ad226be329652febab996049e3b735c6f6707c))
* **api:** lower partial scrape timeout minimum to five seconds ([#1118](https://github.com/context-dot-dev/context-go-sdk/issues/1118)) ([a984bc2](https://github.com/context-dot-dev/context-go-sdk/commit/a984bc28d902351f3d85cd2953cbd0c110fe5ff9))
* **api:** reject timeoutMS too short for waitForMs ([04e4e16](https://github.com/context-dot-dev/context-go-sdk/commit/04e4e16b053707e1f8e6bdaa592187b7a701c234))
* **scrape:** reuse legacy caches across all output formats ([#1197](https://github.com/context-dot-dev/context-go-sdk/issues/1197)) ([1c0856c](https://github.com/context-dot-dev/context-go-sdk/commit/1c0856c746507034d4349561ecc7d46145e8b1a4))
* **webhooks:** format Slack webhook notifications ([#1045](https://github.com/context-dot-dev/context-go-sdk/issues/1045)) ([25d6d1a](https://github.com/context-dot-dev/context-go-sdk/commit/25d6d1a83d0da5a01d942bc59ae7174d51171125))


### Chores

* configure new SDK language ([7cbb9ed](https://github.com/context-dot-dev/context-go-sdk/commit/7cbb9ed2584c7b513e52f40e69b3bf2bc94e4560))
* release 2.17.1 ([79addf2](https://github.com/context-dot-dev/context-go-sdk/commit/79addf2e25efabfe6b3108221b49ae09e0db2bf0))
* update SDK settings ([b44046e](https://github.com/context-dot-dev/context-go-sdk/commit/b44046e90351b8c1595d8fee813872f3bb7ef465))

## [2.19.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.18.0...v2.19.0) (2026-09-22)


### Features

* **billing:** charge for 404s and skip fraud accounting ([#1152](https://github.com/context-dot-dev/context-go-sdk/issues/1152)) ([525c932](https://github.com/context-dot-dev/context-go-sdk/commit/525c932dd8cd47684f6f2efbebc7444d0633b331))
* **scrape:** add cache age support to byte downloads ([#1171](https://github.com/context-dot-dev/context-go-sdk/issues/1171)) ([0ba45ff](https://github.com/context-dot-dev/context-go-sdk/commit/0ba45ff9fd363925c83db4fb3fce0bda6a42ad65))
* **scrape:** add unified scrape API ([#1182](https://github.com/context-dot-dev/context-go-sdk/issues/1182)) ([6c65b87](https://github.com/context-dot-dev/context-go-sdk/commit/6c65b871698ab3564c4ed69b6d9ffe000b61d830))
* **scrape:** align timeout options and public SDK methods ([#1207](https://github.com/context-dot-dev/context-go-sdk/issues/1207)) ([449e902](https://github.com/context-dot-dev/context-go-sdk/commit/449e902e37f7be4c7347d0831ddc70145a39021c))
* **scrape:** support country for image scraping ([#1172](https://github.com/context-dot-dev/context-go-sdk/issues/1172)) ([0ba45ff](https://github.com/context-dot-dev/context-go-sdk/commit/0ba45ff9fd363925c83db4fb3fce0bda6a42ad65))
* **scrape:** support custom screenshot headers ([#1169](https://github.com/context-dot-dev/context-go-sdk/issues/1169)) ([c674b6d](https://github.com/context-dot-dev/context-go-sdk/commit/c674b6d274bd2b4a2381c8f72b2383a63c376464))
* **scrape:** support waitForMs for byte downloads ([#1170](https://github.com/context-dot-dev/context-go-sdk/issues/1170)) ([16ac0d7](https://github.com/context-dot-dev/context-go-sdk/commit/16ac0d769c5253594b5464a6dd079043a1c5c60d))


### Bug Fixes

* **scrape:** reuse legacy caches across all output formats ([#1197](https://github.com/context-dot-dev/context-go-sdk/issues/1197)) ([1c0856c](https://github.com/context-dot-dev/context-go-sdk/commit/1c0856c746507034d4349561ecc7d46145e8b1a4))

## [2.18.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.17.1...v2.18.0) (2026-09-18)


### Features

* **api:** enable ZDR on remaining AI endpoints via OpenAI ([#1099](https://github.com/context-dot-dev/context-go-sdk/issues/1099)) ([eb9b85a](https://github.com/context-dot-dev/context-go-sdk/commit/eb9b85a0f2547d9b9735bdc61ef14a416bcb286b))
* **products:** extract ProductGroup variants with images ([#1124](https://github.com/context-dot-dev/context-go-sdk/issues/1124)) ([9f390a9](https://github.com/context-dot-dev/context-go-sdk/commit/9f390a9c04ee0131146ae3dbd777e1ebcb2858d0))
* **scrape:** add CSS extraction rules to HTML scraping ([#1146](https://github.com/context-dot-dev/context-go-sdk/issues/1146)) ([09afaf5](https://github.com/context-dot-dev/context-go-sdk/commit/09afaf5ab115cc7fca6c11740e4b3acc949ff626))
* **web:** add URL-based scrape screenshot endpoint ([#1150](https://github.com/context-dot-dev/context-go-sdk/issues/1150)) ([b559ff7](https://github.com/context-dot-dev/context-go-sdk/commit/b559ff71e64cfadcca87199422b6604c1ad9fe78))


### Bug Fixes

* **api:** lower partial scrape timeout minimum to five seconds ([#1118](https://github.com/context-dot-dev/context-go-sdk/issues/1118)) ([a984bc2](https://github.com/context-dot-dev/context-go-sdk/commit/a984bc28d902351f3d85cd2953cbd0c110fe5ff9))

## [2.17.1](https://github.com/context-dot-dev/context-go-sdk/compare/v2.17.0...v2.17.1) (2026-09-15)


### Bug Fixes

* **api:** guarantee search descriptions and align response types ([#1089](https://github.com/context-dot-dev/context-go-sdk/issues/1089)) ([4e5bb14](https://github.com/context-dot-dev/context-go-sdk/commit/4e5bb14fcbdd6b8aabf4272cafe6ebf8a475aaf0))

## [2.17.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.16.0...v2.17.0) (2026-09-15)


### Features

* **answers:** add live web research with fast and ultra modes ([#954](https://github.com/context-dot-dev/context-go-sdk/issues/954)) ([8afed59](https://github.com/context-dot-dev/context-go-sdk/commit/8afed59792171c3b47ce6c7920c61ac1f7cb3eb5))
* **api-keys:** enforce scoped API key permissions ([#1038](https://github.com/context-dot-dev/context-go-sdk/issues/1038)) ([c57fd08](https://github.com/context-dot-dev/context-go-sdk/commit/c57fd08878279f1d26abdb028391e3d3e7e1520a))
* **api:** unify timeout configuration and return partial results ([#1030](https://github.com/context-dot-dev/context-go-sdk/issues/1030)) ([e97671f](https://github.com/context-dot-dev/context-go-sdk/commit/e97671f10a1ea4259b569857064cb5393a1f9e72))
* **monitors:** add page selector filters ([#1037](https://github.com/context-dot-dev/context-go-sdk/issues/1037)) ([0ccb6f5](https://github.com/context-dot-dev/context-go-sdk/commit/0ccb6f50adf9d70df40431bfe871541d15352d5c))
* **web:** add raw bytes scraping endpoint ([#1081](https://github.com/context-dot-dev/context-go-sdk/issues/1081)) ([be248db](https://github.com/context-dot-dev/context-go-sdk/commit/be248db1234fc2326c235a350b8c2ac8ee5e4e2b))


### Bug Fixes

* **api:** honour maxAgeMs=0 on brand retrieve, styleguide and fonts endpoints ([#998](https://github.com/context-dot-dev/context-go-sdk/issues/998)) ([f6ad226](https://github.com/context-dot-dev/context-go-sdk/commit/f6ad226be329652febab996049e3b735c6f6707c))
* **webhooks:** format Slack webhook notifications ([#1045](https://github.com/context-dot-dev/context-go-sdk/issues/1045)) ([25d6d1a](https://github.com/context-dot-dev/context-go-sdk/commit/25d6d1a83d0da5a01d942bc59ae7174d51171125))

## [2.16.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.15.0...v2.16.0) (2026-09-11)


### Features

* **api:** return request_id on every response ([a427c33](https://github.com/context-dot-dev/context-go-sdk/commit/a427c3336c828a1a768c47aa1fd17b84bc116d1e))
* **logs:** expose request log endpoints in SDKs ([#1025](https://github.com/context-dot-dev/context-go-sdk/issues/1025)) ([b793378](https://github.com/context-dot-dev/context-go-sdk/commit/b79337824f94cd6db5dd6f8b997a3ad9723e73f3))


### Bug Fixes

* **api:** reject timeoutMS too short for waitForMs ([04e4e16](https://github.com/context-dot-dev/context-go-sdk/commit/04e4e16b053707e1f8e6bdaa592187b7a701c234))

## [2.15.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.14.0...v2.15.0) (2026-09-08)


### Features

* **webhooks:** add configurable retries and manual replay ([fd0248b](https://github.com/context-dot-dev/context-go-sdk/commit/fd0248b1eb93de5066c5ef2cad0122323b6f486e))
* **webhooks:** simplify delivery APIs ([40be01e](https://github.com/context-dot-dev/context-go-sdk/commit/40be01eb69ac498d7178d1b216c67a9d0b74b208))

## [2.14.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.13.0...v2.14.0) (2026-09-03)


### Features

* **sitemap:** add subdomain discovery ([25afd1a](https://github.com/context-dot-dev/context-go-sdk/commit/25afd1a8cc2c0114a076668b7777821ffa018bbc))

## [2.13.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.12.0...v2.13.0) (2026-08-27)


### Features

* initial stlc build ([c2aa36e](https://github.com/context-dot-dev/context-go-sdk/commit/c2aa36ed6473d57d21250d6e3cffc64595217171))

## 2.12.0 (2026-08-23)

Full Changelog: [v2.11.0...v2.12.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.11.0...v2.12.0)

### Features

* **api:** api update ([fb08dd1](https://github.com/context-dot-dev/context-go-sdk/commit/fb08dd17fc165a4027f58d346138a7e6fd2c04af))
* **api:** api update ([fa6ce4a](https://github.com/context-dot-dev/context-go-sdk/commit/fa6ce4add1573e8b1e663f93a770854a0cb91341))
* **api:** api update ([38af1ba](https://github.com/context-dot-dev/context-go-sdk/commit/38af1ba1e07bd6ca04baf4269cf8940d8facfe94))
* **api:** api update ([bf5cbe1](https://github.com/context-dot-dev/context-go-sdk/commit/bf5cbe15abd1593fb321ae5cfa99c2403f583aae))

## 2.11.0 (2026-08-18)

Full Changelog: [v2.10.0...v2.11.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.10.0...v2.11.0)

### Features

* **api:** api update ([ba8f7e4](https://github.com/context-dot-dev/context-go-sdk/commit/ba8f7e4f992ec46bc2d279cbf1b5899852fe8382))
* **api:** api update ([0b8e3ed](https://github.com/context-dot-dev/context-go-sdk/commit/0b8e3ed35d100f2246c127c7f2fe7a4235ee90b2))
* **api:** api update ([8a66cc6](https://github.com/context-dot-dev/context-go-sdk/commit/8a66cc603ad04b2077a1ebdc7638c865ab68164b))

## 2.10.0 (2026-08-17)

Full Changelog: [v2.9.0...v2.10.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.9.0...v2.10.0)

### Features

* **api:** api update ([d1d9fba](https://github.com/context-dot-dev/context-go-sdk/commit/d1d9fba95f6d932fd5f0d6bb6caf419e3a051237))
* **api:** api update ([6453b4d](https://github.com/context-dot-dev/context-go-sdk/commit/6453b4dae542900e7270bdcb1d570eee3ba06915))
* **api:** api update ([233dd0f](https://github.com/context-dot-dev/context-go-sdk/commit/233dd0f952bc623638bd3bafee7ed072541e67e1))
* **api:** api update ([678ec8a](https://github.com/context-dot-dev/context-go-sdk/commit/678ec8a06083f5d8a920ea7c6e8debb9172844eb))
* **api:** api update ([e65edd1](https://github.com/context-dot-dev/context-go-sdk/commit/e65edd1676b33ef36bdfd6f9bd73007b57819d00))
* **api:** manual updates ([6b8c58b](https://github.com/context-dot-dev/context-go-sdk/commit/6b8c58b501b880367ded552ccfceebf2ae0c754a))

## 2.9.0 (2026-08-07)

Full Changelog: [v2.8.0...v2.9.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.8.0...v2.9.0)

### Features

* **api:** api update ([4bcf678](https://github.com/context-dot-dev/context-go-sdk/commit/4bcf678f82a1f49dc7061e6f9f5984013fc1ed99))
* **api:** api update ([e1a197f](https://github.com/context-dot-dev/context-go-sdk/commit/e1a197fe3667d68af27bd368470f743eee85ec01))
* **api:** api update ([e4803c4](https://github.com/context-dot-dev/context-go-sdk/commit/e4803c4cf0aebf68aeb1653630e60e39caae68c1))
* **api:** api update ([46f18c2](https://github.com/context-dot-dev/context-go-sdk/commit/46f18c27fb20790758beb40150fba47971a91a5a))
* **api:** api update ([bd340b8](https://github.com/context-dot-dev/context-go-sdk/commit/bd340b8ad89d0530f3a8396d4ec3f380fc4137d5))
* **api:** api update ([e71dbb9](https://github.com/context-dot-dev/context-go-sdk/commit/e71dbb9625e935c311e8ab0f57bb112791b3b1cf))
* **api:** api update ([f15add2](https://github.com/context-dot-dev/context-go-sdk/commit/f15add299d50c81d179afdfdcda99eb9687aaa31))
* **api:** manual updates ([3362570](https://github.com/context-dot-dev/context-go-sdk/commit/3362570a65bffd75adee223b860704feb4b90d6a))

## 2.8.0 (2026-08-05)

Full Changelog: [v2.7.0...v2.8.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.7.0...v2.8.0)

### Features

* **api:** manual updates ([bbf6510](https://github.com/context-dot-dev/context-go-sdk/commit/bbf6510a615c1bb20ef80fe594b62e9faa1c3cd6))

## 2.7.0 (2026-08-01)

Full Changelog: [v2.6.0...v2.7.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.6.0...v2.7.0)

### Features

* **api:** api update ([4c828e0](https://github.com/context-dot-dev/context-go-sdk/commit/4c828e0356eb08bae31f2e3d027c36f371f8f601))
* **api:** api update ([3caf6a2](https://github.com/context-dot-dev/context-go-sdk/commit/3caf6a2bd7c4f4f4d10d468dc6d8481f5532c4df))
* **api:** api update ([c68d11b](https://github.com/context-dot-dev/context-go-sdk/commit/c68d11b9b68dc1fb625ae620c9f66beafef8bb0e))

## 2.6.0 (2026-07-31)

Full Changelog: [v2.5.0...v2.6.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.5.0...v2.6.0)

### Features

* **api:** api update ([406077c](https://github.com/context-dot-dev/context-go-sdk/commit/406077c9710998e29e21bd171d51c68823f3e9d3))
* **api:** api update ([429179f](https://github.com/context-dot-dev/context-go-sdk/commit/429179f178409b399131e3487bf700fb0437b1d3))
* **api:** api update ([8d33049](https://github.com/context-dot-dev/context-go-sdk/commit/8d3304944074536b1e602da3d2db89a885a07e0c))
* **api:** api update ([5b78bbb](https://github.com/context-dot-dev/context-go-sdk/commit/5b78bbb8adb906ed1d8f8134c13d26afa03eafdd))
* **api:** api update ([c0bdc14](https://github.com/context-dot-dev/context-go-sdk/commit/c0bdc141d92f4211cedf92b143544488569f7db4))
* **api:** manual updates ([de18f04](https://github.com/context-dot-dev/context-go-sdk/commit/de18f040a005d246145ef25123eb92fe0909f688))

## 2.5.0 (2026-07-22)

Full Changelog: [v2.4.0...v2.5.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.4.0...v2.5.0)

### Features

* **api:** api update ([6a11143](https://github.com/context-dot-dev/context-go-sdk/commit/6a1114374f33686faefa43314e5ab5eb9910b684))
* **api:** api update ([5f8b3b8](https://github.com/context-dot-dev/context-go-sdk/commit/5f8b3b88b5fc7303a9fd2470ef9f1722e4c83350))
* **api:** api update ([7d5e264](https://github.com/context-dot-dev/context-go-sdk/commit/7d5e26434fa5c61c25197e247e4469fcc8e80d34))
* **api:** api update ([9440d43](https://github.com/context-dot-dev/context-go-sdk/commit/9440d43b6b1e207d22d7bb97d2eb2306495136ee))
* **api:** api update ([533ef0c](https://github.com/context-dot-dev/context-go-sdk/commit/533ef0c9994e843f48bc3a73e5aca2247de860b1))
* **api:** api update ([315e065](https://github.com/context-dot-dev/context-go-sdk/commit/315e06525a23999f3f827eb370df436958ef79a5))
* **api:** api update ([d58b30f](https://github.com/context-dot-dev/context-go-sdk/commit/d58b30faedbb676b274b8d015be903e9413963d3))
* **api:** manual updates ([2393444](https://github.com/context-dot-dev/context-go-sdk/commit/239344498e2419e37533abde86f3bdbd71de4cd9))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([d1d221e](https://github.com/context-dot-dev/context-go-sdk/commit/d1d221e22674292de1ba5e39d5ec6f4adf156850))

## 2.4.0 (2026-07-12)

Full Changelog: [v2.3.0...v2.4.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.3.0...v2.4.0)

### Features

* **api:** api update ([e0499f8](https://github.com/context-dot-dev/context-go-sdk/commit/e0499f815972a22fb78bea4fab108ff374a03699))

## 2.3.0 (2026-07-12)

Full Changelog: [v2.2.0...v2.3.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.2.0...v2.3.0)

### Features

* **api:** api update ([a3f2a36](https://github.com/context-dot-dev/context-go-sdk/commit/a3f2a36a8eec95f86c2413a306163117e81a5aef))
* **api:** api update ([a329e8f](https://github.com/context-dot-dev/context-go-sdk/commit/a329e8fd82cb7daa96a57d34c64c0fdc173fcfe6))
* **api:** api update ([94c8657](https://github.com/context-dot-dev/context-go-sdk/commit/94c865717ba0322cfb6978f30451cedbc83024d3))
* **api:** api update ([a689b94](https://github.com/context-dot-dev/context-go-sdk/commit/a689b94cc1913c2521c6e8932cfe4cb35e07fff1))
* **api:** api update ([28e740f](https://github.com/context-dot-dev/context-go-sdk/commit/28e740f468b39810f2f5ca477e67bbcab358ae11))
* **api:** api update ([cea1ee4](https://github.com/context-dot-dev/context-go-sdk/commit/cea1ee4604ca3c5510d57f47afddc0c2f04a13bd))
* **api:** manual updates ([8d816b0](https://github.com/context-dot-dev/context-go-sdk/commit/8d816b0540dde7b346e76870be8e2a5b68be3b2b))

## 2.2.0 (2026-07-10)

Full Changelog: [v2.1.0...v2.2.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.1.0...v2.2.0)

### Features

* **api:** api update ([aafa2e6](https://github.com/context-dot-dev/context-go-sdk/commit/aafa2e61fa5abaf8285c092617e969b1c0315514))
* **api:** api update ([ef09fb9](https://github.com/context-dot-dev/context-go-sdk/commit/ef09fb997955ee4c0cb35809412ab4bb3a46a798))

## 2.1.0 (2026-07-08)

Full Changelog: [v2.0.0...v2.1.0](https://github.com/context-dot-dev/context-go-sdk/compare/v2.0.0...v2.1.0)

### Features

* **api:** api update ([fe71712](https://github.com/context-dot-dev/context-go-sdk/commit/fe71712de5cfc8036b6ba54bfd832b9d97d5393b))
* **api:** api update ([4938107](https://github.com/context-dot-dev/context-go-sdk/commit/4938107e38ed6e3018a9548af353d8b409604fc2))
* **api:** api update ([20e8c26](https://github.com/context-dot-dev/context-go-sdk/commit/20e8c26e9bd19c65919ff1fb2e13f967cef4c060))
* **api:** api update ([68826ea](https://github.com/context-dot-dev/context-go-sdk/commit/68826ea12d631dd6abeb2ee4f2fcbc97269be350))

## 2.0.0 (2026-07-06)

Full Changelog: [v1.5.0...v2.0.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.5.0...v2.0.0)

### Features

* **api:** api update ([8b09642](https://github.com/context-dot-dev/context-go-sdk/commit/8b096427d5805c17b9749fc463a83503f140c80c))
* **api:** api update ([6131a69](https://github.com/context-dot-dev/context-go-sdk/commit/6131a69f8d11c94182387700f13074e48a770eef))
* **api:** api update ([0d7368c](https://github.com/context-dot-dev/context-go-sdk/commit/0d7368c2981f4ecd8dd15957e73ae453b7962340))
* **api:** api update ([8c30ef5](https://github.com/context-dot-dev/context-go-sdk/commit/8c30ef5f7525b67783429273a28f897a2db25fb5))
* **api:** api update ([0d9e345](https://github.com/context-dot-dev/context-go-sdk/commit/0d9e345468078fd73d2e17bafe408cfaffa8e398))
* **api:** api update ([496c835](https://github.com/context-dot-dev/context-go-sdk/commit/496c83509c03d4b4a215c9711a847884727d84ac))
* **api:** api update ([e627d2a](https://github.com/context-dot-dev/context-go-sdk/commit/e627d2a8a7492fd50fef9c8f01ad6c1029615617))
* **api:** api update ([1fb7ec9](https://github.com/context-dot-dev/context-go-sdk/commit/1fb7ec927d04b3f4085732ee9ffa37013e3317b2))
* **api:** manual updates ([0da9b98](https://github.com/context-dot-dev/context-go-sdk/commit/0da9b986e78634c2e6cedf0ca9cb72d1d75f28c0))
* **api:** manual updates ([9bc5a5b](https://github.com/context-dot-dev/context-go-sdk/commit/9bc5a5b8c374dc3e2867d23a119f3cd52d5983af))

## 1.5.0 (2026-06-30)

Full Changelog: [v1.4.0...v1.5.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.4.0...v1.5.0)

### Features

* **api:** api update ([7fbcb5d](https://github.com/context-dot-dev/context-go-sdk/commit/7fbcb5d4d1133267a99de4122a3e2194820c4b00))

## 1.4.0 (2026-06-29)

Full Changelog: [v1.3.0...v1.4.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.3.0...v1.4.0)

### Features

* **api:** manual updates ([24a27a6](https://github.com/context-dot-dev/context-go-sdk/commit/24a27a6cfeae1169c387ce748ccef3b41407a070))

## 1.3.0 (2026-06-27)

Full Changelog: [v1.2.0...v1.3.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.2.0...v1.3.0)

### Features

* **api:** api update ([0cc2b1c](https://github.com/context-dot-dev/context-go-sdk/commit/0cc2b1c650b0dbc4b646e24291b953c1785f89bb))
* **api:** api update ([a75e7ad](https://github.com/context-dot-dev/context-go-sdk/commit/a75e7addfd3c4cd01bf634e6398ffaa30c395f8a))
* **api:** api update ([4c07d79](https://github.com/context-dot-dev/context-go-sdk/commit/4c07d795a4b07012b672b1e2a98173895c97221e))
* **api:** api update ([76a75b8](https://github.com/context-dot-dev/context-go-sdk/commit/76a75b86e334aea8d837a84579a7bca9605f26ee))

## 1.2.0 (2026-06-25)

Full Changelog: [v1.1.0...v1.2.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.1.0...v1.2.0)

### Features

* **api:** api update ([3e24bff](https://github.com/context-dot-dev/context-go-sdk/commit/3e24bffec3f7d99ce7e57c03be71c8e7d297308c))

## 1.1.0 (2026-06-19)

Full Changelog: [v1.0.0...v1.1.0](https://github.com/context-dot-dev/context-go-sdk/compare/v1.0.0...v1.1.0)

### Features

* **api:** api update ([8099e85](https://github.com/context-dot-dev/context-go-sdk/commit/8099e856951a844228f02c3e7a3eb344ae5ace36))

## 1.0.0 (2026-06-18)

Full Changelog: [v0.12.0...v1.0.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.12.0...v1.0.0)

### Features

* **api:** api update ([9a7519c](https://github.com/context-dot-dev/context-go-sdk/commit/9a7519cc257e12c5732a92c73f1f8c23a16364ba))

## 0.12.0 (2026-06-11)

Full Changelog: [v0.11.0...v0.12.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.11.0...v0.12.0)

### Features

* **api:** api update ([f71a246](https://github.com/context-dot-dev/context-go-sdk/commit/f71a24682db157acda4644d0644c85007f18325b))
* **api:** api update ([3d183a0](https://github.com/context-dot-dev/context-go-sdk/commit/3d183a014e757dc955294900650138904b723b14))

## 0.11.0 (2026-06-08)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.10.0...v0.11.0)

### Features

* **api:** api update ([4bf80f0](https://github.com/context-dot-dev/context-go-sdk/commit/4bf80f0b2b58ec5106a567ac23c8d35582fad8d1))
* **api:** api update ([303b898](https://github.com/context-dot-dev/context-go-sdk/commit/303b898167b8f662580feb0c9f91e84593c5c056))

## 0.10.0 (2026-06-07)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.9.0...v0.10.0)

### Features

* **api:** api update ([a46bf94](https://github.com/context-dot-dev/context-go-sdk/commit/a46bf943a667a41163cf38703700b38574ed8542))

## 0.9.0 (2026-06-07)

Full Changelog: [v0.8.0...v0.9.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.8.0...v0.9.0)

### Features

* **api:** api update ([2a7726d](https://github.com/context-dot-dev/context-go-sdk/commit/2a7726d550622a82207f2da4483e8597aafd25e0))

## 0.8.0 (2026-06-06)

Full Changelog: [v0.7.0...v0.8.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.7.0...v0.8.0)

### Features

* **api:** api update ([1ecfb4c](https://github.com/context-dot-dev/context-go-sdk/commit/1ecfb4cc3c8c1807eab30e1af6de0fca9e4103c3))

## 0.7.0 (2026-06-01)

Full Changelog: [v0.6.0...v0.7.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.6.0...v0.7.0)

### Features

* **api:** manual updates ([995cfa2](https://github.com/context-dot-dev/context-go-sdk/commit/995cfa2efcdd1cfb6671f337622741722e1fe676))

## 0.6.0 (2026-06-01)

Full Changelog: [v0.5.0...v0.6.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.5.0...v0.6.0)

### Features

* **api:** api update ([0a4d16b](https://github.com/context-dot-dev/context-go-sdk/commit/0a4d16be99e853d766883072e3e44320e8067326))
* **api:** api update ([b7bc97c](https://github.com/context-dot-dev/context-go-sdk/commit/b7bc97c2f651563f5748447416509583a3a4f409))
* **api:** api update ([39fbbac](https://github.com/context-dot-dev/context-go-sdk/commit/39fbbac47885fa77798b491cd8d4b56a7ad8affd))

## 0.5.0 (2026-05-31)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.4.0...v0.5.0)

### Features

* **api:** manual updates ([5b46435](https://github.com/context-dot-dev/context-go-sdk/commit/5b46435f5dd722b0392852e7e3de7ebfb94b1f41))

## 0.4.0 (2026-05-30)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.3.0...v0.4.0)

### Features

* **api:** api update ([4b3f207](https://github.com/context-dot-dev/context-go-sdk/commit/4b3f207177f6c2d06e7ee0beb8ab5c985ab15be9))

## 0.3.0 (2026-05-19)

Full Changelog: [v0.2.0...v0.3.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.2.0...v0.3.0)

### Features

* **api:** api update ([8d7e3d2](https://github.com/context-dot-dev/context-go-sdk/commit/8d7e3d2fb22fa4214de7c0167153790769d63f97))

## 0.2.0 (2026-05-16)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([255605a](https://github.com/context-dot-dev/context-go-sdk/commit/255605ab9d935911d80bda6dae97ef8fb18fe731))

## 0.1.0 (2026-05-16)

Full Changelog: [v0.0.2...v0.1.0](https://github.com/context-dot-dev/context-go-sdk/compare/v0.0.2...v0.1.0)

### Features

* **api:** manual updates ([21129c6](https://github.com/context-dot-dev/context-go-sdk/commit/21129c676f7918f74c430a9ecf9479535b45d73a))

## 0.0.2 (2026-05-14)

Full Changelog: [v0.0.1...v0.0.2](https://github.com/context-dot-dev/context-go-sdk/compare/v0.0.1...v0.0.2)

### Chores

* configure new SDK language ([7cbb9ed](https://github.com/context-dot-dev/context-go-sdk/commit/7cbb9ed2584c7b513e52f40e69b3bf2bc94e4560))
* update SDK settings ([b44046e](https://github.com/context-dot-dev/context-go-sdk/commit/b44046e90351b8c1595d8fee813872f3bb7ef465))
