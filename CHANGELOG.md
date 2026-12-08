# Changelog

All notable changes to this project will be documented in this file.

## [1.7.2](https://github.com/microsoft/kiota-http-go/compare/v1.7.1...v1.7.2) (2026-12-08)


### Bug Fixes

* skip compression for requests with http.NoBody ([1d4d71a](https://github.com/microsoft/kiota-http-go/commit/1d4d71aea9a7f76f6f5600173c9d64f7486b6bbf))
* skip compression for requests with http.NoBody ([2b74f33](https://github.com/microsoft/kiota-http-go/commit/2b74f33fed6950979b40e6588e861c6bbaed8e53))
* support the date, time and uuid type names generated for SendPrimitive ([9e849b3](https://github.com/microsoft/kiota-http-go/commit/9e849b3e6be6e46767e402505aa89d9bb184d585))
* support the date, time and uuid type names generated for SendPrimitive ([9adadce](https://github.com/microsoft/kiota-http-go/commit/9adadced9517c02d3eaf790949c8d7ed424ccc8c))

## [1.7.1](https://github.com/microsoft/kiota-http-go/compare/v1.7.0...v1.7.1) (2026-11-26)


### Bug Fixes

* align default middleware order and replay compressed bodies ([4705f04](https://github.com/microsoft/kiota-http-go/commit/4705f0454fd4642a18971d9de4da1487cfb402be))
* make default middleware order deterministic ([41e3e7f](https://github.com/microsoft/kiota-http-go/commit/41e3e7f19992581db20a9c4958fbb216c6edb830))
* make default middleware order deterministic ([eaf6049](https://github.com/microsoft/kiota-http-go/commit/eaf604932b2bfa72481f43b2848bfe76c9e4dcb6))
* preserve response request identity with custom transports ([517a6f9](https://github.com/microsoft/kiota-http-go/commit/517a6f9b169f71dee9d3a447647bff7286d1a5a6))
* recreate non-seekable request bodies on retry ([d6ba452](https://github.com/microsoft/kiota-http-go/commit/d6ba4523fc5783a38a61143231e51e28d2d4167b))
* retry only the compressed hop on a 415 ([0b83ac6](https://github.com/microsoft/kiota-http-go/commit/0b83ac62cf8a0f9e8a7e67e22de41a0ecf310838))

## [1.7.0](https://github.com/microsoft/kiota-http-go/compare/v1.6.1...v1.7.0) (2026-11-16)


### Features

* add option to retry only unprocessed mutations ([3630bdf](https://github.com/microsoft/kiota-http-go/commit/3630bdfe720aa0ed680c08fdd76b3cdd8f873d46))
* add option to retry only unprocessed mutations ([865a020](https://github.com/microsoft/kiota-http-go/commit/865a020774c75016ff67260a0cb41585d287f8de))
* add support for the HTTP QUERY verb (RFC 10008) ([2afc261](https://github.com/microsoft/kiota-http-go/commit/2afc2615b341e29c75d1fad9d7ddea7acaf7d832))


### Bug Fixes

* **adapter:** return early from setBaseUrlForRequestInformation when receiver is nil ([e49bc56](https://github.com/microsoft/kiota-http-go/commit/e49bc563cc160530f1675c3b3df4a48ad5d6c77d))
* **compression:** preserve io.ReadSeekCloser when retrying uncompressed body on 415 ([2968606](https://github.com/microsoft/kiota-http-go/commit/29686064a42076a78ac2224e28e56a355e25c4cf))
* don't resend a POST that a redirect turned into a GET ([0fb24d0](https://github.com/microsoft/kiota-http-go/commit/0fb24d015b0788c8e18b4f75e5d2ceda323d869f))
* **headers:** add defensive nil-receiver guards to HeadersInspectionOptions getters ([36f1293](https://github.com/microsoft/kiota-http-go/commit/36f1293459a5e707dde2821255f0e9c4d93c034c))
* **headers:** use isNilInterface in HeadersInspectionHandler to guard against typed nil options ([2736b46](https://github.com/microsoft/kiota-http-go/commit/2736b46f445e64b53c91ae5a3ffc25020c724274))
* **http:** close intermediate response bodies to prevent socket leaks and honor per-request header scrubber ([2a1e879](https://github.com/microsoft/kiota-http-go/commit/2a1e879ea8777811482bf9d59f146998f9a2a5cb))
* **http:** close intermediate response bodies to prevent socket leaks and honor per-request header scrubber ([325e128](https://github.com/microsoft/kiota-http-go/commit/325e128fd70683bf09655eaae2443ba8c685c242))
* **http:** guard nil adapter in setBaseUrl, scope redirect span defer, and extract isNilInterface helper ([1eae204](https://github.com/microsoft/kiota-http-go/commit/1eae20491cb3a0f7936888db7ab3c0c5f196d5d8))
* **http:** harden middleware against typed nil options, leaks, and unseekable retries ([3d663a4](https://github.com/microsoft/kiota-http-go/commit/3d663a4e07efd7684bef06a56d2bb2454ddb01b1))
* **http:** improve adapter robustness, defensive nil-guards, and pipeline error telemetry ([e9e2ae3](https://github.com/microsoft/kiota-http-go/commit/e9e2ae377a868ee7e05ae3d00c780e68b9e6307c))
* **retry:** stop delay timer on context cancellation to prevent timer heap leaks ([b053578](https://github.com/microsoft/kiota-http-go/commit/b053578eca5890b0d022a5fd89adb2d9001784d5))
* **retry:** use isNilInterface in RetryHandler to fallback on typed nil options ([bcf6b4c](https://github.com/microsoft/kiota-http-go/commit/bcf6b4c26547b613163529e37b6a9ebecf116fd1))
* **urlreplace:** guard typed-nil observability options and preserve empty-key replacements ([3b2e8e3](https://github.com/microsoft/kiota-http-go/commit/3b2e8e376e32ce442c122447ed5286d4dd768dcc))
* **urlreplace:** preserve untouched RawPath escapes and gate span URL on EUII opt-in ([46f7a35](https://github.com/microsoft/kiota-http-go/commit/46f7a35a3bf9971cad4e21dbe02cf660555a4277))
* **urlreplace:** synchronize RawPath and record accurate URL in telemetry span ([3aae28c](https://github.com/microsoft/kiota-http-go/commit/3aae28cb7924d775bb98c20330634e75ef4caf99))

## [1.6.1](https://github.com/microsoft/kiota-http-go/compare/v1.6.0...v1.6.1) (2026-11-09)


### Bug Fixes

* **chaos:** check exact path entry when full-URL entry lacks method ([5a89785](https://github.com/microsoft/kiota-http-go/commit/5a89785e39f6cdf80635de3a41cfe725383dc4e3))
* **chaos:** evaluate regex rules against path when base URL is unconfigured ([e14e2ae](https://github.com/microsoft/kiota-http-go/commit/e14e2ae1130ec249d5a94fb20470abd6ff16a8f8))
* **http:** prevent chaos handler panic on unmapped methods and fix client request URL resolution ([27751a8](https://github.com/microsoft/kiota-http-go/commit/27751a8451e4226f665620fd136bae6907da5e08))
* **http:** prevent chaos handler panic on unmapped methods and fix client request URL resolution ([bd05624](https://github.com/microsoft/kiota-http-go/commit/bd056242b7b64b13d525088b114d1265eed1ccb1))
* **observability:** correct server.address and url.scheme span attributes in request adapter ([58b8343](https://github.com/microsoft/kiota-http-go/commit/58b8343fc1f75f9913e5cfe02d46c4c3ba706ae0))
* **observability:** correct server.address and url.scheme span attributes in request adapter ([9507744](https://github.com/microsoft/kiota-http-go/commit/950774435dcb2b06b372210bdee55a7d0bc481bd))
* **observability:** use uri.Hostname() for server.address span attribute ([e75ac4f](https://github.com/microsoft/kiota-http-go/commit/e75ac4f4d35673f76be47e202c66a53c5485509e))
* **retry:** clamp Retry-After delay before Duration conversion to prevent overflow ([af9b260](https://github.com/microsoft/kiota-http-go/commit/af9b260b0ac5afd3af3e57bbf7790265bf80605d))
* **retry:** parse RFC 9110 Retry-After formats, prevent negative delays, and cap max delay ([6f3749d](https://github.com/microsoft/kiota-http-go/commit/6f3749d8f876414f6c19c3a0760b5774e308f3e2))
* **retry:** parse RFC 9110 Retry-After formats, prevent negative delays, and cap max delay ([7796036](https://github.com/microsoft/kiota-http-go/commit/7796036541d2373251e66d691ae2a513b7296d67))
* **useragent:** add nil receiver guards and context option validation on UserAgentHandlerOptions ([e6f1563](https://github.com/microsoft/kiota-http-go/commit/e6f15631e8ee62c7ab56a912e0100bcc094ce57a))
* **useragent:** correct RFC 9110 product formatting and add nil-safety handling ([9b3892f](https://github.com/microsoft/kiota-http-go/commit/9b3892f43983f67d865bb7cc39ae452d9c558a34))
* **useragent:** format product without trailing slash when version is omitted and skip empty tokens ([b79eb0b](https://github.com/microsoft/kiota-http-go/commit/b79eb0b2372eb41d292d5a817d335bfd4f9fae2f))

## [1.6.0](https://github.com/microsoft/kiota-http-go/compare/v1.5.9...v1.6.0) (2026-10-27)


### Features

* **adapter:** add defensive nil receiver guards to NetHttpRequestAdapter methods ([8c8706a](https://github.com/microsoft/kiota-http-go/commit/8c8706af30e99d82fd598a74a365be1bb5756975))
* **adapter:** add GetHttpClient and GetParseNodeFactory accessors to NetHttpRequestAdapter ([644dbc5](https://github.com/microsoft/kiota-http-go/commit/644dbc56b42d290d1d82710f364babc933f4be6c))
* **adapter:** add GetParseNodeFactory accessor and nil receiver guards ([6d0e029](https://github.com/microsoft/kiota-http-go/commit/6d0e029c65a66ead0627840493d200a1211a3625))
* **adapter:** remove GetHttpClient accessor per review feedback ([3c9bcf5](https://github.com/microsoft/kiota-http-go/commit/3c9bcf51d27b835c7fd45cd9ffd62bf70b8faa41))


### Bug Fixes

* **http:** add nil request guards and telemetry error recording across middleware handlers ([24817c7](https://github.com/microsoft/kiota-http-go/commit/24817c7e5b8e890495a6ceb7a09dc2c958e1bd7d))
* **http:** add nil request guards and telemetry error recording across middleware handlers ([a47420f](https://github.com/microsoft/kiota-http-go/commit/a47420fa7fe36b18af896be6fdbecaad6dcb460d))
* **http:** decode only query parameter names and prevent empty header index panic ([21c5b7c](https://github.com/microsoft/kiota-http-go/commit/21c5b7c1f683cc938339abc886a037c1ccaa3fc7))
* **http:** decode only query parameter names and prevent empty header index panic ([81d307c](https://github.com/microsoft/kiota-http-go/commit/81d307cf6e729cf7d4149bca0c79abbd495fd0a6))
* **http:** isolate request and response headers per request in HeadersInspectionHandler ([565e782](https://github.com/microsoft/kiota-http-go/commit/565e78215f3c415d761e39bf9c5e4614014d3105))
* **http:** isolate request and response headers per request in HeadersInspectionHandler ([a942b8e](https://github.com/microsoft/kiota-http-go/commit/a942b8e02f132e71dd21d50242be5005cc0ba4f2))
* **http:** record terminal retry errors on span, reject nil response in RetryHandler, and stub pipeline in nil-header test ([c9414bc](https://github.com/microsoft/kiota-http-go/commit/c9414bcfeb629f442680be9f06deb42d4170e57f))
* **redirect:** resolve relative redirect URLs via ResolveReference ([4a8e3f5](https://github.com/microsoft/kiota-http-go/commit/4a8e3f5a370a5d48d94a4469852e82f2426291fe))
* **redirect:** use ResolveReference for RFC-compliant relative redirect resolution ([0ef6db4](https://github.com/microsoft/kiota-http-go/commit/0ef6db4b97a05326371b00cb1d379ec27a737ebb))

## [1.5.9](https://github.com/microsoft/kiota-http-go/compare/v1.5.8...v1.5.9) (2026-10-19)


### Bug Fixes

* **http:** add uri replacement handler to default middlewares ([fb1decb](https://github.com/microsoft/kiota-http-go/commit/fb1decbb216041afe6561cde864c0824da1c14bf))
* **http:** add uri replacement handler to default middlewares ([#186](https://github.com/microsoft/kiota-http-go/issues/186)) ([8b6cf64](https://github.com/microsoft/kiota-http-go/commit/8b6cf6467235b0879761dcf6404907d530d6ea87))

## [1.5.8](https://github.com/microsoft/kiota-http-go/compare/v1.5.7...v1.5.8) (2026-10-16)


### Bug Fixes

* trim response media types before parser lookup ([3289281](https://github.com/microsoft/kiota-http-go/commit/32892818f847672a79d3a45e70098281411f6dfb))
* trim response media types before parser lookup ([3033fb6](https://github.com/microsoft/kiota-http-go/commit/3033fb6c57f06ecd1427c7402a8d463c0dccf2cd))

## [1.5.7](https://github.com/microsoft/kiota-http-go/compare/v1.5.6...v1.5.7) (2026-10-06)


### Bug Fixes

* Fixing redirect 301 handling ([7e96285](https://github.com/microsoft/kiota-http-go/commit/7e9628504b0d39a5525c80244c7b45904d944b5a))

## [1.5.6](https://github.com/microsoft/kiota-http-go/compare/v1.5.5...v1.5.6) (2026-04-24)


### Bug Fixes

* resolve build errors - non-constant format string and context leak ([c3bf426](https://github.com/microsoft/kiota-http-go/commit/c3bf426fb110f8ce7b1e8384d9ab10bde2f07317))

## [1.5.5](https://github.com/microsoft/kiota-http-go/compare/v1.5.4...v1.5.5) (2026-03-02)


### Bug Fixes

* adding senstive headers scrub function ([fba6ba4](https://github.com/microsoft/kiota-http-go/commit/fba6ba4a45f41dab6389e16381876ab62123c638))
* adding senstive headers scrub function ([39fa46c](https://github.com/microsoft/kiota-http-go/commit/39fa46c19038131f381eda945f3d724e4999befb))
* adding senstive headers scrub function ([ce4f0dc](https://github.com/microsoft/kiota-http-go/commit/ce4f0dcb070d5236f1c017c22539fec4927360ec))
* adding senstive headers scrub function ([e68b9e1](https://github.com/microsoft/kiota-http-go/commit/e68b9e1662f2b8bb3d771c66760f6fbf2ff80cf4))

## [1.5.4](https://github.com/microsoft/kiota-http-go/compare/v1.5.3...v1.5.4) (2025-06-06)


### Bug Fixes

* retry handler exponential backoff ([#205](https://github.com/microsoft/kiota-http-go/issues/205)) ([2f2a350](https://github.com/microsoft/kiota-http-go/commit/2f2a3500e91531c248d1eb28997c4ca3bc361a85))

## [1.5.3](https://github.com/microsoft/kiota-http-go/compare/v1.5.2...v1.5.3) (2025-04-03)


### Bug Fixes

* adding middleware with options errors with "unsupported option type" ([beeb32d](https://github.com/microsoft/kiota-http-go/commit/beeb32db1f6a5ebabfd4efdf66d701a6d12ed43f))

## [1.5.2](https://github.com/microsoft/kiota-http-go/compare/v1.5.1...v1.5.2) (2025-04-02)


### Bug Fixes

* removes common go dependency ([42c2137](https://github.com/microsoft/kiota-http-go/commit/42c21377c7d3af3863bfcfcf28956cdaad99c850))
* removes common go dependency ([df1bf28](https://github.com/microsoft/kiota-http-go/commit/df1bf281692b9b3dede2f1a845cb590c0a490717))

## [1.5.1](https://github.com/microsoft/kiota-http-go/compare/v1.5.0...v1.5.1) (2025-03-24)


### Bug Fixes

* upgrades common go dependency to solve triming issues ([4a57c46](https://github.com/microsoft/kiota-http-go/commit/4a57c4687dec3e8d6801538c458cab19f47a480d))
* upgrades common go dependency to solve triming issues ([d1aa07f](https://github.com/microsoft/kiota-http-go/commit/d1aa07f2a1b9c0d21f5808a8be41c65f236c8929))

## [1.5.0](https://github.com/microsoft/kiota-http-go/compare/v1.4.7...v1.5.0) (2025-03-13)


### Features

* upgrades required go version from go1.18 to go 1.22 ([2e60cd5](https://github.com/microsoft/kiota-http-go/commit/2e60cd5800241b2c08b21ab523d9ffc216383db0))

## [1.4.7] - 2024-12-13

### Changed

- Updated HTTP span attributes to comply with updated OpenTelemetry semantic conventions. [#182](https://github.com/microsoft/kiota-http-go/issues/182)

## [1.4.6] - 2024-12-13

### Changed

- Fixed a bug where headers inspection handler would fail upon receiving an error.

## [1.4.5] - 2024-09-03

### Changed

- Fixed a bug in compression middleware which caused empty body to send on retries

## [1.4.4] - 2024-08-13

### Changed

- Added `http.request.resend_delay` as a span attribute for the retry handler
- Changed the `http.retry_count` span attribute to `http.request.resend_count` to conform to OpenTelemetry specs.

## [1.4.3] - 2024-07-22

### Changed

- Fixed a bug to prevent double request compression by the compression handler.

## [1.4.2] - 2024-07-16

### Changed

- Prevent compression if Content-Range header is present.
- Fix bug which leads to a missing Content-Length header.

## [1.4.1] - 2024-05-09

### Changed

- Allow custom response handlers to return nil result values.

## [1.4.0] - 2024-05-09

- Support retry after as a date.

## [1.3.3] - 2024-03-19

- Fix bug where overriding http.DefaultTransport with an implementation other than http.Transport would result in an interface conversion panic

### Changed

## [1.3.2] - 2024-02-28

### Changed

- Fix bug with headers inspection handler using wrong key.

## [1.3.1] - 2024-02-09

### Changed

- Fix bug that resulted in the error "content is empty" being returned instead of HTTP status information if the request returned no content and an unsuccessful status code.

## [1.3.0] - 2024-01-22

### Added

- Added support to override default middleware with function `GetDefaultMiddlewaresWithOptions`.

## [1.2.1] - 2023-01-22

### Changed

- Fix bug passing no timeout in client as 0 timeout in context  .

## [1.2.0] - 2024-01-22

### Added

- Adds support for XXX status code.

## [1.1.2] - 2024-01-20

### Changed

- Changed the code by replacing ioutil.ReadAll and ioutil.NopCloser with io.ReadAll and io.NopCloser, respectively, due to their deprecation.

## [1.1.1] - 2023-11-22

### Added

- Added response headers and status code to returned error in `throwIfFailedResponse`.

## [1.1.0] - 2023-08-11

### Added

- Added headers inspection middleware and option.

## [1.0.1] - 2023-07-19

### Changed

- Bug Fix: Update Host for Redirect URL in go client.

## [1.0.0] - 2023-05-04

### Changed

- GA Release.

## [0.17.0] - 2023-04-26

### Added

- Adds Response Headers to the ApiError returned on Api requests errors.

## [0.16.2] - 2023-04-17

### Added

- Exit retry handler earlier if context is done.
- Adds exported method `ReplacePathTokens` that can be used to process url replacement logic globally.

## [0.16.1] - 2023-03-20

### Added

- Context deadline for requests defaults to client timeout when not provided.

## [0.16.0] - 2023-03-01

### Added

- Adds ResponseStatusCode to the ApiError returned on Api requests errors.

## [0.15.0] - 2023-02-23

### Added

- Added UrlReplaceHandler that replaces segments of the URL.

## [0.14.0] - 2023-01-25

### Added

- Added implementation methods for backing store.

## [0.13.0] - 2023-01-10

### Added

- Added a method to convert abstract requests to native requests in the request adapter interface.

## [0.12.0] - 2023-01-05

### Added

- Added User Agent handler to add the library information as a product to the header.

## [0.11.0] - 2022-12-20

### Changed

- Fixed a bug where retry handling wouldn't rewind the request body before retrying.

## [0.10.0] - 2022-12-15

### Added

- Added support for multi-valued request headers.

### Changed

- Fixed http.request_content_length attribute name for tracing

## [0.9.0] - 2022-09-27

### Added

- Added support for tracing via OpenTelemetry.

## [0.8.1] - 2022-09-26

### Changed

- Fixed bug for http go where response handler was overwritten in context object.

## [0.8.0] - 2022-09-22

### Added

- Added support for constructing a proxy authenticated client.

## [0.7.2] - 2022-09-09

### Changed

- Updated reference to abstractions.

## [0.7.1] - 2022-09-07

### Added

- Added support for additional status codes.

## [0.7.0] - 2022-08-24

### Added

- Adds context param in send async methods

## [0.6.2] - 2022-08-30

### Added

- Default 100 secs timeout for all request with a default context.

## [0.6.1] - 2022-08-29

### Changed

- Fixed a bug where an error would be returned for a 201 response with described response.

## [0.6.0] - 2022-08-17

### Added

- Adds a chaos handler optional middleware for tests

## [0.5.2] - 2022-06-27

### Changed

- Fixed an issue where response error was ignored for Patch calls

## [0.5.1] - 2022-06-07

### Changed

- Updated abstractions and yaml dependencies.

## [0.5.0] - 2022-05-26

### Added

- Adds support for enum or enum collections responses

## [0.4.1] - 2022-05-19

### Changed

- Fixed a bug where CAE support would leak connections when retrying.

## [0.4.0] - 2022-05-18

### Added

- Adds support for continuous access evaluation.

## [0.3.0] - 2022-04-19

### Changed

- Upgraded to abstractions 0.4.0.
- Upgraded to go 18.

## [0.2.0] - 2022-04-08

### Added

- Added support for decoding special characters in query parameters names.

## [0.1.0] - 2022-03-30

### Added

- Initial tagged release of the library.
