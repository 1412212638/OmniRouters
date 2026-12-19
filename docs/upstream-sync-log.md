# Upstream Sync Log

## 2026-12-17 - Reopen Seedance 2.6 Flash

- Re-enabled `doubao-seedance-2.6-flash` and version ID `doubao-seedance-2-6-flash-261215` in the Doubao task plugin after the user confirmed launch. Reused the 2.5 Flash duration, ratio, task-type and reference-material rules per the user's Volcengine support information. Kept 2.6 Flash's 720p/1080p profile and its separate Token price ratios for resolution and reference-video input. Updated the customer guide, native request examples, plugin profile/billing regressions and provider adaptor price coverage. Existing standard Seedance 2.6 and other task models remain supported.
- The currently published Volcengine Seedance tutorial still marks 2.6 Flash API access as forthcoming. The user authorized gateway exposure based on available technical guidance. No live upstream generation or production configuration was used.
- Validation: `bun tests/api-docs.mjs` passed for eight customer guides, including 12 Seedance request examples, 7 responses and 3 commands. `node --check plugins/tasks/doubao/plugin.js`, a Bun fixture covering the alias, version-ID rewrite, 1080p reference-video billing ratio and rejection of 4K, and `git diff --check` passed. Go is unavailable in this workspace, so the Go regression tests could not run. No live upstream generation or production configuration was used. Commit `29d182cff` was pushed to `origin/main`. This push-status update is a documentation-only follow-up.

## 2026-12-17 - Defer Seedance 2.6 Flash exposure

- Follow-up to the local Flash addition after the user decided to launch standard Seedance 2.6 only. Removed Flash IDs and pricing from the active Doubao plugin and customer API guide. The user reports Volcengine technical support said Flash reuses 2.5 parameters and infers from the currently listed limits that the remaining difference is 2.6 Flash's 720p/1080p range versus 2.5 Flash's 480p/720p range. This parameter comparison remains unverified by an official Flash API document and is recorded internally only. Standard Seedance 2.6 behavior is retained.
- Validation: `bun tests/api-docs.mjs` passed for eight customer guides, including 11 Seedance request examples, 7 responses and 3 commands. `node --check plugins/tasks/doubao/plugin.js`, a Bun import check of the active model list, and `git diff --check` passed. Flash IDs remain only in a regression assertion that confirms they are absent from the active plugin. Go is unavailable in this workspace, so the Go regression tests could not run. No live generation or production configuration was used. Commit `a085a98f9` was pushed to `origin/main`. The final push-status update is this documentation-only follow-up.

## 2026-12-15 - Add Seedance 2.6 Flash

- Local model addition based on the user-provided Volcano Ark model-console screenshots. Added `doubao-seedance-2.6-flash` and `doubao-seedance-2-6-flash-261215` to the Doubao task plugin, restricted output to 720p/1080p, and applied the 4–30 second duration bound. Updated the Token price multipliers, customer guide, and request/profile/billing regression coverage. Existing Seedance models and the standard 2.6 model remain supported.
- The user-provided console screenshots confirm the two reference-video pricing tiers at both resolutions: 720p is 17/28 and 1080p is 15/25 yuan per million tokens, with-video first. After the user clarified that detailed Flash API documentation is not available, the customer guide now separates confirmed model overview facts from unverified material limits, field combinations, aspect-ratio rules and optional parameters. `bun tests/api-docs.mjs` passed with 12 Seedance request examples, 7 response examples and 3 shell commands. A focused Bun fixture confirmed model-ID rewriting, 1080p with-video billing ratio and rejection of 4K. `git diff --check` passed. Go tests could not run because Go is unavailable in this workspace. No live task was submitted. The implementation was pushed in `5d334f515`; this documentation clarification remains local until committed and pushed.

## 2026-12-15 - Add Seedance 2.6 to the Doubao task plugin

- Local model-upgrade request based on the supplied Ark create-task specification and official Seedance 2.6 pricing. Added the `doubao-seedance-2.6` alias and `doubao-seedance-2-6-261215` model ID to the existing Doubao video task plugin. The model accepts 720p, 1080p and 4k, validates 4–30 second or automatic duration, uses the existing asynchronous create/query/artifact path, and settles from returned Token usage. Added its resolution and reference-video price ratios to the existing DoubaoVideo adaptor. Existing Seedance, Seedream, SeedAudio and Seed3D behavior is preserved.
- Updated `docs/seedance-model-parameters.md` and `docs/seedance-billing-callbacks.md` with the model ID, input limits, request and response examples, duration, resolution and Token pricing. Added plugin profile, model mapping, resolution rejection, billing-ratio and 30-second reservation regressions.
- Verified the public plugin request builder and usage extraction with Bun, including alias rewrite, API URL, 720p/1080p/4k ratios and 480p rejection. `bun tests/api-docs.mjs` passed with 11 Seedance requests, 7 responses and 3 shell commands. Go tests and formatting could not run because Go is unavailable in this workspace. No live task or production setting was used. Source link: [Ark create-task API](https://ark.volcengine.com/region:cn-beijing/docs/create-video-generation-task-api), [Seedance 2.6 pricing](https://www.volcengine.com/docs/82379/1880790). Local changes are uncommitted and have not been pushed.

## 2026-12-15 - Preserve upstream trace IDs in administrator diagnostics

- Local follow-up to the upstream identity-header sanitization fix. Centralized extraction of provider request IDs from `X-Oneapi-Request-Id`, `X-Upstream-Request-Id`, ModelVerse trace headers and JSON `u_trace_id`/`trace_id` fields. These identifiers stay internal and are removed from customer response headers and known JSON payload fields. Existing gateway request IDs, model rewriting, billing and customer log redaction remain unchanged.
- Async task submissions now persist the upstream request ID in the private execution snapshot. Administrator task-log DTOs and the default frontend task details show it, while user task DTOs omit it. The common usage-log details header now shows a copyable upstream request ID beside the gateway request ID for administrators.
- Added service and controller regressions for provider-header priority, private trace-field removal and admin-only video task projection. Default frontend typecheck passed. Go toolchain was unavailable in this workspace, so Go tests, formatting and compilation remain pending. No live provider request, database migration or Docker build was performed. Source implementation commit `2c915f97c`; the documentation follow-up and both commits are being pushed to `origin/main`.

## 2026-12-15 - Hide upstream identity headers from customer responses

- Local security fix after a customer GPT response exposed an upstream build number such as `rc.47-liangrekui.1` and an upstream request ID. The shared response-header filter now reserves the gateway version, gateway request ID and diagnostic upstream request ID headers. Upload and video artifact proxy paths use the same filter while preserving content length handling. The gateway still captures the upstream request ID internally for administrator troubleshooting.
- Customer log formatting removes the upstream request ID, and customer log and billing views no longer accept or render the upstream-only filter. Administrator log queries and details retain it. The gateway request ID remains available to customers.
- Added regressions for native Responses, OpenAI chat responses, upload proxy headers, retry log visibility and the default usage-log UI. Targeted router, OpenAI, model and stream-helper tests passed. The controller package-wide test command remains blocked by unrelated pre-existing missing symbols in `channel_test_internal_test.go`, `model_list_test.go`, `model_pricing_conversion_endpoints_test.go` and `relay_stream_test.go`. Frontend typecheck and targeted lint passed. No live upstream request was made. Resulting source commit f5602f802 was pushed to origin/main. GitHub image build was not run locally.

## 2026-12-15 - Channel parameter overrides for JSON task submissions

- Local request for provider-specific creation parameters on the Seedance DoubaoVideo channel. Applied channel rules to the cached JSON submit descriptor in `relay/channel/task/jsplugin/adaptor.go` and `param_override.go`. Preserve model routing, callback rewriting, declared usage fields, canonical quantity limits and file references. Polling, downloads, multipart and raw bodies use their existing paths. Updated Seedance guidance, the API index and project memory.
- Local router regression in `router/doubao_native_test.go` used SQLite and a mock HTTP server at the provider's `/ent` prefix. Checked absent and conflicting client fields, conditional rules, protected fields, native Seedance, Seed3D and Q4 routes, polling and refunds. Targeted tests, Go builds, gofmt, diff checks and `bun tests/api-docs.mjs` passed. No live generation, production settings change or provider moderation verification.
- Broader runs reproduced seven existing failures against `83e62acbf` with a Go overlay. The task zero-duration and Alpha Search type assertions failed, along with three Seedream and two native Doubao video cases in `plugins/doubao_seedream_profiles_test.go`, including an int64/float64 assertion panic. Other JS task adaptor and relay common tests passed. Committed as `0d8e95acf` and pushed to `origin/main`.

## 2026-12-15 - Fair polling and configurable channel concurrency

- Local request to improve refresh times under large Seedance queues. Added bounded per-channel workers for per-task providers, isolated adaptors and local primary keys in `service/task_polling.go`. The channel DTO, model validation and default channel drawer accept 1–32 workers, default 1. Each worker respects the existing delay switch. Retained batch providers, the scheduler interval, status CAS, settlement and refund handling. Updated translations, customer polling guidance, API index and project memory.
- `model/task.go` adds a nullable scheduler-owned `last_polled_at` via existing auto-migration. Order by oldest poll time or creation time, then ID. Pending tasks rotate even without a change to progress. Tests cover queue rotation, cancellation, concurrency bounds, existing channels, form round-trips, 404 recovery, refunds and native routes. Targeted Go tests and builds, default frontend build, typecheck, form test, oxlint, oxfmt and `bun tests/api-docs.mjs` passed.
- Used a temporary Go overlay with the Doubao plugin, SQLite and localhost HTTP responses delayed 200 ms. The first run lost the in-memory DB at connection expiry. Reran with the test connection kept alive. One channel, 32 workers, delay skipped, 12 batches of 1,000 per pass. Each of 12,000 running tasks was queried exactly twice across two passes (77.674 s and 77.341 s excluding scheduler waits). Live upstream, production load, MySQL and PostgreSQL unverified. Committed as `01a165d50` and pushed to `origin/main`.

## 2026-12-15 - Exempt native Seedance and Seed3D tasks from the shared IP limit

- Local report of `429 RATE_LIMITED` with scope `GA` during bulk video generation. Registered the native task POST and single-task GET in `router/api-router.go` before the global API limiter. Preserved token and ownership checks, system load checks, configured creation limits, audit and CORS. Console, audio and notification routes retain the shared IP budget. Updated the API index, both customer guides and project memory.
- Reproduced GA before the change. `router/doubao_native_test.go` verifies isolation, authorization, request validation and local polling. Separate SQLite runs with an exhausted GA budget passed 1,000 sequential reads of one task and 1,000 distinct task queries from one IP. Local fixtures only. Production concurrency and upstream quotas are unverified.
- Doubao, Seed3D and Alibaba native route tests, Go builds for model/service/controller/router, `git diff --check` and `bun tests/api-docs.mjs` passed. The full router suite has four failures also reproduced at `5b34021be` using a Go overlay (missing TypeSafe plugin, canonical SEO metadata, About and sitemap nil option maps). All other router tests passed. Committed as `7e2b6f41d` and pushed to `origin/main`.

## 2026-12-15 - Partial channel estimates and reconciliation details

- A single unresolved purchase hid the estimates for an entire model and channel. Updated the channel finance controller, monthly archive, finance calculations, statement and issue reporting. Preserve all customer sales, match costs to covered sales for estimates, and calculate actual profit from the supplier bill. Withhold bill differences while coverage is incomplete. Old mixed daily rows use retained logs only when they reconcile. Otherwise the unresolved group stays outside profit estimates.
- Updated the default channel finance dialog, issue drilldown, CSV, en/zh translations and tests. The existing channel read permission covers the paged details. Eight targeted Go tests and four frontend tests passed, including mixed historical data, customer and model filtering, across-day prices and task adjustments. Go builds for model/service/controller/router, default UI production build, typecheck, targeted oxlint/oxfmt and diff checks passed. SQLite and mocked UI only. Production #61 data, MySQL and PostgreSQL were unavailable. Baseline full-suite limitations are recorded below. Committed as `e6025bd57` and pushed to `origin/main`.

## 2026-12-15 - Effective dates for channel purchase prices

- Local request to preserve earlier supplier rates when a new discount takes effect. Updated `controller/channel.go`, `model/channel.go` and `model/channel_cost.go` to store revisions of the complete purchase terms and reject stale edits. Updated `model/log.go`, channel finance, monthly usage and statement reporting to group by price period, retain calculation inputs and recover old snapshots from available logs. Customer charges and supplier invoice amounts retain their original accounting.
- Default channel editor, report hint, form helpers and en/zh translations support immediate, future and historical prices in UTC+8. First activation includes retained usage by default. Backdated changes begin at midnight or amend an existing boundary. Each version lasts until the next effective time. History shares the existing 65,535-byte configuration limit.
- Seven focused Go tests passed using SQLite, including old snapshot recovery, a separate log database, late task settlement, stale writes and monthly totals. Go builds for model/service/controller/router, three frontend tests, typecheck, targeted oxlint/oxfmt, default production build and diff checks passed. The full model suite has eight failures and controller tests have undefined symbols, reproduced with a Go overlay of HEAD `5e8a512f4`. MySQL, PostgreSQL and live archive coverage remain unverified. Committed as `e6025bd57` and pushed to `origin/main`.

## 2026-12-15 - Recover historical task costs for channel reports

- A channel with a newly configured purchase discount showed missing costs for historical video submissions while positive settlement adjustments could count as separate purchases. Updated `model/channel_finance.go`, `model/channel_monthly_usage.go` and `model/channel_statement.go`. The archiver records legacy task references and sales ratios, with a separate checkpoint for already processed logs. Reports use matching final task quotas for historical ratio estimates. Customer charges, monthly sales totals, submitted purchase snapshots and supplier statements retain their existing behavior.
- Reproduced the missing cost in `model/channel_finance_test.go` using separate SQLite databases. Verified repeated archival, re-pricing, positive and negative adjustments, failed and pending tasks, owner mismatch and absent tasks. Focused model tests and Go builds of model, service, controller and router passed. Production history, MySQL and PostgreSQL remain unverified. Committed as `e6025bd57` and pushed to `origin/main`.

## 2026-12-15 - Deliver channel finance, catalog and documentation updates

- Combined the channel purchase costs and supplier reconciliation work, Vidu catalog description fix, Seed3D guide and Agent experience design detailed below. Updated the count limit regression test in `relay/channel/task/jsplugin/usage_validation_test.go` to check `kitdto.MaxImageN + 1` against the existing host limit. Preserved runtime validation and customer pricing.
- Rechecked the model, channel router and plugin limit tests, both channel finance UI cases and all eight API guides. The controller suite and live deployment limitations in the individual entries still apply. Source commit `20ff78fd8` included in the direct push to `origin/main`.

## 2026-12-17 - Expand the Seed3D customer API guide

- Compared the supplied preview specification with the Doubao plugin and gateway query handler. Updated `docs/seed3d-model-parameters.md` with mode-specific requirements, views, file limits, face ranges, texture options, response examples, polling, ZIP retrieval and separate token totals. Kept the two public model names and selectable nodes. The user scoped the guide to creation and single-task polling and excluded five general task controls. Documentation only, existing runtime behavior preserved.
- Verified eight guides with `bun tests/api-docs.mjs`, including three Seed3D requests, seven responses and three Bash examples. Checked Markdown tables and matched each successful response to its request, including the effective options, token breakdown and totals. Focused Seed3D router and plugin tests passed with local fixtures. Live media validation and publication remain unverified. Included in the main push with `20ff78fd8`.

## 2026-12-17 - Add Seed3D 3.0 to the Doubao task plugin

- Local request for native creation and single-task polling using either the short or versioned model ID. Added mesh generation, textured models and GLB texturing in `plugins/tasks/doubao/plugin.js`. The gateway serves ZIP artifacts and flags missing or inconsistent usage for admin reconciliation. Retained the existing Doubao video, audio and image paths, Vidu settlement and channel selection.
- Added separate geometry and texture prices per 1K tokens, catalog estimates, 3D modalities and task downloads to the default UI. Added `docs/seed3d-model-parameters.md`, indexed it and extended `tests/api-docs.mjs`. Customer prices are configurable.
- Verified all three modes with mock HTTP and SQLite, including price snapshots, wallet deltas, refunds, zero and missing usage, and signed ZIP retrieval. Focused router, plugin, service and model tests passed, along with frontend pricing tests, targeted lint, typecheck, production build and eight guide checks (51 requests, 39 responses, 30 shell examples). Broader tests have baseline failures in controller test compilation, numeric type assertions for Seedance and Seedream, and `TestTypeSafeMissingPluginReturnsJSON`. Live generation, provider invoices and deployment remain unverified. Source `4a2d96dc2` included in the authorized push to `origin/main`.

## 2026-12-17 - Version the OmniRouters model API documentation

- At the user's request, registered seven customer Markdown guides in `docs/api-index.md` and made guide maintenance and request/response verification part of plugin changes in `AGENTS.md` Rule 3.4. Kept existing guide paths, selectable nodes, protocol-specific fields and the current Q4 plugin implementation together in Git. The maintenance rules add no production dependencies.
- Ran `bun tests/api-docs.mjs` with local plugin decoders, request builders, response renderers and field checks. Verified 48 requests, 34 responses and 27 Bash syntax blocks. Gemini media placeholders use a Base64 fixture. Focused gateway and plugin Go tests passed. Paid generation, callbacks and Apifox publication remain unverified. Source `bd3402036` and delivery record `b213afb85` included in the authorized push to `origin/main`.

## 2026-12-17 - Expose Q4 Preview native creation and polling

- Aligned the Q4 native customer guide with the MiniMax H3 and HappyWan layout. Grouped creation, polling and download under Quick Start, listed per-mode requirements, response fields, callbacks and troubleshooting. Examples use Bearer and document Token compatibility. Rechecked the five paths, four request and four response examples against the local plugin, Markdown table widths and three Bash blocks. Included in `bd3402036` for the authorized push to `origin/main`.
- Customer request for Q4's native API. Added the four POST paths and GET creations under `/ent/v2` in `router/task-plugin-protocol-router.go`, with route-local Token and Bearer support. `middleware/task_plugin.go` restricts the query to Q4 tasks in the caller's workspace. `plugins/tasks/vidu/plugin.js` uses the path to select the action, shares validation and credit settlement with the existing protocols and returns native fields with public task IDs. Native responses include valid reported credits. Existing unified responses and admin log visibility are preserved.
- Added `docs/vidu-q4-native-api.md` and `router/vidu_q4_test.go`. Verified four submissions, five states, user and model isolation, wallet deltas, zero and missing usage, and failure refunds with SQLite and mock HTTP. Targeted Go suites, plugin registry, billing settings, 30 pricing tests, all 8 native JSON examples and 3 Bash syntax checks passed. Callback delivery, live generation and deployment remain unverified. Included in `bd3402036` for the authorized push to `origin/main`.

## 2026-12-17 - Add Q4 Preview to the Vidu plugin and refresh the customer guide

- Local request for Q4 via the existing video API and credit-based settlement. Updated `plugins/tasks/vidu/plugin.js` to 1.3.0, `setting/billing_setting/builtin_billing.go` and `service/task_billing.go`. One credit price covers text, single-frame, first/last-frame and image/audio references. Five resolution estimates feed the reservation and catalog. Successful tasks use reported credits including zero. Invalid or missing usage retains the reservation for reconciliation. Existing agent prices, admin-only usage details and delivery paths are preserved.
- Updated `docs/vidu-model-parameters.md` with selectable nodes, Q4 and the eight prior agents. Checked 17 JSON examples including 13 submissions and 3 Bash blocks with mock requests. The video editing page duplicates the image/audio reference request. Source video editing awaits a confirmed contract. Text and first/last-frame estimates reuse published image/reference rates.
- Added `plugins/vidu_q4_test.go` and Q4 catalog checks. Updated stale expectations for the composition fee and the shared count boundary. Moved the admin defaults test to the pricing snapshot used by the current editor, covering Q4 and GPT-6 Astra. Targeted Go plugin, service, registry, adaptor, model and billing tests and 30 pricing tests passed. No paid Q4 generation or deployment. Included in `bd3402036` for the authorized push to `origin/main`.
- Applied the user's Q4 pricing screenshot to reservations and catalog estimates. The five rates are 9, 16, 16, 32 and 64 credits per second in ascending resolution order. Kept the existing 1,248-credit settlement limit independent of these estimates. Targeted Go tests covered the new reservations, higher actual usage, zero and invalid reports. All 30 frontend pricing tests passed locally. Included in `bd3402036` for the authorized push to `origin/main`.
- Broader Go suites encountered Doubao Seedream and native video numeric-type failures and a zero-duration validation assertion. Reproduced these failures with a Go overlay using the original HEAD sources.

## 2026-12-17 - Document three native video APIs

- Added customer guides in `docs/minimax-h3-model-parameters.md`, `docs/happywan-model-parameters.md` and `docs/gemini-omni-model-parameters.md`. Documented the existing native routes, customer-selected nodes, media inputs, polling, usage and result handling. Preserved existing plugin behavior, pricing and prior guides.
- Checked 14 example requests and 11 response objects with local plugins, 12 Bash blocks with Git Bash and the Omni decoding and follow-up scripts with simulated media. Live model availability, paid calls and Apifox publication remain unverified. Included in `bd3402036` for the authorized push to `origin/main`.

## 2026-12-17 - Use customer-selected API nodes in video guides

- Updated `docs/seedance-model-parameters.md` and `docs/magi-model-parameters.md` at the user's request. Both use the dashboard API Info URL or the customer's dedicated node as the Apifox environment base and Bash `BASE_URL`. Preserved endpoint paths, complete signed URLs and MAGI-2 relative downloads.
- Parsed 32 JSON examples and checked 9 Bash blocks with Git Bash and a mock curl for a root URL and a dedicated URL with a path and trailing slash. Included in `bd3402036` for the authorized push to `origin/main`. Live requests and Apifox publication remain unverified.

## 2026-12-17 - Document Seedance native video API

- Added `docs/seedance-model-parameters.md` for the five requested Seedance 2.0 and 2.5 aliases. Covers native creation, media and duration constraints, draft reuse, task queries, downloads, callbacks and token usage. Preserved the existing relay, prices and routes.
- Checked the public API references and local plugin with 16 JSON payloads, including ten creation requests and five status/notification examples, plus syntax checks on three Bash blocks. Documentation only. Included in `bd3402036` for the authorized push to `origin/main`. Live generation and Apifox publication pending.

## 2026-12-17 - Keep task details available alongside generated media

- Local request to open successful task details in the default usage logs. Split Result and Details in the desktop task table and mobile cards. Result preserves media preview and full error dialogs. Details opens on every status and retains admin-only polling diagnostics. Legacy successful media URLs in fail_reason stay out of the error section.
- Verified frontend typecheck, targeted lint and formatting, production build, five media tests and sixteen temporary Vitest component cases using mock task records and artifact responses. Live deployment and real playback were outside this check. Source commit `1ffecbb7f` included in the authorized push to `origin/main`.

## 2026-12-17 - Refresh the MAGI-2 customer guide for Apifox

- Rewrote `docs/magi-model-parameters.md` for the native and Ark interfaces in plugin 1.1.0. Customer examples use the registered prefix-free paths and describe parameters, polling, signed playback, idempotency and settlement. Internal channel selection belongs in maintenance notes. Existing routing and compatibility aliases are preserved.
- Local verification covered 16 JSON examples, 6 Bash syntax checks, 7 creation examples against plugin routing and 5 task status examples against the response renderer. Included in `bd3402036` for the authorized push to `origin/main`. Apifox publication, production channel availability and live generation were outside this check.

## 2026-12-17 - Extend MAGI-2 official Sand AI requests

- Local request for official native and Ark options alongside DMC. The plugin supports Ark text and reference tasks, adaptive ratios, automatic duration, prompt enhancement, watermark, safety identifiers, Ark inline image/audio and output metadata. Channel constraints filter official-only submissions before dispatch. Existing DMC routes, fixed seconds pricing, refunds and download handling are retained.
- Automatic duration reserves 30 seconds. Successful tasks settle valid integer seconds using the shared pricing snapshot. Missing or invalid duration retains the reservation. Updated the API guide and project memory.
- Verified mock mixed-channel routing, automatic and fixed billing, missing/invalid duration safeguards, native and Ark downloads, targeted router, service and plugin tests, controller build and 22/22 preflight fixtures. Two JS adaptor usage validation failures reproduced on d13453142. Live generation, upstream asset IDs and rollout are unverified.
- Source commit `32dc722c4` included in the push to `origin/main`. Image rollout requires separate verification.

## 2026-12-16 - Add MAGI-2 video tasks for Sand AI and DMC

- Local customer request. Added the magi plugin, DMC native parts and Ark content routes, official path aliases, OpenAI video support and a customer parameter guide. Both channel modes use per-second task pricing, original submit credentials and gateway artifact paths. Channel URLs ending in /miga select DMC download authentication. Official signed downloads support on-demand URL refresh.
- Added automatic migration for MagiSubmission, scoped replay protection, recovery of acknowledged generation IDs and suppression of duplicate creates on ambiguous upstream failures. Retained the shared billing, failure refunds and 404 handling, other plugins and existing Vidu functionality.
- Verified the controller build, 22/22 plugin preflight fixtures, targeted plugin, polling, native route and artifact tests, and eight documentation JSON examples. SQLite and mock HTTP tests cover validation, explicit zero/false, both protocols, replay, interrupted submissions, downloads, refresh and refunds. Full router tests encounter TypeSafe, SEO and sitemap failures reproduced with a 51b43119d baseline overlay. Live upstream calls, other databases and production rollout remain unverified.
- Source commit `1506610d2` included in the user-authorized push to `origin/main`. Production rollout requires separate verification.

## 2026-12-16 - Tolerate transient HTTP 404 responses during task polling

- A third-party DoubaoVideo relay returned HTTP 404 shortly after accepting a task. Single and batch polling now keep querying the original task ID during the first 60 seconds. Three consecutive 404s after that window trigger the existing terminal failure and refund path. Other responses or transport errors break the streak.
- Task private data retains the total count, last occurrence and a bounded, redacted response summary for the admin task log and default UI. Customer views, channel selection, submission, settlement, timeout handling and immediate failure for HTTP 410 or explicit provider failure retain their existing behavior.
- Verified targeted Go polling, refund, model and task controller tests, controller build, default UI typecheck, production build, focused tests, lint and formatting. A local Doubao plugin simulation sent one create and four queries for the same ID through 404, 404, running and success. Two native Doubao duration tests also fail on baseline ca63ea87c due to numeric types. Live relay behavior and rollout remain unverified.
- Source commit `fa4da064f` included in the direct push to `origin/main`. Production rollout needs separate verification.

## 2026-12-15 - Display MAGI-2 output duration once

- Local correction in the default pricing catalog. A task priced solely by seconds now displays one localized duration price. Shared plugin selection keeps ordinary channel tool fees out of task pricing in the table and details. Preserved configured rates, discounts, explicit reference pricing, model metadata, and gateway settlement.
- Verified the catalog card and table using local React rendering with public pricing data. Each showed one ¥0.5 per second price. All 41 pricing tests, TypeScript check and production build passed. Existing formatting issues and model-details lint findings remain. No paid generation. Source commit `bb64d6313` included in the direct push to `origin/main`. Production rollout requires separate verification.

## 2026-12-15 - Channel purchase costs and supplier reconciliation

- Local request for both phases of channel profitability. Added channel cost settings, selected-channel and private task snapshots, daily finance aggregates, a monthly statement with optimistic concurrency, historical backfill and administrator routes. See `model/channel_cost.go`, `model/channel_finance.go`, `model/channel_statement.go`, the channel usage archiver, relay, polling and accounting hooks. Both migration paths create the finance and statement tables. Customer pricing and wallet settlement remain independent of procurement.
- Added cost rules to the default channel editor, monthly comparison, customer, group, channel, day and model breakdowns, statement entry and CSV export. Preserved the existing monthly token report, reset semantics, permission checks and catalog changes. Historical estimates require retained usage and use current procurement rules. Missing data suppresses corresponding estimates.
- Verified SQLite upgrade and duplicate archival, discounts, credit and token units, task completion ordering, statement conflicts, routing permissions, selected Go model and service tests, controller and router builds, frontend component and form tests, typecheck, lint, formatting, production build and diff checks. The full controller test package has pre-existing undefined test symbols such as `common.SupportsResponsesCompact`. No live billing, production migration, MySQL or PostgreSQL run. Included in the main push with `20ff78fd8`.

## 2026-12-15 - Preserve administrator-written video model descriptions

- The public pricing feed omitted the configured description of `viduq4-preview`. Removed descriptions from the provider keyword filter in `controller/pricing.go`. Kept the plugin identity, icon and tag filters, configured suppliers and billing expressions. The existing catalog card and details page consume the returned description.
- Reproduced the empty field with the reported text before the fix. Both public solution pricing tests in `controller/solution_pricing_test.go` and the controller build passed. Checked the live feed before the change. Post-deployment display verification is pending. Included in the main push with `20ff78fd8`.

## 2026-12-15 - Show customers the final relay outcome after retries

- Local fix for duplicate customer errors during gateway retries. Synchronous relay, legacy task submission and plugin submission snapshot each loggable channel failure. Dispatching another attempt stores the preceding error as internal type 8. If selection runs out, the last captured error remains visible.
- Personal, organization and API key queries filter internal attempts before counting and paging. Customer RPM excludes them. Platform logs include all attempts under the existing error type and preserve organization field redaction. Existing historical logs, routing, channel disabling, billing and refunds retain their behavior.
- Verified SQLite log tests including retries, workspace scoping, pagination and statistics, focused relay error and channel tests, controller build, gofmt and diff checks. The same eight model suite failures reproduced against the unmodified baseline. Existing controller test compilation errors limit suite coverage. Production, other databases and real upstream calls remain unverified.
- Source commit `27a7e810e` pushed to `origin/codex/relay-retry-log-visibility`. Main merge and live rollout pending.

## 2026-12-14 - Restore signed-in chat presets and synchronize Studio navigation

- Local fix for missing Chat Apps and conflicting header and sidebar tools. Authenticated dashboard and enabled cookie sessions receive the configured chat templates and gateway address. Anonymous responses keep the public navigation switches. The existing administrative status check still guards privileged fields.
- The default UI uses account-specific status queries and refreshes after preset or gateway edits. Preset links wait for the current response. The chat route uses the shared external frame with form, storage, popup and download support. Ordinary users follow site settings even with old preferences. Editable admin preferences, the independent header switch, existing routes and generation permissions are preserved.
- Verified the Go controller build and focused status/role tests, seven Studio navigation tests, TypeScript, scoped lint and formatting, and a production frontend build. The controller suite is blocked by unrelated test compilation errors. The two failing UI tests (organization model rates and ticket internal notes) also failed on the unmodified 4befda7da baseline. Live rollout and third-party embedded sign-in remain unverified.
- Delivery: source commit `08333f5e0` pushed to `codex/studio-navigation-presets` and verified on origin. Merge into main and live rollout pending.

## 2026-12-11 - Define the Agent model external experience site

- Added `docs/agent-experience-site-technical-design.md` for a standalone first-party experience site focused on the eight currently integrated Agent video models. The document defines scope, model IDs, browser-to-gateway architecture, API-key handling, `/v1/videos` task flow, model-specific forms, session history, security, observability, implementation stages and acceptance criteria.
- Preserved the existing OmniRouters API gateway as the source of truth for authentication, validation, billing, task polling, provider routing and artifact delivery. The experience site does not expose upstream provider names or duplicate provider integrations.
- Validation: reviewed the current Vidu model parameter guide and plugin model registrations. Documentation-only change, no runtime behavior changed and no deployment performed.

## 2026-12-11 - Complete the Vidu composition audit pricing example

- Local build fix from GHCR workflow run #827. The general-film pricing example omitted `compose_recorded` from `facts`, so plugin registration rejected the example as missing a schema key. Added `compose_recorded: false` to the pre-consumption 15-second example. Completed tasks still record `true` when the upstream response contains a successful composition record.
- Preserved the optional audit-only meaning of composition metadata and all billing facts and settlement behavior.
- Validation: inspected the failing workflow output, confirmed the example now includes the required key, and passed `git diff --check`. Local Go validation could not run because the Go toolchain is unavailable. Source commit `350ebb30f` was pushed to `origin/main`; GHCR workflow #829 passed on documentation follow-up commit `f0d44c401`.

## 2026-12-10 - Configure task video prices per usage credit

- Changed all eight task video model defaults to the single price expression `credits × 0.05`. The task pricing editor exposes one billable-credit price column for these model schemas. Catalog cards and details convert the configured credit price using the model's usage examples and show customer-facing video price per second. The provider name and raw credit usage are omitted from catalog price labels. Task logs retain audit facts for administrators and project an appropriate customer view.
- Updated the mock catalog, parameter guide, project memory and pricing editor regression coverage. Existing saved second-based expressions remain readable by the billing evaluator. Existing production prices are not automatically rewritten and need to be changed per model in the admin pricing page.
- Preserved all eight model IDs, task request/settlement paths, submit-time billing snapshots, existing Vidu integration behavior, and unrelated untracked deployment notes. No live Vidu task or production price mutation was performed.
- Validation on December 10 used the cached Go 1.26.10 toolchain. Vidu plugin tests, the jsplugin and service packages, the public catalog projection test, and the controller build passed. The default frontend typecheck and 15 pricing tests passed, including legacy price conversion, all eight display profiles and separate composition fees. Broader Go testing remains blocked by pre-existing controller test fixture errors, the options test database panic and a Doubao plugin assertion. Production deployment and paid billing remain unverified.
- Release commit titled `feat: price video solutions per usage credit`, prepared for the operator-authorized push to origin/main on top of header commit `4e8ffa782`.

## 2026-12-10 - Fix the Studio controller build

- The GHCR build for `f81688cc7` stopped at Go compilation because the Studio handler retained an unused relay-info variable. Removed the redundant initialization with a nil request and its import. The shared Relay handler initializes relay info from the validated chat or image request. Key authentication, group checks, and billing still use the existing route and middleware.
- Checked both Studio relay formats against the shared handler and ran the staged diff check. The local machine has no Go toolchain. Source commit "Fix Studio relay controller compilation" for push to origin/main and validation by the GHCR workflow.

## 2026-12-10 - Publish the Studio key and model restriction changes

- Consolidates the December 9–10 Studio authentication, key picker, shared dropdown, organization styling, and API key model preview and restriction entries in the source commit titled "Require existing Studio keys and show group-scoped model choices", for push to origin/main.
- Rechecked the default frontend typecheck and all three key drawer tests before publication. The local environment lacks Go, so the backend tests were not run locally.

## 2026-12-10 - Scope API key model restrictions to routing groups

- The default frontend key drawer queries the existing workspace-aware model endpoint for the selected group. Auto combines distinct model names from its permitted global candidates or the key's custom candidates. Existing selections survive group changes so switching groups cannot silently clear a model allowlist. The multiplier table keeps opaque column headings visible during internal scrolling.
- Updated the local mock and drawer integration coverage. Three drawer tests passed, including model choices for ordinary, inherited Auto and custom Auto groups. Frontend typecheck, scoped lint and formatting passed. Confirmed the table headings stayed visible after scrolling through the local demo rows. Production routing was not exercised. Local changes are uncommitted and unpushed.

## 2026-12-09 - Bill Studio requests through a selected API key

- Local feature based on the operator's decision. The chat and image studios list active, usable keys from the selected personal or organization workspace, store only the selected key ID in browser state, and send that ID on Studio relay requests. No available key links to key management. API-key list failures have a retry state. Fixed-group keys synchronize the Studio group selection and limit the visible group choices.
- Added server-side ownership/workspace lookup, key validity checks, quota and subscription context, IP allow-list enforcement, and request group validation before channel distribution. The reference-image source route retains login authentication without model distribution. Organization model and group discovery follows the selected workspace.
- The operator refined the composer interaction. The API key picker is now the first icon in the lower-left tool strip, with no separate row or management link. Chat and image composers use the same disabled key icon when no usable key exists, and image prompt entry is also disabled in that state. The local mock API keeps editable personal and organization demo keys in memory and supports status changes, edits, creation and deletion, with workspace scoping. Restarting the mock API restores its initial demo fixtures.
- Verified status disable/re-enable and delete persistence against the local mock API, plus workspace list count. Browser preview confirmed the composer layout and successful disable toast/status update. Frontend typecheck, scoped lint, `node --check mock/server.mjs` and `git diff --check` passed. Go tests and gofmt could not run because this environment has no Go toolchain. Live billing remains unverified. Changes remain uncommitted and unpushed.

## 2026-12-09 - Retire the UI redesign drafts

- At the user's request, removed the P0 brief and rollout plan added in `4ded5de6d` and updated the project memory. Deleted the local design-system draft, prototype worktree and branch, and stopped the loopback prototype server.
- Documentation-only cleanup on main. Verified the prototype branch and worktree were removed, and checked the scoped diff. Commit titled "Retire UI redesign drafts" for push to origin/main.

## 2026-12-09 - Define the OmniRouters UI redesign review

- The three feature entries below shipped to GitHub in `c3c108cd0` on `origin/main`. Before pushing, reran the default frontend typecheck and production build, Pancake service tests, and the focused invoice-access and historical-reconciliation controller tests. The latter included the production controller sources and their required test fixtures. Production rollout and live merchant payment validation are separate.
- Added a Chinese P0 product brief and staged UI redesign plan under `docs/ui-redesign/`. Documented personal and organization pricing, customer and administrator navigation, domestic and overseas differences, prototype acceptance and rollout criteria. This planning commit does not implement the proposed UI.
- Cross-checked implementation entry points and relative documentation links. The documents are review drafts. Source commit titled "Define P0 and staged rollout for the OmniRouters UI redesign" for push to `origin/main`.

## 2026-12-09 - Group personal profile settings by task

- Local UI request. The default profile uses a single content column with tabs for account bindings, account security, preferences and site-enabled identity verification. The security panel places two-step verification beside password management and brings together passkeys, login devices and panel access tokens. Preferences include language, notifications and permitted sidebar controls.
- Preserved existing settings deep links, permission checks, check-in availability and security dialogs. Added the security tab to route validation and translated its label across all maintained locales.
- Passed default frontend typecheck and scoped lint. Verified the ordinary-user local preview, disabled two-step verification with its enable action, simulated login device and empty token list. At 375 px the security panel and page fit without horizontal overflow. Live MFA enrollment and production deployment were not exercised. Included in the feature commit "Reconcile Pancake top-ups, expose overseas invoices and reorganize profile settings" for push to origin/main.

## 2026-12-09 - Open the invoice for an individual overseas recharge

- Local wallet request. The default recharge history places Invoice after Status, with the same provider-specific text actions in order history. Stripe opens the PDF or hosted invoice by saved invoice ID. Waffo Pancake resolves the checkout store, merchant order reference and one successful payment through merchant GraphQL so the link opens that payment's invoice with PDF download.
- Preserved personal and organization access checks, administrator visibility, and domestic invoice eligibility and accounting. No invoice credentials are stored in the database or list response. An unavailable or ambiguous provider record yields no invoice URL.
- Passed targeted Go service/model and controller regressions (including mock merchant and Stripe endpoints, historical store fallback, ambiguous payments and access control), five rendered action cases, scoped frontend lint, typecheck and production build. Real merchant invoices and the production deployment were not exercised. Included in the feature commit "Reconcile Pancake top-ups, expose overseas invoices and reorganize profile settings" for push to origin/main.

## 2026-12-09 - Reconcile Waffo Pancake wallet top-ups

- Local fix for historical wallet orders left pending. Registered a leased polling task for production payments, including legacy rows without session IDs. It queries the payer's scoped order and payment by merchant reference, verifies the charged USD amount, taxes, refund and order state, and reuses the existing wallet credit transaction. Checkout expiry without a provider order can also be confirmed by a signed, store- and session-matched event. Uncertain payments remain eligible for later verification. The default wallet history and admin task panel expose this distinction.
- Upgraded the official Pancake Go SDK from v0.3.1 to v0.20.0 for customer environment headers and webhook retry handling. Preserved idempotency for checkout and catalog creation. Production wallet settlements exclude test notifications. Existing subscription fulfillment, organization wallet allocation and Epay reconciliation keep their separate paths.
- Verified scoped Go service and controller regressions with a simulated TLS provider and SQLite, frontend typecheck, and whitespace checks. Covered historic provider inference, taxes, mismatches, refunds, missing orders, repeat queries, late success and duplicate credits. The targeted controller run compiled all production controller sources without unrelated stale test files. No live merchant query or production database migration. Included in the feature commit "Reconcile Pancake top-ups, expose overseas invoices and reorganize profile settings" for push to origin/main.

## 2026-12-08 - Configurable sign-in and registration media

- Local branding request. Site & branding / System Information accepts a shared HTTP(S) image or video URL. The option persists through the existing options table and appears in anonymous status responses. The default frontend detects media without requiring file extensions, restores the prior artwork on failure, and skips hidden media on narrow screens. Videos loop silently and respect reduced motion.
- The other authentication flows retain their existing artwork. Sign-in and registration methods and permissions are unchanged.
- Verified the Go preview build, frontend typecheck, production build, and four existing authentication UI tests. Scoped lint completed with five pre-existing warnings. In local Chrome, saved and cleared the option through the administrator form, played an extensionless WebM on sign-in, displayed an extensionless image on registration, and checked failure fallback and mobile network behavior. Local media fixtures only. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-08 - Organization workspace layout and activity details

- Local design feedback on the default organization's member-facing workspace. The header shows the selected organization and role. Section navigation, overview metrics, member identities, wallet history, pricing and key lists share responsive styles scoped to the workspace.
- The shared activity row identifies the actor and target, shows changed fields and negotiated model rates, and tolerates invalid historical detail JSON. Large rate changes can be expanded. Existing permissions, API requests, billing and historical data are preserved.
- Verified frontend typecheck, scoped lint, all six organization UI tests and production build. Used the existing local SQLite preview to exercise all seven owner tabs at 1366px and 390px and inspect overview and activity screenshots. No production deployment. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-08 - Organization routing grants and negotiated model pricing

- Local feature. Superadmins can set the default routing group, extra groups and organization-specific model factors from the directory. Changes use a revision check, migrate keys on the old default, invalidate their caches and record an organization activity. A revoked extra group is rejected on subsequent authentication. Personal group grants and personal model overrides stay independent.
- Both organization key editors support choosing an authorized group. The workspace pricing tab and organization model plaza resolve the same organization model factors as relay pricing. Organizational realtime audio uses the request policy, and async token recalculation uses the saved job group ratio. Global model prices and default behavior of existing organizations are preserved.
- Verified with SQLite route and billing tests, including permission denial, stale saves, group migration, withdrawal and reassignment, negotiated and free rates, and general pricing fallback. Scoped frontend tests, typecheck, lint and production build passed. Local browser preview exercised administrator configuration, member pricing, both key creation surfaces and catalog prices. The controller package's full test suite is blocked by pre-existing stale test symbols. No live upstream charges or external database deployment were tested. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-08 - Redesign the superadmin organization directory

- Local operator feedback on the default UI. The directory aligns organization, owner, balance and status. Organization details separate identity and moderation from balance, usage and request metrics. The record tabs now show totals, member roles, monthly limits and join times, key metadata, wallet transactions, usage and activity in context. On small screens each member's details stack within the row.
- Preserved superadmin access, reason-required suspension, lazy per-tab requests, paging and the metadata-only key response. No API or billing changes.
- Verified the organization directory interaction test, frontend typecheck, scoped lint and production build. Exercised directory search, all five tabs, the moderation dialog and 390px layouts (including a long organization name) in the local preview. The preview organization has empty wallet and activity histories. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-08 - Add platform organization oversight and suspension

- Local feature for investigating usage attributed to users with no personal keys. Superadmins can search organizations by organization or member, inspect paginated records, trace key ownership from usage logs, and view users' memberships and organization key metadata. The platform directory never returns organization key secrets.
- Suspension and restoration lock the organization and record the actor, reason and time in the same transaction. New organization requests and reservations are blocked during suspension. Outstanding charges, refunds and already-paid orders still settle to the original wallet. Personal accounts and individual key statuses remain independent.
- Verified with local SQLite, real Gin routes for privileged actions and both relay and read-only key authentication, scoped data, idempotent audit and wallet settlement, plus the default UI organization interaction tests, typecheck, production build and targeted lint. The model regression ran against production sources with its test dependencies because an unrelated model test still refers to the removed UpdateUserAccessToken. External databases and live deployment were not tested.
- Source commit titled `Add platform organization oversight and suspension` for push to `origin/main`.

## 2026-12-08 - Support HappyWan video generation in Alibaba Bailian

- Local feature based on the [HappyWan API contract](https://docs.bailian.console.aliyun.com/zh/model-studio/happywan-video-generation-api-reference) and [Bailian pricing](https://help.aliyun.com/zh/model-studio/model-pricing). Alibaba factory plugin 1.4.3 declares `happywan` and `happywan-prime`. The native video submission and query, OpenAI Videos and Responses share validation and conversion. Both models accept smart or 2–45 second duration, frame and multimodal references, edit and extension. Optional JPEG last-frame output is available alongside the video.
- The task pricing matrix exposes generated seconds and reference-video seconds per output resolution. Automatic output and unknown reference input reserve at most 45 seconds each. Valid completion facts settle independently. A total and one component can recover the other. A total alone cannot split the Prime tariffs. Wan3 retains its existing combined meter. Existing per-call pricing can be used for a flat task price.
- Verified Alibaba plugin and router tests, JS syntax, and 27 existing catalog/pricing tests. Corrected an existing test expectation for the default audio fact of wan2.6-i2v-flash. No live paid generation, cluster deployment or production price change.
- Source commit titled `Support HappyWan video generation in Alibaba Bailian` for push to `origin/main`.

## 2026-12-08 - Add monthly channel usage to the admin channel list

- Local feature. The default channel table and cards open a six-month report from the visible used amount. The report uses Beijing calendar months, supports earlier periods and per-model expansion, and shows recorded net quota and input, output, cache read and cache write tokens. The existing permissioned reset and upstream balance actions remain separate.
- Added two main-database tables and a resumable archive of retained consume/refund logs. Each interval and its checkpoint commit together. The app log cleanup archives first. Missing history is identified in the dialog. Historical dashboard buckets can contribute cache-only totals where matching consumption details are absent. New requests with consume logging disabled record the summary directly. The feature does not modify wallet settlements.
- Verified the source model with separate SQLite main and log databases, month boundaries, refunds, cache semantics, repeated archive attempts, reset, disabled logs and cleanup. Channel router tests, service tests, default UI typecheck and dialog interaction test passed. Full model tests still reference the removed UpdateUserAccessToken function and the full router suite has public SEO failures. Live production history, MySQL, PostgreSQL and ClickHouse were not tested.
- Source commit titled `Add monthly usage reports for admin channels` for push to `origin/main`. Deployment is separate.

## 2026-12-06 - Preserve upstream errors at Auto retry exhaustion

- Local fix for the reported single-group Auto key with two retries. The selector resets the retry budget only when another candidate group exists. If a text relay tries the remaining Auto candidates and none serve the request, it retains the previous attempt's error. Initial selection failures and actual lookup errors retain their existing handling.
- The default model detail group row uses the API's group success rate and the same formatting as the selected group's summary. Individual bars retain their bucket rates. Sampling still uses the configured exclusions and existing historical counters.
- Verified single- and multi-group retry termination, controller error identity for 400 and 502, missing initial channels, and the metrics tests. A local SQLite metrics replay gave 100% for 53 successes plus 16 excluded 400s and 98.15% after adding a 502. The default frontend type check passed. Rendered the detail page with the reported uneven bucket sizes and verified both percentages show 76.81%. Source commit titled `Preserve upstream errors when Auto retries are exhausted` for push to `origin/main`. Production rollout pending.

## 2026-12-04 - Route native Responses lifecycle calls to their creating upstream

- Added per-channel capabilities, default UI configuration/locales, scoped origin storage and migrations, retrieval, cancellation, deletion, input items, stream resumption and input counting. Existing compaction, ordinary generation, native tools and plugin retrieval keep their own handlers. Documented the public endpoints and the limits of provider detection.
- Background submissions persist encrypted pricing/reservation context before exposing the queued ID. Workers poll the original upstream credential and claim settlement across nodes. User reads do not charge. Expired unresolved usage releases the reservation when possible. Interrupted or partial financial updates are retained for review without automatic recharging.
- Local validation used Go production packages, actual Gin routes, simulated OpenAI and Azure upstreams, SQLite balance/ownership tests, disconnect and pricing regressions, plus the default UI type check/capability round-trip. Full model and controller test packages have unrelated obsolete test references (including UpdateUserAccessToken and SupportsResponsesCompact). Ran the worker test with all controller production sources. No production provider or external database calls.
- Source commit titled `Support the Responses lifecycle across upstream channels` for `origin/main`, together with the disconnect fix below.

## 2026-12-04 - Retain Responses usage after downstream disconnects

- Local billing fix in the native Responses SSE handler and shared scanner. Collect terminal usage and token details before delivery. On downstream cancellation or a write/flush failure, suppress further downstream writes and use the existing bounded drain. Keep failed delivery visible separately from upstream completion. Preserve the existing settlement entry point, wallet fixed-price rules and separately metered subscription tool fees.
- Text and audio settlement flag unresolved disconnect usage in the consume log and admin metadata. Token subscriptions release estimated tokens instead of debiting them. No migration, retroactive charges, or additional provider requests.
- Verified with Go 1.26.10, simulated SSE and SQLite accounting tests, including delayed terminal usage, bounded timeout, canceled/failed delivery, cache details, explicit zero counts, wallet reservations and token subscription settlement. Two unrelated assertions (Seedream reservation and AlphaSearch format type) also fail against HEAD. No production test.
- Included in the Responses lifecycle source commit above after the user authorized the combined push.

## 2026-12-04 - Honor personal extra group grants in Auto key settings

- Local fix in the personal token controller. Read the authenticated key owner's current group and extra grants for create, edit and inherited Auto defaults. Share the configured-group check with the admin key editor and relay. Preserve the explicit order, current permission checks at request time, subscription restrictions and organization key isolation. Global Auto configuration and pricing are unchanged.
- Verified the screenshot scenario in SQLite through the token handlers and route candidate resolver. Covered ungranted, granted, revoked and non-global Auto candidates, as well as organization isolation. All 18 top-level tests from the selected token controller files and the full service suite passed. Fixed test recorder and database setup for those token tests. External DB integration cases were skipped. Unrelated channel/model/stream test sources still block the full controller test package. No live deployment test.
- Source commit titled `Honor extra group grants when saving personal Auto keys` for push to `origin/main`.

## 2026-12-04 - Repair channel ordering and service regression tests

- Local test maintenance. Use the default UI order established by `b27dcec4a` and `bfeaf578b` (Sub2API followed by New API). Update service fixtures for unique user identities, relay error types and current single/batch polling interfaces. Assert recorded search usage takes precedence over the legacy count, model-specific query pricing and raw input token counts for weighted 12-hour writes.
- The old failed-task refund sweep is absent from `RunTaskPollingOnce`. Exercise the live batch poller's stale-update guard, candidate filtering and explicit retry after a funding failure separately. Automatic retry of an already failed refund remains a production coverage gap. No production selection, pricing, settlement or refund behavior changed.
- Verified all 257 top-level service tests locally with SQLite and all eight selected channel and log tests with Bun. Source commit titled `Repair channel ordering and service regression tests` for `origin/main`.

## 2026-12-04 - Optional requested model name in channel responses

- Local relay and default UI change. Channel extra settings can return the request alias in Chat Completions, Responses and Messages. The option defaults off on new and existing channels. Rewrite the protocol model field at the downstream write boundary, including SSE lifecycle events and converted replies. Routing and usage accounting retain the original data. Admin usage logs can show the observed upstream model and the client-facing model separately.
- Verified native Chat and Responses, cached usage, conversion, escaping, retry across channels, Messages start events, unchanged content and the settings round trip. Built all channel adapters and the service package, type checked and built the default UI. In a four-worker in-memory benchmark the median for 256 Chat SSE writes was 49.2 µs off and 60.8 µs on (three runs). Production latency and rollout were not tested. Broader suites have existing failures in the New API channel ordering assertion and service task billing test compilation.
- Source commit titled `Add per-channel requested model names in responses` for push to `origin/main`.

## 2026-12-03 - Split SeedAudio reference pricing in the admin editor

- Local default UI change. The model and Doubao plugin pricing editors share the catalog's five reachable audio scenarios. Administrators edit fixed charges and minute prices, including reference generation with and without video. Read existing minute expressions, legacy per-second task tiers and inherited model expressions. Keep custom rules accessible as expressions and preserve saved data when the panel opens. Backend usage, currency and existing production pricing are unchanged.
- Verified 41 pricing and editor tests, including edit/reopen, fixed charges and legacy reference prices, and the default UI type check and production build. Ran the actual expression emitted by the editor through the Go billing engine for all five 30-second scenarios including a fixed charge. Local validation only. Source commit titled `Split SeedAudio reference pricing in the admin editor` for push to `origin/main`.

## 2026-12-03 - Show SeedAudio minute prices in the model catalog

- Local default frontend change. The catalog card shows the selected group's minute-price range. The detail page lists generation from text, reference generation with and without video, dubbing and stem separation for each group. Both use the operator's linear duration expression, effective group/model ratio and configured currency display. Kept API samples, settlement, classic UI and production configuration intact.
- Verified all 37 pricing library tests, default UI type check and production build, and both public routes in Edge with mock pricing, CNY at 1:1 and base/discount groups, including a 390 px viewport. No live pricing or generation request. Source commit titled `Show SeedAudio minute prices in the model catalog` for push to `origin/main`.

## 2026-12-03 - Distinguish SeedAudio reference video pricing

- Matched the Ark model-pricing table to validated request roles. Doubao 1.7.1 reports `has_reference_video` for audio generation with video input, preserving all previous task enum values, seconds, settlement and operator prices. Added a video example to the model usage profile.
- Verified the four per-minute tariffs through the real expression settlement path with seven input combinations, including mixed media, false client-provided classifications and distinct final versus billable durations. `go test ./plugins -run '^TestSeedAudio' -count=1` passed. No live generation or pricing changes. Source commit titled `Distinguish SeedAudio reference video pricing` for `origin/main`.

## 2026-12-03 - Add synchronous SeedAudio 1.5 generation to the Doubao plugin

- Local feature in the Doubao 1.7.0 plugin, Ark route aliases, scoped relay CORS and the default model catalog. Both public paths accept the same four audio task types. The public alias resolves to the official dated model and the synchronous result retains the requested audio tracks, subtitles and video links. Published model samples use the audio payload.
- Task pricing uses `audio_seconds` and `audio_task`. Reserve up to 360 seconds or 2160 total seconds for separation; settle the reported `usage.duration_ms` with millisecond precision, independent of post-processing and track count. Kept Seedance, Seedream, existing host protocols and operator-defined prices. An unreadable successful generation response cannot trigger an automatic resubmission.
- Verified alias authorization and model restrictions, all four task shapes, usage bounds, renderer output, expression settlement, legacy adjustment, no-retry handling, catalog inference, and existing Seedance billing via focused Go tests. JS syntax and the default UI production build/type check were checked. A broader video test selection still has two previously documented integer-type assertions in `doubao_seedream_profiles_test.go`. No paid Ark call or production deployment.
- Source commit titled `Add synchronous Doubao SeedAudio generation` for `origin/main`.

## 2026-12-03 - Improve dark theme contrast for the public navigation logo

- Local change to the default public header: lift the configured OmniRouters logo on dark backgrounds while keeping its source, proportions and loading state. Light theme and other site brands retain the existing styling.
- Verified component bundling with Bun and dark variant generation with Tailwind. No full app build or production check. Local only; not committed or pushed.

## 2026-12-02 - Align mobile binding with the profile account cards

- Local default frontend fix. The profile displays the mobile number next to email in the shared account binding grid. Its Bind or Change action opens the verification form directly in a profile dialog. Added the mobile card label in all seven locales.
- Preserved the SMS feature switch, masked number display, independent old and new verification codes, and existing sign-in flow after binding.
- Default frontend type checking, production build, scoped lint and all 38 UI tests passed. Binding tests used mocked APIs without sending SMS.
- Source commit titled `Align profile mobile binding with account cards` for `origin/main`.

## 2026-12-02 - Integrate SMS with the default sign-in method chooser

- Local UI fix following reports of the SMS button above the email and WeChat screens. The default sign-in page now owns the mobile mode alongside email and official WeChat. All three entries use the same button dimensions. The mobile screen uses the shared back navigation, a full-width submit button and a separate password switch.
- Kept SMS delivery, API contracts, second-factor redirects and existing account actions. Tested the default frontend in Chromium at 320, 375 and 1440 pixels with local API fixtures. Checked entry visibility, return navigation, SMS disabled, password switching and button alignment. Frontend type checking, production bundling, scoped lint and all 37 UI tests passed. External SMS and WeChat services were simulated.
- Published in `3a3dbaaec` on `origin/main`.

## 2026-12-02 - Store Tencent Cloud SMS credentials in system settings

- Follow-up to the SMS account feature. Administrators can enter Tencent Cloud SecretId and SecretKey in Authentication > Tencent Cloud SMS. The pair is encrypted with the site's stable secret or a shared credential seed and stored in shared options, synchronized by the existing option polling. Blank fields preserve the stored pair, while legacy environment variables remain a fallback.
- The settings API never returns credentials. A configured marker is returned instead. Existing SMS templates, registration, login, recovery, binding, rate limits and auth-version invalidation are preserved.
- Verified SQLite controller regressions without environment credentials, credential encryption and reload, scoped Go tests, default frontend type checking, production build, scoped Oxlint and 37 UI tests. Live Tencent delivery, MySQL, PostgreSQL and multi-node production polling remain untested.
- Published in `780e7d2b0` on `origin/main`.

## 2026-12-02 - Add Tencent Cloud SMS account access

- Local account feature across the Go user model, migrations, auth handlers, SDK sender, settings and default frontend. Mainland mobile numbers support registration, code login, password recovery, first binding and verified replacement. A replacement requires codes for both numbers. Existing registration rewards, password and email accounts, numeric usernames, and second-factor checks remain supported.
- Configure one approved single-code template per purpose under Authentication. Credentials live on each server. The feature defaults to off. Cluster-wide send limits, purpose-bound single-use challenges and auth version updates use the shared database.
- Verified a production Go binary, default frontend type checking and production build, scoped lint, 37 frontend tests and SQLite HTTP regressions with a simulated sender. Controller regressions compiled the package's production files with the selected tests because unrelated legacy tests have compilation errors. Live Tencent delivery, MySQL, PostgreSQL and external Redis were not exercised.
- Published in `71f7bff35` on `origin/main`.

## 2026-12-02 - Improve ticket reading, reply recovery and public reply notifications

- Local support workflow change in the ticket model, controller, service, API routes and default frontend. Explicit, versioned read acknowledgements preserve unseen replies. Ticket lists and conversation errors offer separate retries. Public replies and internal notes use separate in-page drafts. Request IDs allow safe retries after a lost reply response. Automatic closure rechecks eligibility at write time.
- New public staff replies enqueue email in the same transaction. The worker uses the existing SMTP or Resend configuration, validates the current owner email, and links to the authenticated ticket without copying conversation content. Existing tickets, internal notes, user replies, invoice links and configured closure times keep their existing behavior.
- Verified SQLite ticket and invoice-email regressions (temporary overlay for unrelated legacy service tests), route registration, all 34 Vitest tests, 6 login redirect tests, full default frontend type checking and production bundling, scoped frontend lint, a separately installed classic bundle matching the image build layout, and a full Go binary build. Email delivery used a simulated sender. Production inboxes, MySQL and PostgreSQL were not exercised.
- Published in `5315d14cb` on `origin/main`.

## 2026-12-02 - Improve organization finances, member administration and usage drill-down

- Local product change spanning the organization models, migrations, authenticated controllers, default frontend, seven locales and mock API. Wallet transfer confirmation shows the source, destination, display amount and estimated organization balance. Request IDs scope retries to one user and organization. The ledger, debit, credit and activity commit together. New clients can page the entire ledger and filter it by date, type or transaction ID. Legacy unpaged wallet and token clients keep their response shapes.
- Management activity identifies the actor, target and changed values for invitations, membership changes, ownership, key changes and transfers. Wallet activity links to its exact transaction. History starts at rollout. Member usage, remaining limits, search, utilization sorting and enabled-key impact use the existing organization permissions and UTC quota month. Invitations show their lifecycle and inviter. Key and usage queries support filters and stable key-ID drill-down. Organization statements retain Beijing calendar months.
- Tabs load their own data, surface errors with retry, and reset filters on workspace changes. Personal and organization data stay scoped. The default page's rendered integration tests cover request sequencing, errors, ordinary-member visibility and lost transfer responses.
- Local verification: organization model and HTTP regressions on SQLite, route registration, 31 frontend tests, forced full TypeScript check, production bundle, scoped lint and seven-locale key coverage. Targeted Go suites used temporary test overlays to isolate unrelated incompatible tests. The full router suite has independent failures in existing tests. Production, external Redis, MySQL and PostgreSQL were not exercised.
- Published in `ed0e0a37c` on `origin/main`. The pre-change router sources also reproduce the missing-plugin and public SEO test failures.

## 2026-12-02 - Restore default frontend type checking and fit the console header on phones

- Fixed the 27 diagnostics reproduced by a forced TypeScript build. Added the UI tests' missing development dependencies and a Vitest entry point. Aligned model pricing defaults, conversion snapshots and nullable selections, and kept the existing normalization for historical channel test modes. Existing backend pricing and payment paths are preserved.
- Older image models now use the default reference image configuration. The code editor honors its autofocus and placeholder settings. The searchable combobox forwards its accessible name and required state and positions the option list within the active drawer or in the document body.
- The authenticated header keeps its home and search controls compact and lets workspace names shrink on phones. A Chrome fixture with long site and organization names reproduced a 624px header on a 375px viewport before the fix. Tested the statement and profile pages at nine widths from 320 to 1440px after the fix, including opening the workspace menu and search dialog.
- Forced full frontend type checking, production build, targeted lint, 28 Vitest checks, 25 targeted Bun regressions and a frozen offline Bun installation passed locally. Browser measurements used emulation and synthetic data.
- Published in `bd9fae7c3` on `origin/main`.

## 2026-12-01 - Reconcile cash payments, wallet activity and API usage on the statement page

- Local feature requested for the default Reconciliation Center. Personal CNY top-ups use verified payment records and link to the wallet credit by merchant order and user. Payment refunds use each recorded refund date and amount. Wallet subscription purchases use the debit stored on the completed order. Missing evidence is counted separately. Existing order verification, invoice availability, payment settlement and wallet balances retain their existing behavior.
- Added a scoped, paginated statement overview and daily/model drill-down to the existing usage logs. The preview and downloadable reports share a cutoff, display settings and accounting rules. Cash, wallet value, usage refunds and subscription tokens remain distinct in the PDF, Excel and CSV outputs. The default UI includes self/customer selection for administrators, exact one-digit ID lookup, the original-order detail, and timezone labels for statements (UTC+8) and monthly member quotas (UTC).
- Expired archives are cleared after seven days. The retained metadata supports paginated history and regeneration under the original account, date range, language, cutoff and recorded display settings, subject to current authorization and source data retention. Older history already deleted by previous cleanup cannot be recovered. The local demo API follows the new overview and history response shapes.
- Local validation used synthetic data. SQLite service and HTTP checks covered a 950 CNY payment, a 1,000 CNY wallet credit, a 40 CNY wallet purchase, cross-month refunds, scoped logs, stored rates and expiry. Report tests checked the Chinese and English archives. The built UI was exercised in a local browser, including account lookup, order details, model-filtered logs and regeneration. The full report package and direct router regression passed. Model/service tests used a local overlay for three unrelated incompatible test files. The local mock passed 122 HTTP checks. Targeted frontend lint and the production bundle passed. The localized 375-pixel statement body fits its container and the table scrolls within it. The existing shared header can extend past the viewport. Project-wide TypeScript checking still reports pre-existing diagnostics outside the changed billing code. Production workloads, MySQL, PostgreSQL and ClickHouse were not exercised.
- Published in `0f26377dc` on `origin/main`.

## 2026-12-01 - Unify completion bars in system task history

- The default system task panel shows successful runs with the same full progress bar and percentage, including historical runs with no saved percentage. Other states continue to use reported progress only. A successful Epay poll with zero payments, expirations and errors now reports how many orders it checked and that there were no new payments or expirations. Other outcomes keep their detailed counters. All seven locale entries were checked. Order polling and payment settlement are unchanged.
- Local React rendering checks passed for historical success, reported live progress, waiting and failed states, zero reminders and both Epay summaries. The default frontend production build and targeted frontend lint passed.
- Published in `6b54967de` on `origin/main`.

## 2026-12-01 - Clarify task outcomes and expire missing Epay orders

- System task history displays completion for successful tasks without percentage reports and renders recorded Epay reconciliation counts and invitation reminder totals, including zero. Partial results and errors can appear together. Tasks that report a percentage retain their progress bars. All seven default UI locales were updated.
- Pending Epay top-ups expire on their next eligible check when the configured gateway explicitly reports an unknown order. Existing unpaid orders retain the 24-hour threshold. Query errors retain the retry policy, and late verified payments remain idempotent. No gateway deletion is performed by the poller.
- The SQLite and mock HTTPS controller regressions passed with the existing test overlay: a seven-hour-old missing order expired, an existing unpaid order stayed pending, delayed callbacks credited once and V2 query failures remained distinct from a missing order. Local React rendering checked counts, partial failures, completion, real progress and missing historical summaries. Default frontend production build, targeted lint and whitespace checks passed. The live order and merchant response have not been inspected.
- Published in `618e8e4c7` on `origin/main`.

## 2026-12-01 - Describe the invoice ledger without naming the payment provider

- Updated the default frontend ledger description shared by customer invoicing and finance management. All seven translations now describe paid and invoiceable amounts for personal CNY wallet recharges. Payment verification, historical orders and eligibility rules retain their existing behavior.
- Checked both component callers, parsed the seven catalogs, verified the rendered translation key and ran the Git whitespace check. Validation was source-level.
- Published in `88b63aae8` on `origin/main`.

## 2026-12-01 - Manage recharge invoicing from payment settings

- Added a three-mode recharge invoicing control to the default payment gateway settings and localized all seven supported catalogs. Root users can save the mode with the existing system options API. Each cluster uses its saved setting, with the existing environment variable as the initial default. Customer and finance routes, payment evidence capture and email delivery follow the selected mode. The wallet invoice-information card retains its independent visibility control.
- The invoice delivery worker stays idle while issuance is disabled and resumes polling when enabled. Existing invoice eligibility, balance accounting and PDF permissions are preserved.
- Verified root option updates, invalid-value rejection, SQLite persistence and route access across all modes. The email worker resumed after starting disabled. Targeted service and controller tests used the existing test overlay for unrelated compilation errors. Router regression also passed directly. Default frontend production build, targeted frontend lint and whitespace checks passed. Live multi-node propagation and production email delivery remain unverified.
- Published in `973a71f25` on `origin/main`.

## 2026-12-01 - Reconcile pending Epay wallet orders

- Added a default-on scheduled system task for personal and organization Epay wallet orders. It queries the configured HTTPS merchant endpoint using the legacy key-based API or RSA-signed V2 API, verifies the merchant, order and two-decimal checkout amount, and feeds confirmed payments into the existing transaction. The scheduler reserves capacity for ongoing orders while draining old records. Legacy records with the Epay merchant order prefix for the payer and a compatible method can be adopted. Subscription payments and other providers retain their existing settlement paths.
- The local unpaid expiry policy is 24 hours, requiring an explicit unpaid or order-not-found result. Expiry allows later authenticated payment with matching amount and gateway receipt. Locally expired orders get daily checks until an unpaid check at least seven days after checkout. Transport failures, credentials errors, amount mismatches, signatures, refund indicators and unknown payment states never trigger expiry or wallet credit. Polling stops on redirect and requires HTTPS. The task can be disabled via `EPAY_ORDER_POLL_ENABLED=false`. Administrators can identify it by its translated name in system tasks.
- The new due timestamp, composite index and durable invoice receipt use GORM migration on the existing recharge table. Conditional state updates and the current wallet transaction protect callback and polling races. The receipt allows local retry when invoice history is temporarily unavailable. Existing payment guards, organization wallet credit, referral idempotency and post-payment notifications remain in effect.
- Targeted SQLite and local TLS gateway tests passed for legacy and RSA queries, lost notifications, an overlapping signed callback, old and recent unpaid orders, unknown orders, historical provider markers, amount mismatches, gateway failure, late payment, duplicate credit and replay of an invoice evidence failure. Personal/admin history and affected wallet settlement tests passed with a temporary overlay for pre-existing unrelated test compilation issues. A broader organization referral test failed independently when its fixture inserted a duplicate empty invite code before settlement. The default frontend built and the local demo was refreshed. MySQL, PostgreSQL and a real merchant gateway remain unverified.
- Release verification: targeted controller, model, router and service tests passed on SQLite with the existing test overlay. The default frontend production build and staged whitespace check passed.
- Published in `cae61a695` on `origin/main`.

## 2026-12-01 - Show the complete personal wallet recharge history

- Customers requested access to older recharge orders. The personal history endpoint now counts, paginates and searches orders across all dates. The ownership filter includes personal orders with a null or zero organization ID and requires the current user ID. The wallet keeps its existing order-number matching, sort order and page sizes.
- SQLite route tests covered a 400-day-old successful order with a null organization ID, a 31-day-old pending order, a second page, exact and wildcard searches, and exclusion of another user’s and the payer’s organization orders. The administrator history regression also passed. In the running local preview, the same demo wallet showed four orders after the fix, up from three. Its October 1 order appeared in the list and exact search, two pages returned all four orders once, and a different account could not find that order. Database testing used SQLite.
- Published in `cae61a695` on `origin/main`.

## 2026-12-01 - Find recharge orders by customer in administrator billing history

- Finance requested customer lookup while investigating old Epay orders. The admin history endpoint accepts an exact positive user ID and a literal case-insensitive username substring in addition to its existing trade-number filter. Filters apply to the order count and paginated results across the full history. The personal and organization endpoints keep their existing ownership and time scopes.
- The default wallet's administrator order dialog adds the lookup options, shows account names alongside IDs, and translates payment states. Pending orders show their checkout amount. Failed or unfamiliar provider states have their own display. The Epay callback, wallet credit, manual completion and order states are unaffected by searching. The platform only confirms Epay wallet top-ups automatically on a verified successful notification and does not poll or age out old pending orders.
- The admin route regression passed directly on SQLite, including numeric usernames, literal wildcard characters, deleted payers, organization orders, old pending orders, exact counts, and permission checks. Local HTTP tests on the preview verified ID validation, combined filters and account ownership. The default production frontend built, and lint, formatting and locale checks passed. Browser tests exercised all three search modes, localized pending status and checkout amount, empty results, invalid ID and failed-query recovery, ordinary-user scope, and a 390 px layout. Frontend type checking still reports 27 baseline diagnostics outside these changes. Epay settlement regressions passed with the existing model test overlay. Production merchant transactions, MySQL and PostgreSQL were outside this validation.
- Published in `cae61a695` on `origin/main`.

## 2026-12-01 - Trace wallet invoice applications to operators and recharge orders

- Local finance and support requested the operator behind each action and a customer-visible record of the payments that funded each application. New events capture the operator’s ID, account name, display name and role, including the originating administrator in a delegated session. Known staff actions from older records can show the current account name separately. Customers see milestones, return or rejection reasons and their own replies. Internal finance notes and evidence references are restricted to administrators. Each email retry and provider outcome records its attempt.
- Added owner-scoped invoice details, a paginated recharge ledger for customers and finance, bidirectional links between payments and applications, and exact finance searches by application ID, official invoice number or recharge order number. Finance can verify a payment or record a completed refund directly from its order. Source eligibility, verified CNY amounts, existing reservation and credit-note rules, per-cluster invoicing mode and administrative role boundaries continue to apply. An eligible payment awaiting verification shows an unknown paid amount and contributes zero to the available balance. An account-wide adjustment explains the difference when refunds on an allocated order reduce the funds available from other orders.
- Users and finance can export the current date, verification status and order filters. UTF-8 CSV uses integer-fen amounts formatted in yuan, explicit UTC+08:00 payment times and the billing export package’s text-cell handling. An export over 10,000 rows asks for a narrower range. Issuance emails open the requested application after sign-in. OTP and OAuth preserve the validated site-local destination, with OAuth bound to the provider and state.
- Targeted Go regressions and an isolated SQLite, HTTP and local SMTP run covered a discounted CNY 950 payment, cross-order allocation, delegated and public histories, withdrawal, full PDF download, order lookup, inclusive/exclusive date boundaries, CSV scope, refund and verification replays, and credit notes. Browser checks exercised both directions of navigation, date export before searching, the prefilled refund form, and denial of another customer’s invoice. MySQL, PostgreSQL, real payment and external mail providers and production were outside these tests.
- The default frontend production build, formatting and lint checks for the invoice UI passed. The frontend type check reported 27 existing diagnostics compared with 28 on the original baseline. The two focused invoice route tests and the billing CSV package passed directly, and the affected model, controller, email and service tests passed on the existing temporary overlay. The full router suite reproduced the same three plugin/SEO failures on an independent archive of baseline `54199908a`. All 16 login-return regression cases passed. In a clean browser, the captured local email led through password and actual TOTP authentication to the matching invoice and PDF action. External OAuth callbacks were simulated. Demo data and OTP enrollment were isolated from production.
- Published in `cae61a695` on `origin/main`.

## 2026-12-01 - Add cumulative invoicing for verified wallet payments

- Added Finance → Invoice issuance to the default frontend. Customers can see available, reserved, and invoiced amounts, submit a partial amount across several verified payments, follow the application, and download the PDF. The API rechecks identity and the bound email on application and resubmission. Personal and enterprise applicants use their verified invoice titles. Document downloads verify ownership. The existing recharge history, receipts, and provider invoice links remain available in the wallet.
- Added Administrator → Invoice Management for reviewing applications, verifying historical payments, registering historical invoices and refunds, recording red-letter amounts, and uploading the official PDF. The ledger allocates integer fen, serializes writes per wallet, and releases reservations on withdrawal or rejection. Issuance stores the PDF and queues a notice in one transaction. The worker uses the current bound email and the configured site address. Finance can retry definite email failures and see uncertain delivery outcomes. Historical entries are backfilled without sending notices.
- Added the per-cluster `ACCOUNT_INVOICING_MODE` setting. `disabled` is the default. `prepare` captures eligible CNY Epay payments and allows finance reconciliation. `enabled` also opens customer applications and downloads, formal issuance, and email delivery. Existing wallet credit and Stripe receipts retain their own paths. An Epay callback commits wallet credit first and requests a retry if writing its payment evidence fails. A replay can write the missing evidence without crediting the wallet or notifying the customer again.
- Manual payment verification checks the recorded checkout amount when an order has a snapshot. An amount mismatch returns HTTP 409 `invoice_payment_mismatch`. Finance can verify historical orders that lack a snapshot against payment records.
- The affected Go packages built. Targeted SQLite tests covered allocations, concurrent reservations, refunds and red-letter handling, callback retries, authorization, document access, email delivery, and identity encryption. The route tests ran directly. Other targeted packages used a temporary test overlay for unrelated baseline compilation errors. An isolated HTTP run tested email binding, a CNY 1,000 recharge paid at CNY 950, multi-order allocation, PDF permissions, local SMTP delivery, and retry after SMTP rejection. The default production frontend built and invoice source formatting and lint checks passed. Type-check diagnostics matched the existing baseline. Actual payment platforms, production history and mail delivery, MySQL, and PostgreSQL remain unverified. Browser checks covered all three preview roles, resubmitting a note after an administrator returns an application, and downloading a PDF through the original email link after sign-in with the invoice sidebar hidden. The invoice content fit a 390 px viewport. The shared header overflow also reproduced on the existing wallet page.
- Targeted model and Epay controller regressions passed on local SQLite using the same test overlay. Entering CNY 9,500 for a CNY 950 payment left invoiceable funds and verification audit entries empty. After the correct callback and its replay, the ledger held CNY 950 in invoiceable funds and the wallet still showed one credit. A matching callback also reused the payment evidence recorded by manual verification.
- Published in `cae61a695` on `origin/main`.

## 2026-11-30 - Upstream fixes for model routing, protocol usage and Claude function tools (batch 2)

- Integrated `50a976702` (#8480). Requests for a model missing from every eligible group return HTTP 404. A configured model with no usable channel or an unresolved lookup error returns 503. Token subscription plans check the resolved model and return 403 `access_denied` for a model outside the plan, including pinned-channel requests. The existing token group order, user grants, subscription group restrictions, plugin model names and channel filters still govern selection. The extra model-existence query runs only after selection fails.
- Integrated `c53dcf335` (#8333). OpenAI Chat and Responses conversions populate Gemini `cachedContentTokenCount` from the upstream cache-read detail. Cached input stays within `promptTokenCount`. The converter preserves native Gemini usage snapshots and forwards a trailing usage frame after content finishes.
- Integrated `5f8525d83` (#8431). Claude `output_tokens_details.thinking_tokens` reaches OpenAI reasoning detail and the canonical billing snapshot. Streaming retains reported detail across events, honors an explicit zero and treats thinking tokens as part of the cumulative output. Existing input and cache accounting continue to use the provider snapshot.
- Integrated `5ff8157dd` (#8476). Chat and Responses function tools project object branches of top-level `oneOf`, `anyOf` and `allOf` into a Claude `input_schema`. The changes preserve nested parameter schemas, common or combined required fields, typed alternatives and top-level definitions. Branch constraints or references that cannot be moved safely produce a field-path error. The unified converter reports the rewrite for its strict loss policy and forwards explicit tool `strict` values. Responses coverage applies to the conversion library. The built-in Claude channel’s direct `/v1/responses` adapter entry point remains unimplemented.
- Go 1.26.10 built the affected gateway and `relaykit` packages. All 30 SQLite routing cases passed with the channel cache enabled and disabled (60 subtests). Four authenticated HTTP calls against mock upstreams passed through channel selection and settlement. Responses and consume logs were checked by request ID. Both Gemini response modes reported 1,000 prompt tokens including 800 cached, 5 output and 1,005 total. Both Claude response modes preserved 40 thinking tokens within 120 output tokens and settled on 120 output tokens.
- Targeted tool-schema, registry and protocol tests passed. All 18 selected request, response and stream snapshots passed. A separate 15-case snapshot run passed 14. The remaining Claude-to-Responses image request adds `detail: auto` and also differs on the batch 1 baseline. Existing compilation and assertion failures still limit the full suite. Live upstreams, production deployments, MySQL and PostgreSQL were outside this validation.
- Both selected batches are integrated. The three independent asynchronous settlement risks documented in [project memory](../project-memory/decisions/maintenance.md#支付回调与异步结算) remain open for a separate reconciliation. Other upstream changes remain outside this sync. Source commit `2b44380fc9b504716e1302e8c8397eec438149a1` was pushed to `origin/main` after batch 1. [GHCR run 46346166979](https://github.com/1412212638/OmniRouters/actions/runs/46346166979) completed successfully, including the build, registry push and published tags.

## 2026-11-30 - Upstream fixes for payments, asynchronous tasks, account recovery and relay usage (batch 1)

- Integrated `1a395c76a` (#8422). The Epay top-up notification, subscription notification and subscription browser return check the signed RSA merchant ID against the configuration used to verify the callback, before touching the order. The existing MD5 flow, payment amounts and order locking still apply.
- Integrated `4407b8470` (#8201). The scheduler, polling query and timeout sweep use the terminal task status so an `IN_PROGRESS` task at 100% can still settle on success or refund on failure or timeout. Existing status compare-and-swap, task pricing and legacy timeout rules continue to apply.
- Integrated `00056f5db`. Login by email and password recovery require one exact normalized address. Username login retains priority. Recovery uses the stored recipient, encodes the reset URL, consumes a valid code once and revokes that code if delivery fails. Password changes retain session-version invalidation.
- Integrated `1c63cc8c9` (#8345). Parameter override comparisons distinguish request value errors from invalid channel rules. Image conversion preserves typed adapter errors and stops retrying ordinary conversion failures. Channel auto-disable still honors actual upstream errors, channel configuration failures and operator-configured status codes and keywords.
- Integrated `3333fc676` (#8193). Gemini audio fallback totals valid 16-bit PCM frames across chunks and estimates 25 tokens per second when output usage is missing. Nonempty images retain the 1,400-token fallback. Provider-reported completion, forwarded billing snapshots, cache and tool input details, and the project's quota saturation audit remain available to settlement.
- Go 1.26.10 built the affected backend packages. Targeted tests passed for GET/POST Epay callbacks, repeat top-ups, SQLite polling and settlement, account lookup, mock email delivery and concurrent token consumption, image relay and channel auto-disable, Gemini audio usage and disconnect settlement. Existing test compilation errors in other test files, one AlphaSearch assertion and two Gemini tool-signature assertions limit whole-package coverage. Production, MySQL and PostgreSQL were outside this run.
- Source commit `8d8c31d4c` was pushed to `origin/main` and verified against the remote branch before batch 2 began. [GHCR run 46342598177](https://github.com/1412212638/OmniRouters/actions/runs/46342598177) published its image. Model availability, protocol usage detail and Claude tool schema changes are deferred to batch 2. Other upstream changes are outside these two batches.

## 2026-11-30 - Highlight discounted group prices in model details

- Applied the catalog discount factor to model-detail price colors, including token tiers, tool calls and grouped task pricing. The effective multiplier still calculates amounts.
- Default frontend production build and 35 pricing tests passed. Deployed colors have not been visually verified. Source commit `66830fc3e` was pushed to `origin/main`.

## 2026-11-30 - Restore catalog model discount badges

- The catalog card, table and discount filter use the model discount for the group supplying the displayed price. Group-only discounts, free pricing and effective unit prices are preserved.
- The default frontend production build and 35 pricing tests passed, including the 7.2 × 0.15 case and switching groups. Deployment has not been verified.
- Source commit `feb980684` was pushed to `origin/main`.

## 2026-11-29 - Align catalog tier prices with billing multipliers

- Fixed the public pricing API and default catalog to combine the applicable group and model factors, including customer overrides. The tier table displays both factors, the effective product, the token unit and the pricing formula. Tool rates retain their per-call units. Existing settlement and rule priority are preserved.
- The default frontend production build and 34 pricing tests passed. The SQLite pricing endpoint test passed in isolation with its existing database fixture. The full controller test package has unrelated compilation errors, and targeted frontend lint reports existing findings. The deployed UI has not been verified.
- Source commit 9bbb8545b was pushed to origin/main.

## 2026-11-28 - Manage and edit user API keys from the administrator user list

- An administrator can open a user's API key list, create a general key, edit the same settings available in the normal key editor, and enable or disable it. Editable settings include group, Auto routing, expiry, quota, model limits, IP allowlist, and permission to query the owner's quota. Lists expose masked keys. The frontend reads the list in pages of 100 so it can show all keys up to the configured per-user limit. The full key is returned once after creation and the response disables caching. Subscription and campaign keys remain visible without general-key edit actions.
- The endpoints are nested under the administrator-authenticated user routes. Creation and updates use the critical rate limit and write operation audit records without recording key material. Updates bind the token to the selected owner and preserve the existing token cache invalidation path. Group and Auto-route values are checked against the target user's current groups, and finite quotas are bounded by the same limit as ordinary API keys. Non-Auto groups clear Auto-only settings. New keys inherit the user's current group and use the normal unlimited-quota key behavior.
- Added Gin/SQLite regression coverage for masking, complete settings updates including explicit false values, Auto routing, invalid groups, exhausted-key status handling, and preventing cross-user token edits. The default frontend production build and targeted Oxlint passed. The repository-wide TypeScript check still reports existing errors in unrelated files. The formatting check reports existing formatting issues across the repository, including touched files. Go tests and gofmt could not run because Go is unavailable in this environment. MySQL, PostgreSQL, and deployed UI behavior remain unverified.
- Source commits `9789285c9` and `efd6df03f` were pushed to `origin/main`.

## 2026-11-28 - Open the user dashboard from administrator user actions

- The default user management menu offers one-click sign-in for enabled ordinary accounts. A successful switch opens the full user dashboard in a new tab and changes the shared sign-in in existing tabs. The initiating administrator session is revoked. Independent sessions on other browsers or devices stay valid.
- The browser-only administrator endpoint commits the 15-minute user session, administrator session revocation, and security audit entry in one database transaction. Later dashboard request audit entries retain the acting administrator ID. The current user role is checked before granting access or rotating the impersonation session. The existing UserSession migration adds the impersonator ID column. Ordinary account sign-in and existing API token authentication continue to use their established paths.
- The frontend serializes automatic refresh and account switching when the browser offers Web Locks. Responses for the prior user are discarded when the shared user ID changes. The switch leaves the current page in place if the browser blocks the new tab or the API rejects the request.
- The Gin/SQLite route tests, default frontend production build, targeted lint, 12 frontend refresh tests, and Chrome checks with mock API responses passed. The frontend-wide type check still reports 28 diagnostics outside the touched code. Broader Go testing reported failures in a SQLite auth fixture, a CORS assertion and public SEO tests. MySQL, PostgreSQL and production browser behavior are pending verification.
- Feature commit `1e17b4bc0` contains the source changes. This commit and the publication-status update are pushed to `origin/main`.

## 2026-11-28 - Group model pricing rules by billing group

- Long rule lists made models difficult to locate on the default Group Pricing page. The visual editor now shows collapsed billing groups with their rule counts. Model-name search ignores case and surrounding whitespace, displays and opens matching groups, and counts only matching rows. Each group has 15 rows per page, sorted by model name, with independent paging.
- All existing columns, customer overrides, expiration indicators, and rule actions remain available. New or moved rules open their group and page. The existing group save continues to use the complete configuration across the three model rule maps.
- The production frontend build, targeted lint and formatting, seven locale checks, and mocked Chrome tests passed. Browser coverage included independently paged groups, deleting the only row on the final page, cross-group search, adding and editing rules, saving with active filters, and a 390px viewport. The repository-wide frontend type check still reports existing errors. Live settings were outside local validation.
- Source commit `c0c05ac75a2ba02f5278c138fa7f8efc96d56ece` is part of the combined publication to `origin/main` with this log update.

## 2026-11-28 - Send quota alerts at most once per 24 hours by default

- The user approved editing the threshold in the site’s balance unit and requested one quota alert per day by default.
- Wallet and subscription quota alerts share a per-user window that starts on the first send attempt. The default allows one attempt every 24 hours. Existing environment overrides still apply, and other notification types keep their defaults. The in-memory path serializes checks and associates each entry with its own expiry.
- Redis and in-memory regressions passed ten runs with concurrent attempts, an attempt just before expiry, and a new attempt at expiry. Startup verification confirmed the quota default, the general default, and explicit environment overrides. Production overrides were outside local validation.
- Source commit `c0c05ac75a2ba02f5278c138fa7f8efc96d56ece` is part of the combined publication to `origin/main` with this log update.

## 2026-11-28 - Show the low balance alert threshold in balance units

- Users needed to enter a balance amount in Profile → Settings & Preferences. The existing input exposed the stored quota units.
- The default profile screen displays the amount and current balance unit and converts edits back to quota at save time. Existing saved values retain their precision when users save other preferences. The personal settings endpoint and low-balance notification behavior retain their existing contract.
- Reviewed settlement and notification rate limiting. A qualifying settlement can attempt one notification when the balance is below the threshold. The quota alert defaults were updated in the entry above. Deployed environment values were outside local verification.
- The frontend production build, targeted formatting and lint, seven locale checks, and existing Redis and in-memory rate-limit tests passed. Mocked browser tests covered CNY, USD, custom currency, tokens, precision, decimal edits, and invalid input. The repository-wide frontend type check still reports existing errors.
- Source commit `c0c05ac75a2ba02f5278c138fa7f8efc96d56ece` is part of the combined publication to `origin/main` with this log update.

## 2026-11-28 - Reset recorded usage for one channel

- An administrator requested a way to clear the accumulated usage displayed for a channel.
- The default channel table and cards show a confirmation action beside the usage amount. The action uses `channel.operate`, resets the selected counter, refreshes the lists, and records the channel ID in the audit log. Tag totals follow the refreshed channel data.
- Channel resets advance an internal database version. Accounting reads that version when it queues a channel delta, and batch writes apply only to the current version. This adds one read per queued channel delta and preserves batched writes. Ordinary channel edits protect the counter and version. Upstream balance queries, user settlement, historical logs, and the channel copy options retain their behavior.
- The isolated SQLite test used two database connections and exercised an already-drained batch, a queued delta, another channel, repeated and missing-channel resets, a stale channel edit, and new signed deltas. Router permission and registration tests, the default frontend production build, targeted formatting and lint, and seven locale checks passed. Playwright with mocked APIs covered confirmation, cancellation, error recovery, the table, narrow cards, tag summary rows, and a read-only administrator. Repository-wide frontend type checks and controller/model test package builds still hit existing errors. MySQL, PostgreSQL, and deployed multi-node traffic were outside local validation. During an upgrade, the node that runs migrations and all usage writers need the new version for reset ordering to apply across nodes.
- Source commit `c0c05ac75a2ba02f5278c138fa7f8efc96d56ece` is part of the combined publication to `origin/main` with this log update.

## 2026-11-28 - Show the recorded amount paid in the administrator funding ledger

- An administrator needed to reconcile a 1,000 wallet credit with a 950 discounted recharge.
- The default user management dialog shows credited amount and amount paid side by side. Its administrator endpoint matches the current page's paid top-up entries to successful personal orders by user and order reference. Epay amounts use the same two-decimal rounding as checkout. The order history lacks a currency snapshot, so the dialog shows the recorded number. Gifts, adjustments, and entries without a reliable payment amount show a dash.
- Cumulative funding totals continue to use credited quota. The self endpoint continues to return aggregates and the administrator endpoint applies its existing role checks. The change uses the existing orders and funding records.
- The Go model and controller built, and isolated SQLite controller tests covered the discount, rounding, zero, pagination, filtering, missing or out-of-scope orders, and self-access privacy. The default frontend production build, targeted lint and formatting checks, and locale checks passed. Playwright verified the administrator dialog with simulated orders at 1,280px and 390px, including both amounts, the dash, explicit zero, pagination, and narrow-screen scrolling. The full Go test package builds and repository-wide frontend typecheck hit existing unrelated errors. Production data was outside local validation.
- Source commit `c0c05ac75a2ba02f5278c138fa7f8efc96d56ece` is part of the combined publication to `origin/main` with this log update.

## 2026-11-26 - Request streaming usage for Volcengine Messages conversion

- GLM-5.3 returned text and zero final output and cache-read tokens on the Volcengine channel. The user's retest after switching the channel to OpenAI type returned populated final usage.
- Ordinary Volcengine requests converted from Messages to Chat Completions now retain `stream_options.include_usage=true` to request the final usage frame described by the [Volcengine Chat API](https://docs.volcengine.com/docs/ark/chat-api?lang=zh). Special Base URLs use the native Messages adapter, and the non-streaming conversion omits the streaming option.
- The shared stream handler now counts Chat Completions content and tool calls for Messages requests with an unset relay mode. When the upstream omits usage, the estimate appears in `message_delta` and includes tool overhead in `total_tokens`. Streams with reported usage continue to use upstream cache figures, and content is delivered incrementally.
- Volcengine package tests and targeted OpenAI stream and Claude conversion tests passed using cached Go 1.26.10. The OpenAI-to-Claude response and stream golden cases passed. Broader tests hit existing Responses lifecycle assertions, missing symbols and a duplicate test in the relaykit request registry, and an undefined `assert` in `relay/common/override_test.go`. Channel 1's Base URL and raw SSE are pending, as is post-deployment verification.
- Source commit and push status: `fix: request Volcengine streaming usage`, pushed to `origin/main`.

## 2026-11-26 - Finalize OpenAI Chat streams converted to Anthropic Messages

- Local reason: GLM-5.3 Anthropic streaming verification ended after `message_start` and content without `message_delta` or `message_stop`; the gateway's retained output did not identify the upstream channel or final frame.
- Changed: expose the OpenAI Chat-to-Claude stream finalizer and invoke it after processing the final chunk in the legacy OpenAI stream handler. The finalizer is idempotent, so normal `finish_reason` responses do not duplicate terminal events; it closes open blocks and synthesizes terminal events for successfully completed streams without a finish chunk. Failed streams do not receive a synthetic success terminal.
- Preserved: incremental content delivery and estimated/final usage handling. This fixes the converter path but does not establish that GLM-5.3 uses this path; native Anthropic passthrough or a truncated upstream stream requires separate channel-level evidence.
- Validation: `git diff --check` passed. The targeted Go test and `gofmt` could not run because Go is not installed or available on `PATH` in this environment.
- Source commit and push status: `fix: finalize Anthropic stream responses`, pushed to `origin/main` per the user's request.

## 2026-11-26 - Separate cached input in Anthropic Messages responses

- Local reason: customer evaluation found OpenAI-to-Anthropic Messages responses counted cached input in `usage.input_tokens`.
- Changed: always subtract cache-read and cache-creation tokens from OpenAI `prompt_tokens`, clamp the uncached remainder to zero, and keep cache quantities in their Anthropic fields. Non-stream responses and streaming final usage share this conversion. A streaming `message_start` uses available upstream usage when present; when cache usage has not arrived yet, it reports zero input and the final uncached usage is reported in `message_delta`.
- Preserved: immediate response streaming and the full OpenAI usage snapshot in billing metadata. Exact cache statistics cannot be present in `message_start` when the upstream only reports them at the end; buffering the full response would be required to delay that event until exact usage is known.
- Validation: targeted converter tests passed for cache-read-only, cache-creation, non-stream usage, early stream usage, and final stream usage. OpenAI-to-Claude non-stream and stream golden cases passed. Broader relaykit tests remain blocked by pre-existing unrelated compilation and assertion failures.
- Source commit and push status: committed as `fix: separate cached input in Anthropic usage` and pushed to `origin/main`.

## 2026-11-25 - Refine reconciliation center translations

- Local reason: the user asked whether the reconciliation center translations were literal and requested more natural wording where needed.
- Changed: refine the French, Japanese, Russian, and Vietnamese reconciliation center titles and billing-period descriptions to use clearer local accounting terminology.
- Preserved: the English source strings, Chinese wording, other page labels, and all billing behavior.
- Validation: locale JSON parsing, targeted formatting and lint, and the default frontend production build passed. Limitation: no external native-speaker review was performed.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 - Rename billing, organization, and wallet navigation

- Local reason: the user requested clearer sidebar and page titles for reconciliation, organization management, and account top-up.
- Changed: rename the default frontend entries to Reconciliation Center, Organization Management, and Account Top-up. Update their corresponding page titles and adjust reconciliation and organization page descriptions. Add translations for all supported locales.
- Preserved: organization wallet labeling in organization workspaces and the existing wallet, billing export, and organization workflows.
- Validation: locale JSON parsing, targeted formatting and lint, default frontend production build, and `git diff --check` passed. Production deployment settings were not checked.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 - Allow administrators to export a user's bill

- Local reason: administrators need to select a user and generate that user's billing statement for reconciliation.
- Changed: the default billing export page searches users for administrators, binds report history and downloads to the selected account, and carries the requesting administrator identity into the asynchronous job for authorization checks. Personal and organization export access remains on the authenticated billing route.
- Preserved: organization manager checks, personal account scoping, existing report retention and formats, and legacy queued task compatibility.
- Validation: Go production packages `service`, `controller`, and `router` built successfully. The default frontend production build and targeted oxlint passed. The focused service test package could not compile because the existing `service/task_billing_test.go` mocks do not match the modified task polling interface. Full frontend typecheck is also blocked by existing errors in unrelated features and missing test dependencies.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

Entries are ordered by their recorded dates, newest first. Dates and same-day ordering reflect the original records.

## 2026-11-25 - Summarize L3 by model

- Local reason: L3 is a model bill within the selected period. The user asked to combine rows from repeated requests for the same model.
- Changed: L3 uses one row per model and billing unit, with usage, posted charges (including precharges and additional charges), refunds, savings and net usage. L1 retains missing-model usage, wallet movements and paid order counts. The export job reads usage history in batches, and retains daily groups for the other report dimensions. The former 25,000 raw usage-record limit now applies to retained usage groups and separately to financial records. ZIP size remains bounded at 2 MiB.
- Preserved: individual records in the usage-log UI, billing and settlement rules, date and workspace authorization, stored legacy archives and download paths.
- Validation: the default frontend build, renderer and focused SQLite regressions passed. Pagination, scope isolation, refunds, and units were checked. The local preview generated a full archive from 100,000 simulated requests across 20 models and verified 20 L3 rows, 5,000 requests per model and 10 USD net usage. Existing test suite limitations remain. Production and hundred-million-row performance have not been measured.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 - Align billing exports with the configured display unit

- Local reason: the user wanted exported amounts to match the site's USD, CNY, or custom-currency display mode and requested more useful L1–L3 bills.
- Changed: capture display mode, currency symbol, exchange rate and quota base when queuing a report. Convert quota-backed values in all four levels according to that snapshot. Separate usage and refunds, wallet inflows and order payments in L1, add a breakdown by billing source, group L2 resources by posting month and key, and split signed usage, wallet movements and recorded order amounts into separate L3 columns. When available, use the original task key, reported timing, recorded settlement amounts and the existing order-to-funding link.
- Preserved: billing and settlement logic, scope rules, Tokens subscription units, historical orders without a verified payment currency, and completed archives. In legacy quota-only mode, raw quota and subscription Tokens use distinct labels.
- Validation: Go renderer tests and focused SQLite pipeline checks passed. The local default preview used real export jobs against synthetic SQLite data in USD, CNY and a custom currency. Workbook and CSV amounts were checked against the same records and PDF totals. Existing full-suite compilation limitations from above remain.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 - Polish and localize billing exports

- Local reason: the user requested richer bills based on the supplied L0–L3 examples and a per-export choice of Simplified Chinese or English.
- Changed: rebuilt the default dashboard export form and history, persisted the file language, and improved all four exports. L0 includes account/period metadata, net consumption by unit and source reconciliation. L1 formats the overview and model/day/member sheets. L2 adds key name, usage dates and recorded savings. L3 adds posting month, recorded savings and the available precharge/settlement snapshots. The Chinese PDF embeds a small Noto Sans SC subset under OFL.
- Preserved: existing billing, refund and scope rules, and standard archive filenames. Reports created before language was added resolve to English. Missing historical amounts and currency remain unverified or blank.
- Validation: production Go packages and default frontend built, the isolated SQLite export regression passed, and a local Go preview exported personal and organization statements from simulated SQLite records. Checked Chinese and English PDF rendering, XLSX contents, ZIP integrity and cross-level net totals, including a supplemental charge and full refund. The default frontend billing files passed targeted lint. Existing unrelated Go tests and full frontend typecheck still have compilation errors, and the existing classic package dependency conflict required a local build-only embed stub for the default preview.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 — Billing export center

- Reason: local feature work requested for an L0–L3 billing export center based on the supplied billing statement examples.
- Changed: added asynchronous billing export tasks, personal and organization authorization, retained ZIP archives containing PDF, XLSX, resource CSV, and detail CSV files, and the default frontend billing export route with local preview data and downloads. Added the billing export task to migrations, routing, sidebar, system task labels, and locales.
- Preserved: existing wallet, organization, subscription, usage-log, and sidebar grouping customizations. Export normalization deliberately excludes prompt text, generated output, media URLs, and secret contents.
- Validation: `go build ./service ./controller ./router`, `bun run build`, targeted Oxlint, locale JSON parsing and `git diff --check` passed. Service tests remain blocked because existing `service/task_billing_test.go` mocks do not match the task polling interface. Full frontend typecheck reports existing errors in unrelated features and missing test dependencies.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-25 - Group the console sidebar by purpose

- Local reason: wallet and subscriptions were mixed with profile and support links under Personal.
- Changed: renamed the general group to Platform Features and introduced Billing & Payments for the wallet and personal subscription plans. Account & Support now holds the remaining personal links. The organization workspace shows its wallet under Billing & Payments and management under Organization. Added labels in seven locales.
- Preserved: Studio, admin navigation, routes, role restrictions, and URL-based sidebar visibility using the existing admin and user settings.
- Validation: verified personal and organization groups by switching workspaces in the local mock preview. Frontend build, targeted Oxlint, locale checks, and `git diff --check` passed. Full frontend typecheck reproduced the same errors as the pre-change baseline in other files. Production settings were not tested.
- Source commit and push status: included in commit `feat: add billing exports and reconciliation center`, pushed to `origin/main`.

## 2026-11-24 - Clarify total token count in usage-log details

- Local reason: the total-token row appeared before cache and image details, and cache semantics differ between upstream formats.
- Changed: moved Total Tokens to the end of Token Breakdown. Anthropic usage totals include separately reported cache reads and writes. OpenAI-style totals remain input plus output because cached tokens are already part of input. New logs use `usage_semantic`; older Claude logs fall back to the existing Claude marker. Cache-write totals use the normalized aggregate when present to avoid adding TTL subcategories twice.
- Preserved: upstream usage records, billing calculations, log storage, and existing input/output/cache detail rows.
- Validation: default frontend production build and targeted Oxlint passed, as did `git diff --check`. The formatter check reports pre-existing formatting issues across this already-modified details component and other unrelated files, so no whole-file formatting rewrite was applied.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Reduce repeated information in usage-log details

- Local reason: the basic-information view repeated response time and token totals, while reasoning settings appeared outside their related section.
- Changed: moved model, request status, start/end time, response time with FRT, request path, and token identity into Overview. Input/output/total Tokens now live together in Token Details. Removed the separate model/status and KPI strip.
- Preserved: all logged values, billing calculations, permissions, and non-token detail sections.
- Validation: frontend production build, targeted Oxlint, and `git diff --check` passed. Verified the local preview renders model/status, derived start/end times, response duration, request path, token identity, and input/output/total Tokens in their requested sections. Existing admin-only and billing detail sections remain available.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Show readable pricing tier conditions

- Local reason: configured tier names such as `standard` and `long_context` did not tell users which prices applied.
- Changed: the default model detail price table and usage-log list and drawer share a formatter for comparable token tier conditions. Later simple branches include applicable earlier boundaries. Compound branches fall back to a description that makes no unsupported range claim. Added fallback labels in seven locales.
- Preserved: original tier IDs, matched-row highlighting, stored expressions and pricing calculations. Unsupported conditions retain the configured tier label.
- Validation: verified both sides of the 272K boundary in the local model detail and the matched long-context row in usage logs. Focused formatting checks covered two- and three-tier boundaries, non-round thresholds, compound conditions, and custom labels. Production build passed. Full typecheck reports 28 existing errors outside the changed files. The two touched pricing components still have existing lint findings outside the new labeling logic.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Show asynchronous task settlement in usage log details

- Local reason: show the amount charged at video submission and distinguish the final charge from a refund or an additional charge.
- Changed: the default usage-log detail sheet shows task ID, submission charge or known precharge, final charge, and the refund or additional charge according to the log record. Failed-task full refunds show the returned amount and zero final charge. Partial refunds retain the recorded tier breakdown for administrators when an expression is present. Added labels in seven locales.
- Preserved: existing billing records and permissions, tier highlighting for text calls, desensitized JSON for request records, and backend settlement behavior. Reports with no price adjustment have no separate settlement record under the existing backend behavior. Preview samples exist only in the local preview SQLite database.
- Validation: verified both text tier highlights, a video precharge, a partial refund, an additional charge, and a failed task refund in the local browser. Frontend production build and targeted lint and formatting passed. Full frontend typecheck reports 29 existing diagnostics outside usage logs.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Group call JSON in the request trace tab

- Local reason: keep the input and output of a request together in the usage log detail sheet.
- Changed: the default frontend now shows both JSON sections under Request Trace, expanded by default with independent collapse controls. A copyable request metadata block follows them. Requests with logging disabled show the profile setting that applies to future calls. Added all new labels and help text to seven locales.
- Preserved: existing log-type eligibility, redaction, empty states for older or incomplete records, and administrator-only audit and raw-data tabs. The metadata block uses request fields already available in the log. API responses and billing are unchanged.
- Validation: verified the local video example with `fps: 30`, independent collapse, the disabled-logging state, metadata, and administrator tabs in the browser. Frontend production build, targeted lint, formatting, locale checks, and Git whitespace checks passed. Full frontend typecheck still reports 29 existing issues outside usage logs.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Open common usage log details in a side sheet

- Local reason: keep the usage-log list in context and make it easier to compare adjacent requests.
- Changed: the default frontend's common log detail opens in a right-hand sheet on desktop and fills the viewport width on mobile. The header has request ID copying and same-page log navigation. The basic information tab starts with available request metrics, and the active tab body scrolls independently under the header and tabs. Navigation labels cover all seven locales.
- Preserved: the existing billing breakdown, filtered input and output JSON, admin-only audit and raw data, model diagnostics and each entry's log-type visibility rules. Task and drawing logs retain their existing details. No API or billing changes.
- Validation: tested desktop and 390px previews with a local SQLite copy and simulated logs. Confirmed navigation and JSON tabs, frame rate display, administrator audit access and regular-user restrictions, and Escape with focus restoration. The frontend production build, targeted lint and formatting, locale checks, and Git whitespace checks passed. The full frontend typecheck reports 29 pre-existing diagnostics outside usage logs. No live deployment was tested.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-24 - Record video frame rate in usage logs

- Local reason: video enhancement requests included `parameters.fps`, but the input JSON summary only retained `parameters.resolution`.
- Changed: allowlisted numeric `fps` in JSON input summaries and documented the existing logging privacy boundary in project memory.
- Preserved: source video URLs, prompts, and generated content remain excluded from these summaries. Logging preferences, request forwarding, and billing are unchanged. Historical logs are not backfilled.
- Validation: reproduced the missing field, then passed targeted `TestCallIOLog` tests covering numeric frame rates and omission of media URLs and text. The tests used a temporary Go overlay excluding `model/user_update_test.go`, which references the existing undefined `UpdateUserAccessToken` helper. Go formatting and Git whitespace checks passed. No live deployment was tested.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-22 - Define the maintained frontend surfaces

- Local reason: the user confirmed that ongoing UI maintenance targets the default frontend and catalog model plaza.
- Changed: clarified the maintained surface, catalog component ownership, classic-surface scope, and runtime configuration checks in AI rules and project memory.
- Preserved: existing frontend implementations, theme settings, and shared functionality.
- Validation: checked component ownership against the pricing entry point, local Markdown link targets, and Git whitespace. The user's screenshot shows the selected settings for that instance; production configuration was not independently queried.
- Source commit and push status: commit `5ccd5ec82d8fd61a9a46e38502e8cad36ffd16ba` (`Improve usage log token details and pricing labels`) pushed to `origin/main`.

## 2026-11-22 - Publish project memory and audit changes

- Local reason: publish the approved project-memory rules and pending registration audit and wallet adjustment logging work together.
- Changed: project memory and AI rules, chronological change log, account-linked password registration auditing, named audit actions, and affected-user wallet adjustment logs with localized display and tests.
- Preserved: existing project conventions, registration and wallet behavior, operator audit records, and existing log history.
- Validation: default frontend production build, targeted Oxlint, Markdown link checks, and Git whitespace checks passed. The earlier focused SQLite tests are recorded in the entries below; Go was unavailable on PATH for this publication check. Production behavior was not retested.
- Source commit and push status: this entry accompanies the source commit intended for push to `origin/main`; GitHub Actions handles image publication.

## 2026-11-22 - Make project memory an AI work rule

- Local reason: the user relies on AI for ongoing repository work and requested a project-memory rule.
- Changed: require task-relevant memory reading, source verification, and updates for durable project context in AGENTS.md and CLAUDE.md; clarify the workflow in the memory index and record the rule in its changelog.
- Preserved: existing project conventions, application behavior, and unrelated worktree changes.
- Validation: checked the rule text and local Markdown link targets and ran Git whitespace checks. Behavior depends on the AI tool loading its applicable project instructions.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-22 - Organize change log chronology

- Local reason: dated entries were scattered across the log in mixed chronological order and heading levels.
- Changed: ordered dated entries newest first and standardized their heading level, retaining each recorded date, entry content, and same-day relative order.
- Preserved: existing historical details, undated subsections, and uncommitted worktree entries.
- Validation: checked entry preservation, chronological order, Markdown heading structure, and Git whitespace. Historical dates were retained as recorded and were not independently verified against every commit.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-22 - Establish project memory

- Local reason: adopt the project-memory portion of the supplied reference for this repository.
- Changed: added a sourced project memory index, state, maintenance decisions, source adoption record, and memory changelog, with a brief entry in AGENTS.md.
- Preserved: existing project rules, application behavior, and unrelated worktree changes.
- Validation: checked local Markdown link targets and Git whitespace. Repository facts were checked against the cited files. Production configuration and historical decision rationale remain unverified.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Make password signup activity traceable in audit logs

- Local reason: repeated signup, check-in, key creation, and settings activity was difficult to correlate because password signup did not have an account-linked audit event and check-in and settings updates used generic labels.
- Changed: after a password signup creates a user, the existing request audit records the account ID, username, client IP, and password registration route. Check-in and settings updates have named actions in the default audit UI, with registration and check-in labels in all seven locales.
- Preserved: registration and Turnstile behavior, verification and reward rules, API key permissions, OAuth flows, audit access controls, and payload redaction. Registration requests that fail before account creation are outside this audit addition.
- Validation: focused SQLite controller and audit middleware tests passed, as did the default frontend build, targeted Oxlint, locale key checks, and Git whitespace checks. Full frontend typecheck remains blocked by existing unrelated errors. Production registration and browser rendering were not exercised.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Show manual balance adjustments in usage logs

- Local reason: manual quota changes produced an operator-owned audit entry, which was absent from usage logs filtered to the affected user.
- Changed: successful add, subtract, and override actions also write a system entry to the affected user's personal usage logs. The default list and details dialog render the localized operation summary.
- Preserved: operator-owned audit entries, the wallet funding ledger, quota arithmetic, and organization filtering. The user-facing entry omits the operator's identity, IP address, and private note. No historical backfill was performed.
- Validation: focused SQLite controller tests covered all three adjustment modes, rejected adjustments, admin username filtering, personal and organization visibility, and private field exclusion. Default frontend build, targeted Oxlint, and Git whitespace checks passed. Repository-wide frontend typecheck reported existing errors outside the changed files. No live instance was exercised.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Publish top-up thresholds and interface copy

- Source commit: `f6b5fd948` (Add tiered top-up discounts and refine interface copy). This publication entry supersedes the local-only status in the four entries below.
- Validation: the focused Go payment tests, default theme production build, classic discount calculation checks, locale JSON parsing, and Git whitespace checks passed before publication. The existing local classic build dependency conflict remains documented below.
- Push status: the source commit and this publication record are included in the same push to `origin/main`. GitHub Actions handles the image build.

## 2026-11-21 - Shorten the English model catalog navigation label

- Local reason: use “Models” in the top navigation.
- Changed: both themes display “Models” for the English catalog link and its navigation setting.
- Preserved: the default catalog page title and existing localized discount badges shared by the active card and table.
- Validation: verified all seven default navigation translations, the classic English label, and the English and Chinese badge text for a 0.6 ratio. Targeted Oxlint and Git whitespace checks passed. Browser rendering was not retested.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Improve English interface copy

- Local reason: wallet, catalog, and console labels used literal translations and inconsistent terms.
- Changed: revised 99 English locale entries across the default and classic themes. Standardized wallet top-up terminology and the public model catalog label. Clarified subscription, identity verification, usage, and referral copy. Default payment settings now show mode-specific discount labels and help, and use a translated discount phrase in both desktop and mobile views.
- Preserved: existing translation keys, routes, pricing, discount matching, and payment behavior. The new threshold label is translated into all seven default-theme languages.
- Validation: default frontend production build, targeted Oxlint with four existing warnings, English locale and interpolation checks, localized discount badge checks, and Git whitespace check passed. Browser rendering and classic production build were not retested for this copy change.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Refine English wallet top-up labels

- Local reason: use standard wallet terminology in the English recharge interface.
- Changed: the default wallet's English tab reads “Top Up”. The amount label in the form and confirmation dialog reads “Top-up Amount”.
- Preserved: locale keys, other translations, and all payment behavior.
- Validation: verified both labels in the English locale JSON and traced their wallet component references. Git whitespace check passed.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Support recharge discount thresholds

- Local reason: custom amounts between preset recharge amounts should qualify for the applicable promotion.
- Changed: added the opt-in `payment_setting.amount_discount_by_threshold` switch to both payment settings themes. When enabled, the highest configured positive threshold at or below the requested amount supplies the discount for the full recharge. Epay, Stripe, Waffo, and Waffo Pancake use the same resolver in quotes and order creation. Quote responses include the applied rate for the default confirmation dialog. The classic wallet applies the same threshold rules to its display.
- Preserved: existing exact-match behavior by default, the saved discount map and preset amounts, fee calculations, credited quota, group ratios, payment currency, Creem fixed-price products, and the default wallet's promotion carousel.
- Validation: isolated Go recharge and provider pricing tests passed, including threshold boundaries, between-threshold amounts, legacy exact matching, and fees. The default frontend production build, targeted Oxlint, classic discount calculation checks, locale JSON parsing, and Git whitespace checks passed. The local classic build reported a `date-fns-tz` dependency resolution conflict. No live payment was submitted.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Publish the wallet and request logging batch

- Source commit: `b80c666c9` (Update wallet recharge and request diagnostics). This publication record supersedes the local-only status in the November 21 wallet, subscription visibility, input/output logging, and disconnect diagnostics entries.
- Scope and validation: the preceding source commit and its batch validation record cover the published changes. This follow-up adds only the commit reference.
- Push status: the source and this publication record are included together in the push to `origin/main`. GitHub Actions handles the image build and publication.

## 2026-11-21 - Validate the wallet and request logging batch

- Local reason: publish the wallet layout, subscription visibility, input/output logging preference, and stream disconnect diagnostics together at the user's request.
- Changed during final review: regular Waffo confirmation now uses the server quote and checkout currency. The quote and order both use the same rounding function. See the wallet entries below for the rest of the changes.
- Preserved: configured pricing and payment submission, organization wallet scope, and the distinction between personal and administrator log views. Local preview data is outside the source changes.
- Validation: Go production builds passed for controller, model, relay, router, service, and payment settings. Focused relay disconnect tests and isolated model and service logging tests passed. The default frontend production build, changed-file Oxlint, Go formatting check, and Git whitespace check passed. The broader service test package is blocked by existing task billing test references and mock adaptor signatures. No live checkout or deployment was tested.
- Source commit and push status: recorded in the publication entry.

## 2026-11-21 - Reorganize wallet recharge and transaction history

- Local reason: the wallet recharge area needed a compact form, a tab for corporate bank transfers, and records on the page.
- Changed: the default wallet places online and configured corporate transfer flows in one tabbed card. Online recharge presents configured amounts, payment method selection and an explicit confirmation action. A banner reflects configured preset discounts. The recharge history table uses the existing wallet-scoped API and supports order search, pagination, order number copying and available invoices. Payment return links scroll to the table.
- Preserved: provider-specific checkout and confirmation, recharge discounts and fees, redemption codes, corporate transfer acknowledgement, independent administrator order completion, organization scoping and the subscription visibility setting. The screenshot's example first-recharge promotion and invoicing policy were excluded from the implementation.
- Validation: local browser verification covered configured amounts and discounts, payment selection, the discounted confirmation quote, corporate transfer and preserved selections across tabs, plus the history table's empty state. Default frontend build, changed-file lint and Git whitespace checks passed. Global typecheck still reports pre-existing errors outside the changed files. No real payment was submitted. Local test configuration was restored.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Respect subscription visibility in the wallet

- Local reason: the wallet displayed a redundant funding-history explanation and exposed a subscription entry when the administrator disabled the personal subscription module.
- Changed: the default wallet removes the explanatory line and uses the sidebar's visibility check for its subscription card. Direct navigation to the subscription plans route checks current system status and redirects to the dashboard when the module is hidden.
- Preserved: paid and gift funding totals, independent administrator subscription management, existing subscription purchases and billing, and organization wallet behavior.
- Validation: local browser checks covered the missing explanation, visible funding totals, wallet and sidebar visibility, direct navigation with the module disabled, and successful navigation after restoring the setting. Changed-file lint, the default frontend build, and the Git whitespace check passed. Global typecheck still reports existing errors outside the changed files.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Input and output JSON in usage logs

- Local reason: users need request parameters and response metadata in their call logs while keeping prompts and generated content out of the new records.
- Changed: added the default-on `record_call_io` preference, snapshotted from the authenticated caller. Existing consume and relay error logs can store bounded allowlisted JSON or parsed multipart parameters, media counts, status, usage, image counts and task submission state under `other.call_io_log`. The default UI uses the existing details tabs and JSON copy controls, with seven locales and separate disabled, legacy and missing-summary states.
- Preserved: existing usage-log permissions and the admin audit and raw-log views. Both views receive the same filtered snapshot and respect caller opt-out. Routing, request and response payloads, quota and billing are unchanged. No task polling logs, historical backfill or new schema were added. JSON above 256 KiB uses basic metadata without a second body read.
- Validation: Go production packages compiled and targeted metadata and log visibility tests passed. Local mock-upstream calls verified streaming, non-streaming, persistence, default-on, opt-out, omitted-setting preservation and matching admin/self API results. The default frontend build and changed-file lint passed. The browser preview showed the preference, admin tabs, JSON copy controls and disabled state. Whole-package Go tests are blocked by existing undefined `UpdateUserAccessToken` test references. Global frontend typecheck reported missing test dependencies and errors outside the changed files.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Stream disconnect diagnostics

- Local reason: repeated downstream cancellation errors inflated stream error counts and obscured the first connection failure during incident investigation.
- Changed: the shared SSE scanner records when request cancellation was observed, the first downstream write or flush error, and the last successful flush before interruption. OpenAI-compatible chat logs the first request-context error and counts later occurrences separately. Consume logs include the timing, duplicate count and upstream usage flag under `other.admin_info.stream_downstream`, correlated by the existing request ID.
- Preserved: successful-response classification and the first cancellation's effect on error classification, the disconnect drain window, quota settlement and refunds, pricing, routing, and public log fields. The observation timestamps describe the connection seen by the application. Nginx configuration and proxy-side correlation were deferred.
- Validation: focused relay scanner, stream status, stream outcome and usage-log tests passed. The disconnect and protocol-error regression tests passed ten consecutive runs. Go build passed for the changed production packages. Broader tests are limited by the existing `assert` compile error in `relay/common/override_test.go` and Seedream pricing and Responses lifecycle assertions reproduced using the HEAD source overlay. No live post-change provider test or production deployment was performed.
- Source commit and push status: local changes are uncommitted and unpushed.

## 2026-11-21 - Integrate funding totals into the wallet balance card

- Local reason: the personal wallet showed funding totals in a separate card below the balance statistics, which made the balance and its sources harder to scan together.
- Changed: the current-balance cell now includes cumulative paid and gift credits beneath the available balance. The standalone funding overview is removed from the wallet page. Funding loading and failure states remain visible inside that balance cell, while organization wallets continue to omit personal funding totals.
- Preserved: the funding summary query, funding ledger dialog, balance, usage, request count, billing, top-up, and organization wallet behavior.
- Validation: the default frontend production build, targeted Oxlint checks for the wallet page and balance card, and `git diff --check` passed. No Docker image was built, commit was not created, and nothing was pushed.

## 2026-11-21 - Open recharge confirmation from the selected payment method

- Local reason: simplify the wallet recharge flow by removing the separate bottom “Confirm recharge” action.
- Changed: selecting a payment method now recalculates its quote and opens the existing payment confirmation dialog. The default wallet uses the existing Waffo amount endpoint to show the quoted total in the checkout currency, and the endpoint shares currency and rounding with order creation. Waffo keeps its dedicated payment request after confirmation. The dialog shows the amount, discount, fee, total, and selected method where those values are available.
- Preserved: minimum amount checks, quote calculation, standard payment dispatch, Waffo and Pancake payment endpoints, corporate transfer, redemption, payment history, organization wallet behavior, and all existing local billing customizations.
- Validation: see the batch validation record above. No live payment was submitted.

## 2026-11-21 - Move redemption codes below recharge records

- Local reason: keep the online recharge form focused on payment selection and place redemption outside the payment card.
- Changed: moved the redemption code input, redeem action, and optional purchase link into a dedicated card rendered below recharge records in the default personal wallet. Organization wallets continue to hide redemption.
- Preserved: redemption validation and balance refresh, the configured purchase link, payment methods, payment confirmation, recharge history, corporate transfer, and all existing local wallet behavior.
- Validation: the default frontend production build, targeted Oxlint checks for the wallet page and redemption card, and `git diff --check` passed. No Docker image was built, commit was not created, and nothing was pushed.

## 2026-11-21 - Simplify wallet recharge amount buttons

- Local reason: repeated discount percentages crowded the preset recharge amounts.
- Changed: the default wallet's preset buttons now show the formatted recharge amount alone.
- Preserved: the configured promotion carousel, preset selection and currency conversion, and the payment confirmation's discount, fee, and payable total. Billing and order submission still use the existing paths.
- Validation: the default frontend production build, targeted Oxlint, and `git diff --check` passed. No live payment was submitted.
- Commit and push: local changes are uncommitted and unpushed.

## 2026-11-21 - Add configurable recharge promotion carousel

- Local reason: replace the fixed recharge discount notice with administrator-managed promotional images while removing the inline payable-total summary from the recharge form.
- Changed: added `payment_setting.recharge_carousel`, exposed validated JSON entries through the top-up info API, added an editor to the active default payment settings page, and added a responsive single/multi-image carousel with optional title, description, link, enabled, and sort fields to the default wallet page. Empty or invalid configuration safely hides the carousel. The recharge form no longer renders the “Amount to pay” summary, while payment confirmation retains its existing calculated amount.
- Preserved: preset amounts, discounts, payment methods, fee calculation, payment confirmation, redemption, corporate transfer, payment history, organization wallet behavior, and all existing local billing and logging customizations. No payment calculation or order-processing path was changed.
- Validation: default frontend production build passed. Frontend typecheck remains blocked by existing unrelated errors and missing test-library declarations. Repository-wide format check reports pre-existing files and the new carousel file, so no broad formatter rewrite was applied. Go tests and gofmt were unavailable because Go is not installed in the workspace. The local temporary wallet mock was updated with two sample carousel entries for preview only.
- Commit and push: not committed or pushed in this turn.

## 2026-11-20 - Remove product digest email and add marketing audiences

- Local reason: simplify email settings by removing scheduled product-update digest generation and review, while adding recipient groups to the existing manual marketing email workflow.
- Changed: removed the product digest and promotion screens, API handlers/routes, scheduled generation and delivery handlers, digest-specific options, model registrations and service code. Manual marketing mail now supports all enabled users, users with successful personal top-ups, users active in the last 30 days, and manually selected users. A recipient count is shown before sending. Sends run as a durable system task, report progress, and process recipients in bounded batches. Account status, marketing opt-out preference and email availability are rechecked before each send.
- Preserved: marketing email templates, unsubscribe links and preference storage remain in place. Existing saved digest/promotion tables are left untouched as historical data and are no longer migrated or exposed by the application. No billing, account balance, subscription, channel, or model-pricing code changed.
- Validation: `bun run build` passed for `web/default`; `git diff --check` passed. Changed frontend files had no new targeted Oxlint errors. Repository `bun run typecheck` remains blocked by existing unrelated errors in auth, channel, image playground, model settings, pricing and task-plugin files, plus missing test-library declarations. Go tests and gofmt could not run because no Go toolchain is available in this environment. No live email was sent. The backend change therefore still needs Go-enabled CI validation.
- Commit and push: source commit `a129d2979` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Restore profile email binding after dashboard login

- Local reason: the dashboard now signs users in with a Bearer token. The email binding handler still read the legacy session cookie and could return HTTP 500 after verifying the code.
- Changed: `POST /api/oauth/email/bind` now runs the standard user authentication middleware and binds the email to the authenticated account. Personal access tokens cannot change the login email.
- Preserved: the shared endpoint and request format used by both themes, support for authenticated legacy browser sessions, verification code validation, email uniqueness, rate limiting, and audit logging.
- Validation: the SQLite route regression passed for dashboard login without a legacy cookie, missing login credentials, personal access tokens, invalid verification codes, normalized email persistence, and success auditing. The router, middleware, and controller packages built successfully. Broader tests reported failures in unrelated router and CORS cases and compilation errors in existing controller tests. The live service was not exercised.
- Commit and push: source commit `5c0a48c9a` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Add independent marketing SMTP and Tencent Cloud SES feedback

- Local reason: send marketing campaigns through a dedicated, editable sender and SMTP credential while keeping transactional mail on its existing delivery configuration.
- Changed: added an independent TLS SMTP option in the default email settings marketing tab, a test send, masked password state, and a marketing-only task status endpoint. Campaigns use the chosen configuration for their run, reject a changed configuration between queueing and start, check current opt-out and address suppression before each attempt, pace attempts at the configured rate, and track unconfirmed SMTP submissions separately. Clients can unsubscribe via HTTPS one-click POST on independent SMTP mail. Signed SES feedback suppresses addresses on hard bounce or complaint.
- Preserved: system mail configuration and send callers, marketing templates, audience selection, body unsubscribe confirmation, and account marketing preferences. Upgrades default to inheriting the existing system delivery method. The new configuration controls are in the default theme and apply to campaigns from either theme.
- Operations: set a public HTTPS server address and a stable `CRYPTO_SECRET` (or `SESSION_SECRET`) shared by all instances. In Default theme > Email Settings > Marketing, choose Independent SMTP, fill the SES host and port (Guangzhou: `gz-smtp.qcloudmail.com:465`), the SES SMTP account and password, the sender, and the reply address. Use the provided private callback URL in Tencent Cloud SES under the marketing sender's address-level callback settings. Configure the same callback for each sender address used in SES. Treat the URL as a credential. Verify the sender domain in SES, send a test, and confirm DKIM covers both unsubscribe headers before a live campaign.
- Validation: production Go build of the touched packages, targeted common SMTP and Resend tests, isolated marketing controller/model/service tests, and default frontend build passed. Full package Go tests and frontend typecheck encounter existing unrelated compilation errors. No live SES send or webhook was exercised.
- Commit and push: source commit `bdbd45642` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Enable ordinary-channel Seedream 5.5 usage billing

- Local reason: ordinary OpenAI-compatible Seedream 5.5 requests using response usage fields were rejected because the model had not been added to the explicit ordinary response usage profile.
- Changed: registered `doubao-seedream-5.5` and `doubao-seedream-5-5-261028` as aliases of the Seedream 5.5 ordinary response-usage profile. They reuse the bounded Seedream image usage schema and existing request-side reservation plus response settlement path. Added regression coverage for both names and a Seedream 5.5 image-tier/reference-image expression.
- Preserved: task-plugin expression resolution, plugin-vs-ordinary channel separation, pre-consume/settlement and all account, group, customer and subscription billing behavior. No pricing expression or stored configuration is changed automatically.
- Validation: `git diff --check` passed. Go tests and gofmt could not run because the Go toolchain is unavailable in this environment. No live provider request was made.
- Commit and push: source commit `a129d2979` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Keep the marketing unsubscribe link inside the email body

- Local reason: a marketing email shown in QQ Mail had no visible unsubscribe link in the captured area. Complete HTML templates could place the fallback footer outside the body, and a bare occurrence of the unsubscribe URL could prevent the footer from being added.
- Changed: add a localized unsubscribe link inside the body of a complete HTML message, or at the end of a fragment. Preserve templates that already include an anchor to the recipient's unsubscribe URL.
- Preserved: unsubscribe token verification, user preferences, the SES transport and callback, and the SMTP connection test.
- Validation: isolated marketing service tests, gofmt and `git diff --check` passed. The production email and QQ Mail rendering were not retested.
- Commit and push: source commit `26638b058` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Allow signed unsubscribe form submissions with an opaque origin

- Local reason: opening the marketing email unsubscribe page worked, but its form POST was rejected by dashboard CORS. The page's referrer policy and email client context can cause the browser to submit with `Origin: null`.
- Changed: register only the unsubscribe POST before the dashboard CORS middleware. Its existing signature verification authorizes the preference update without a session.
- Preserved: the unsubscribe URL, confirmation page, one-click POST, referrer policy, rate limiting, SES callback, and CORS enforcement for the dashboard and relay.
- Validation: focused router tests and `git diff --check` passed. A signed form POST with `Origin: null` updates the preference, an invalid signature leaves it intact, and another API still rejects that origin. Full router tests failed in TypeSafe and public SEO cases, and the middleware CORS test run failed in `TestCORSRejectsUntrustedOrigin`. Live deployment was not tested.
- Commit and push: source commit `26638b058` is included in the push to `origin/main` alongside this log update.

## 2026-11-20 - Accept custom marketing email recipients

- Local reason: let administrators send a marketing template to specified addresses, including recipients without an account.
- Changed: the default email settings now offer a custom email audience. Limit each request to 100 addresses, validate and deduplicate addresses, check account opt-outs and address suppression before delivery, and generate signed address-level unsubscribe links without including the plaintext address. Both confirmation form and mail client one-click requests can suppress future marketing sends to an address.
- Preserved: registered-user audiences, account-level unsubscribe links, SMTP test sends, and the existing campaign delivery and retry policies. Custom campaigns use the existing public HTTPS server address for unsubscribe links.
- Validation: focused marketing router and service tests, backend package builds, and the default frontend production build passed. Repository typecheck and the changed email settings file's lint still report pre-existing errors. No live mail was sent.
- Commit and push: source commit `26638b058` is included in the push to `origin/main` alongside this log update.

## 2026-11-18 - Seedance 2.5 4K, Draft billing continuity and gateway callbacks

- Local reason: the supplied official Ark create-task documentation now lists 4k for Seedance 2.5 standard; final Draft requests omit original reference media, so input-video pricing must follow the original task. The user requested callback integration as well as billing fixes, while leaving business-parameter restrictions to the provider, retaining service_tier/priority passthrough and not charging separately for web search.
- Integrated: Doubao plugin 1.6.0 adds standard 2.5 4k schemas, request acceptance and completion-resolution recognition; keeps automatic 2.5 duration estimates at the documented 30-second ceiling; preserves trusted Draft video_input facts via origin-task snapshots/private state; leaves final requests free of gateway-added inherited generation parameters; and labels returned JPEG last frames correctly. Added a private cross-database TaskCallback outbox, a token-validated notification receiver, callback URL rewriting, authenticated provider confirmation through the existing status CAS/settlement path, public task-ID/model notifications, multi-node delivery leases, bounded HTTP delivery, persisted retries, retention cleanup and scheduled polling fallback. Callback activation follows task persistence and initial settlement. Public native responses omit the gateway callback URL if the provider echoes it.
- Preserved/already present: native provider-field passthrough including explicit false/zero, Draft public/upstream ID rewriting and ownership/channel affinity, task expression prices, legacy price ratios, customer/group multipliers, wallet/subscription/organization accounting, refunds and quota safety, Seedream and other plugins, Flash resolution limits, existing public endpoints and protected project identifiers. No existing pricing expressions or settings are rewritten. Expanded the existing alias regression to 4k and made its numeric assertion independent of the JS runtime's int64/float64 representation.
- Intentionally skipped: new model/material/Draft business-combination restrictions, service_tier/priority rejection and search surcharges, per the user's scope. Callback processing verifies real provider usage rather than trusting callback-body status or quantities. Older Drafts without either stored usage facts or the new private input selector fail before reservation; callbacks may coalesce intermediate states and are delivered at least once, requiring customer idempotence. Public callback address and inbound reverse-proxy reachability must be configured. No live paid provider call or production deployment was performed.
- Validation: targeted plugin, host-to-plugin Draft fact propagation and external callback integration tests pass, including actual 4k usage, reference/no-reference pricing, a 0.6 multiplier, private state, field passthrough, pre-activation/token/ID rejection, provider-confirmed settlement, public-ID notifications, replay suppression, retry/backoff, lease ownership, polling delivery fallback and SSRF rejection. Targeted router registration and adaptor automatic-duration tests, Go build of router/relay/service, node syntax check and git diff whitespace check pass. The broad service suite is blocked by pre-existing obsolete mock adaptor signatures and removed API-error symbols; broad plugin/adaptor selection also exposes older numeric/usage assertions. New integration tests live in tests/taskcallback so these unrelated package-test compile failures do not prevent validating production service code.
- Source commit and push status: feature commit `71acd4f9e` (`fix: preserve Seedance Draft billing and relay callbacks`) was accepted by origin/main on 2026-11-18. This documentation follow-up records the confirmed push. GitHub Actions builds/publishes the image; no local Docker image was built and no production deployment is claimed.

## 2026-11-18 - Restore Suno per-clip settlement and keep artifact previews

- Local reason: the configured Suno price is per returned clip; the previous local adjustment treated a music submission as one billable request, while the persisted provider task envelope also prevented the task plugin from enumerating audio and cover artifacts for dashboard previews.
- Changed: Suno music keeps the two-clip submit estimate and completion settlement now uses the actual number of returned clips, so a three-clip response settles as three units. The plugin also unwraps nested provider `data` envelopes before usage extraction and artifact URL resolution. Credentialless task-plugin artifact requests can now be built without a submission-time `RelayInfo`, while credentialed artifact requests still require initialized channel context and URL validation.
- Preserved: Suno request payloads, native response shapes, upstream polling, task ownership, signed artifact access, configured expressions and prices, group multipliers, pre-consume/settlement/refunds, all other task plugins, and protected project attributions. Existing saved expressions continue to use the `clips` field as the per-clip unit.
- Validation: added Suno plugin regressions for nested task envelopes, two-clip submit estimation, three-clip completion settlement, audio/cover artifact extraction and credentialless content requests. `node --check plugins/tasks/sunoapi/plugin.js`, the five-case Bun task-media test, `bun run build`, and `git diff --check` passed previously; Go/gofmt are unavailable in this session, so targeted Go tests and formatting remain to be run in a Go-enabled environment; no paid upstream request was made.
- Source commit and push status: behavior change committed as `9d3635eef` and pushed to `origin/main`; this log correction is included in the follow-up documentation commit.

## 2026-11-17 - Route Suno native requests through the declared plugin hooks

- Local reason: after the API key's `auto` group can see a Suno channel, the legacy task path can select channel type 36 but fail to resolve it to the `sunoapi` task plugin, returning `invalid_api_platform: 36`. This is separate from the earlier `503 No available channel` caused by channel/group eligibility.
- Changed: `/suno/submit/{action}`, `/suno/fetch`, and `/suno/fetch/{task_id}` now pin and execute the installed Suno plugin's declared native route. The submit action prepared by the plugin is passed into the task adaptor, legacy tasks stored with numeric Suno channel platform `36` resolve to `sunoapi` for polling, and the plugin infers the model from the action while omitting the gateway-only `model` field from the upstream body. Upstream submit paths stay lowercase (`/suno/submit/music` or `/suno/submit/lyrics`).
- Preserved: request fields and upstream payload conventions, native response shapes, task ownership and organization isolation, Suno channel type/model list, task billing and settlement, polling semantics, all other task plugins and channel mappings. No database schema or saved channel configuration changed.
- Validation: `gofmt`, `go build ./router ./middleware ./relay`, `go test ./router -run '^TestSunoNativeRoutesRegistered$'`, and `go test ./plugins -run '^TestSunoNativeSubmitInfersModelAndUsesLowercaseUpstreamPath$'` passed. The broader `go test ./router ./relay` is blocked by failures in untouched tests: existing missing imports / stale adaptor signatures in `relay/chat_completions_via_responses_test.go` and unrelated router test setup failures. `go test ./relay/channel/task/jsplugin` also has two existing usage-validation assertion failures. No paid upstream request was made.
- Source commit and push status: `fix: route Suno native tasks through plugin adaptor` pushed to `origin/main`.

## 2026-11-15 - Expose official DashScope video task paths without the /ali prefix

- Local reason: native Wan video clients should use the official submit/query paths by changing the base URL and API key.
- Changed: host-owned aliases for `POST /api/v1/services/aigc/video-generation/video-synthesis`, `POST /api/v1/services/aigc/image2video/video-synthesis`, and `GET /api/v1/tasks/{task_id}` resolve the existing Alibaba plugin declarations on every request. Only these new paths use the configured public API CORS policy; preflight accepts the native `X-DashScope-Async` header.
- Preserved: historical `/ali` endpoints, plugin installation/activation behavior, reserved `/api` namespace protection, Bearer authentication, task ownership and organization isolation, channel/model selection, native decoding/rendering, administrator pricing expressions, reference-video charges, duration validation, precharge/settlement/refunds, subscription billing, and gateway-to-gateway upstream routing. No plugin metadata, stored configuration, database schema, or frontend was changed by this endpoint addition. Dashboard CORS/session rules remain intact.
- Validation: targeted router/middleware tests (`TestAlibabaNative`, `TestDashboardCORS`, `TestDoubaoNative`, and `TestH3Native`), `go build ./router ./middleware`, gofmt and `git diff --check` passed using the already cached Go 1.26.10 toolchain offline. Tests cover authentication, plugin availability without restart, equal prepared inputs for old/new submit paths, native query responses and ownership checks without extra billing, and narrowly scoped CORS in disabled/allowlist/all modes. The broader CORS selection exposes the existing `TestCORSRejectsUntrustedOrigin` failure (httptest's default `example.com` target is the same origin as the test's purported foreign origin); the identical failure was reproduced with the HEAD `middleware/cors.go` through a temporary Go overlay. No full-suite pass, live provider request or production deployment is claimed.
- Source commit and push status: integrated in `3542821bf` and pushed to `origin/main`; this documentation follow-up records the confirmed publication.

## 2026-11-15 - Align speech price editing and public display with 10K characters

- Local reason: MiniMax publishes speech prices per 10,000 characters, while the task editor and model plaza used per-character prices, making configuration unnecessarily difficult.
- Changed: the task editor converts the numeric `characters` count field between a per-character stored expression and a per-10K-character input. The default catalog card/table and model details display this as output pricing per 10K characters; the alternate card path uses the same presentation. Added localized unit labels and editor guidance in all seven frontend languages.
- Preserved: existing expressions retain their exact meaning and opening the editor does not write configuration. Actual request/upstream character counts, free character quantities, precharge/settlement/refunds, currency conversion, customer/group multipliers, image/video/token pricing, and plugin metadata remain unchanged. This is a frontend unit conversion, without database migration or hidden backend billing factors.
- Validation: 22 targeted Bun regression tests passed, including old-expression readback, price edits/reopening, actual-character cost simulation, CNY 1:1 catalog display, six-tenths customer pricing, detail rendering, and unchanged image/video/token price cases. `bun run build`, targeted formatting, all-seven-locale JSON checks, and `git diff --check` passed. Targeted Oxlint passed for the editor, tests, helper, catalog mapper, detail section and active catalog; the other two touched files retain four lint findings, all reproduced against their HEAD versions in temporary copies. No live upstream call or browser visual verification was performed.
- Source commit and push status: integrated in `3542821bf` and pushed to `origin/main`; this documentation follow-up records the confirmed publication.

## 2026-11-15 - Allow task usage fields to declare their own safe maximum

- Local reason: the GHCR plugin validation treated every `unit: "count"` field as an image count and rejected MiniMax Speech examples with more than the image batch limit.
- Changed: added the optional numeric `usageSchema.max` metadata property, bounded by the host quota ceiling, and applied it consistently to plugin metadata examples plus request and completion usage validation. MiniMax Speech declares a 10,000-character maximum, matching its request and upstream usage validation. Updated the plugin API documentation and JSON schema.
- Preserved: undeclared fields retain the existing image-count, task-duration, and token/credit safety ceilings; billing expressions, pre-consumption, settlement, and all other plugin metadata are unchanged.
- Validation: `node --check plugins/tasks/minimax-speech/plugin.js`, plugin API JSON parsing, and `git diff --check` passed. Added targeted Go coverage for metadata decoding and field-specific usage limits; Go tests and build could not run because Go/gofmt are unavailable in this session. No live provider request was made.
- Source commit and push status: pending commit and push.

## 2026-11-15 - Selectively backport Alibaba and Hailuo task fixes

- Upstream reference: reviewed the Alibaba Bailian 1.5.0 and Hailuo Video 1.4.0 marketplace sources against their official 1.4.2/1.3.0 baselines and the locally customized plugins. This is a partial behavior backport, not an official plugin replacement or a claim that either full release is integrated; existing local plugin versions and metadata are retained.
- Integrated: `plugins/tasks/alibaba/plugin.js` renders a host-failed task as `FAILED` when its saved upstream output is still pending/running or has no status. `plugins/tasks/hailuo/plugin.js` reports unknown provider states as `UNKNOWN` for the existing bounded polling-failure policy, recognizes explicit legacy provider errors, and resolves file-backed legacy video results via `/v1/files/retrieve` instead of the obsolete direct-download request. Missing error codes do not turn otherwise valid pending/success results into failures.
- Linked media behavior: the narrowly scoped Hailuo resolver in `relay/channel/task/jsplugin/hailuo_content.go` fetches bounded JSON only from the configured channel's exact file endpoint, uses channel proxy settings, rejects metadata redirects, and returns a credential-free signed video URL. `controller/hailuo_content.go`, `task_artifact.go` and `video_proxy.go` initialize the adaptor with the saved task credential and connect both existing media entry points after ownership/status checks. CDN requests retain the existing SSRF protection; GET-signed content can serve HEAD clients without a response body. Other plugins do not opt into this metadata lookup.
- Preserved: H3's six lowercase public models, per-model resolution profiles, 5-second/768P omitted-parameter defaults, native endpoints and public-model masking, callback support, direct H3 URLs, reference-image allowances, reference-video usage, Alibaba smart-duration behavior, all model catalogs and pricing schemas, administrator expressions, precharge/settlement/refunds, customer/group ratios, organization wallets, subscription keys and the pending local Seedance 2.5 Flash changes. An export comparison against HEAD verified unchanged metadata/profiles and 36 unchanged exported functions outside the three intentionally edited hooks. No database schema, frontend or stored configuration was changed.
- Already present / deferred / intentionally skipped: Alibaba automatic-duration support already exists locally and was not replaced. Deferred the official `duration-auto@1`, general JavaScript `utils.fetch`, native error-wrapper/route conventions and all broader plugin replacement because their required host contracts differ locally. Intentionally retained the local H3 model/resolution expansion, defaults, callback support and model-name privacy rather than adopting the narrower/different official behavior. No new official plugin model or price was introduced in this batch.
- Validation: focused Go plugin/adaptor tests and HTTP-handler integration tests passed, covering known/unknown/error statuses, stale Alibaba output, escaped file IDs, GET/HEAD on both media entry points, credential isolation, cross-user/cross-organization denial, unchanged task quota/status, invalid/oversized metadata, redirect rejection, CDN SSRF denial, unchanged H3 direct URLs and non-Hailuo descriptors. Controller tests ran against all production controller files plus the focused test file because the package's unrelated existing tests do not compile. `go build ./controller ./relay/channel/task/jsplugin ./plugins ./router`, both plugin JavaScript syntax checks, gofmt and `git diff --check` passed.
- Validation limits: no complete repository/package-suite pass is claimed. The broad adaptor suite exposes the existing `TestDoubaoNativeAutomaticDurationDoesNotBypassOtherUsageValidation/zero_duration` failure; the broader Alibaba test exposes the existing `wan2.6-i2v-flash` audio-fact expectation mismatch. Both reproduce with HEAD versions of the affected production source in temporary Go overlays. Existing controller tests reference missing symbols (including `SupportsResponsesCompact`, `ChannelTestModeAutoBanOnly`, model-management helpers and imports); an unrelated existing Omni inline-range test also fails. These areas were not changed. No live paid upstream request, MySQL/PostgreSQL run, production deployment or installed-plugin replacement was performed.
- Source commit and push status: local changes are uncommitted and not pushed.

## 2026-11-15 - Add Doubao Seedance 2.5 Flash task models

- Local reason: the Doubao task plugin needs to expose `doubao-seedance-2-5-flash-261115` and the friendly alias `doubao-seedance-2.5-flash`.
- Changed: added both model identities to the Doubao plugin, limited their declared output resolutions to `480p` and `720p`, enabled reference-video usage facts, and canonicalized the friendly alias to the dated Ark model ID for upstream submission. The usage schema exposes `tokens`, `resolution`, and `video_input`, so administrators can configure separate prices for each resolution with or without reference video.
- Preserved: existing Seedance/Seedream models, provider model mappings, task pre-consumption and completion settlement, organization/subscription billing, customer/group multipliers, and all existing plugin-specific pricing remain unchanged. No Flash price or provider-specific reference-video discount was hardcoded.
- Validation: added coverage for model/profile registration, alias-to-dated-ID request rewriting, rejection of unsupported `1080p`, and `video_input` facts for requests with and without reference video. `node --check`, the Flash-specific Go tests, `go build ./plugins`, and `git diff --check` passed. The broader legacy Doubao test selection still has pre-existing failures from stale integer-type assertions and two-argument calls to the now three-argument image completion hook.
- Source commit and push status: local changes are uncommitted and not pushed.

## 2026-11-15 - Add MiniMax synchronous speech task plugin

- Local reason: add a MiniMax synchronous speech plugin with both the OpenAI-compatible `/v1/audio/speech` entry point and the native `/v1/t2a_v2` entry point.
- Changed: registered dedicated `openai_audio` and `minimax_t2a` host protocols, routed claimed models through the existing task-plugin billing and persistence pipeline, added binary audio rendering for OpenAI requests, and added the `minimax-speech` plugin for the supported MiniMax speech model family. The plugin forwards native MiniMax request fields, stores the upstream JSON response, validates `base_resp`, returns native JSON unchanged, and decodes bounded hex audio for OpenAI callers.
- Billing: added a bounded `characters` usage fact with submit-time text estimation and completion-time `extra_info.usage_characters` reconciliation. Prices remain administrator-configured; no account balance, wallet, subscription, quota, multiplier, or ordinary MiniMax channel logic was changed.
- Preserved: the ordinary `/v1/audio/speech` relay remains the fallback when no task plugin claims the requested model. Existing image, video, Responses, native task routes, and pending local customizations were retained. Streaming speech is intentionally not advertised; the plugin requires synchronous non-streaming requests because the current task host does not expose a binary SSE response path.
- Validation: bundled Node syntax check and `git diff --check` passed. Go/gofmt validation was blocked because the current workspace environment has no Go toolchain on PATH and no bundled Go executable was available; no live paid upstream request was made. Focused Go tests should be run in CI or a Go-enabled checkout.
- Commit and push: runtime source commit `35adb4022` (`feat: add MiniMax synchronous speech task plugin`) was pushed to `origin/main`; this documentation correction is being pushed as a follow-up commit.

## 2026-11-13 - Review task settlement and restore multi-key channels

- Upstream review: `433830b4e` adapted for multi-key recovery; `ea343c4a8` audited and intentionally not ported because local task-plugin SSE is aggregated server-side and task persistence precedes delivery to the client. The upstream delivered-result/refund scenario does not apply to the current path.
- Changed: enabling one or all keys restores a channel only when it was automatically disabled because all keys were disabled. Reload the channel after acquiring the existing per-channel lock, and refresh channel and pricing caches through the existing update path.
- Preserved: manually disabled channels and channels disabled for other reasons remain disabled; organization, subscription, wallet, model pricing and task settlement semantics remain unchanged. Official Vertex Gemini Omni plugin remains skipped at user request.
- Follow-up: `883eeb87d` plugin pricing warnings were initially deferred because the declaration-only upstream scan would misreport local aliases and pricing fallbacks. The independent implementation is recorded in the next entry.
- Validation: Go build of common, model, controller, service and relay packages passed; multi-key recovery and SQLite-backed management API integration tests passed with a temporary test overlay excluding unrelated broken controller tests, including database status, abilities, cache refresh and channel selection; `git diff --check` passed. Full controller tests do not compile due to pre-existing missing symbols; MySQL/PostgreSQL and real upstream requests were not tested.
- Commit and push: not committed and not pushed.

## 2026-11-13 - Complete task-plugin pricing diagnostics

- Upstream reference: adapted the reviewed intent of `883eeb87d` independently for local channel bindings and model aliases; no upstream relay or billing implementation was replaced.
- Integrated: added read-only `model/task_pricing_warnings.go`, a controller endpoint under the existing RootAuth-protected `/api/option/model_pricing/task_warnings` route, and a shared panel on the active default task-plugin page and model-pricing settings page. The panel shows public model aliases, plugin names, channel IDs and specific missing/invalid/incompatible expression reasons, links to pricing configuration, offers retry/refresh, and rechecks after persisted pricing/plugin/channel queries update and when reopening/focusing the page. Non-root users neither request nor render diagnostics, even if an earlier root result is cached.
- Pricing compatibility: inspect enabled abilities on enabled channels and effective registry plugins only; follow chained mappings and existing plugin/model expression fallback and legacy price/ratio rules. Explicit zero expressions, zero prices and zero ratios are configured prices. OpenAI channels without an executing task-plugin binding are excluded. Model-specific plugin overrides remain separate from ordinary-response usage expressions. The scanner does not execute request-dependent prices or replace request-time validation.
- Explicit limitations: malformed mapping/settings, mapping cycles and multiple bound candidate plugins without endpoint-specific ownership are reported as skipped channel IDs instead of silently claiming complete coverage. Request-specific expression branches may still fail validation when called. MySQL/PostgreSQL and real upstream requests were not exercised.
- Preserved: actual pricing expressions and configuration, quota/precharge/settlement/refund logic, organization wallets, subscription keys, customer/group discounts, model-plaza display and public plugin privacy. Disabled plugin systems pause diagnostics. Existing malformed channel settings are never repaired or saved by this read-only API. Also placed the preceding Epay RSA translation labels in the actual translation namespace so their Chinese UI text resolves; no payment behavior changed.
- Validation: four targeted Go regressions cover SQLite enabled/disabled channels and abilities, chained aliases, ordinary-channel exclusion, deduplication across groups, malformed settings remaining unchanged, ambiguous bindings and cycles, zero prices/ratios, mapped expressions, override precedence, incompatible shared schemas and ordinary-usage/plugin separation. Tests use a temporary overlay excluding only the pre-existing `model/user_update_test.go` compilation failure (`UpdateUserAccessToken` is undefined). Changed backend packages build successfully. Two React DOM interaction tests cover warning display, price/plugin update refresh, API business failures and retry, and non-root privacy. Default frontend production build and targeted Oxlint/Oxfmt passed. Full TypeScript checking remains blocked by pre-existing missing testing libraries and unrelated diagnostics, including existing typing errors in the pricing settings file; no new diagnostic points to the added code.
- Commit and push: not committed and not pushed. Official Vertex Gemini Omni remains intentionally skipped as requested; the prior task-refund upstream change remains intentionally unported for the documented local architecture reason.

## 2026-11-13 - Forward GPT Image 2.6 generation and editing parameters

- Upstream reference: adapted `3374f251e3a84eebfd7f37d4746d7bb017e4f4b1` without replacing the local image relay or billing implementation.
- Integrated: declared `complexity`, `svg`, `frame_count`, `frame_duration_ms` and `markup` in `relaykit/dto/openai_image.go` as opaque provider JSON, preserving object values and explicit zero/false values. Added multipart parameter parsing in `relay/helper/valid_request.go`, forwarded optional `markup` files alongside masks in `relay/channel/openai/adaptor.go`, and added `gpt-image-2.6` / `gpt-image-2.6-flare` to the OpenAI model catalog. Existing response passthrough already preserves SVG/GIF URLs, base64 payloads and MIME metadata; regression coverage now verifies this behavior and usage accounting.
- Preserved: existing administrator prices, image count/size/quality validation, precharge and settlement, model mappings, group/customer multipliers, organization wallets, subscription keys, task plugins and all prior pending changes. Frame count is forwarded to the provider and does not become a new local image-count billing multiplier. Unknown JSON extras remain excluded under the existing serialization policy; Studio-only group metadata remains excluded from upstream multipart requests. No default price or speculative model variant was introduced.
- Validation: targeted generation/edit JSON, multipart markup, response/usage, DTO preservation and existing image-validation regressions passed. Go build of all relay packages and `git diff --check` passed. Full affected-package tests exposed existing failures in `TestOaiResponsesStreamHandlerCompletionLifecycle`, `TestModelPriceHelperTieredSeedsSeedreamUsageBeforePreConsume` and `TestImageCacheDetailsSurviveUsageSnapshots`; an isolated overlay reverting only this round's files reproduced the lifecycle write-failure case and both other failures. These unrelated failures were not changed by this parameter-forwarding work. No frontend code changed; no live paid upstream generation was performed, so actual SVG/GIF generation remains dependent on provider support.
- Broader regression follow-up: OpenAI and relaykit DTO package suites passed when excluding the identified failing test groups. The helper suite additionally showed an intermittent cancellation-reason failure in `TestStreamScannerHandler_ClientCancelDrainsTerminalUsage` (`eof` instead of `client_gone`), which had passed in the first full run. Full regression is therefore not reported as passing; no streaming lifecycle implementation was changed in this round.
- Commit and push: not committed and not pushed.

## 2026-11-13 - Clarify token pricing configuration by scenario

- Local reason: the token-pricing editor mixed general, Claude cache, OpenAI image and Gemini modality fields without explaining which usage data or units they require.
- Changed: traced the active default settings path through `model-pricing-sheet.tsx` to `tiered-pricing-editor.tsx`. Added the shared `token-price-fields.tsx` with manual General text / Claude cache / Gemini multimodal / OpenAI images / Custom scenarios, base input/output prices, category-specific explanations and explicit USD / 1M Tokens units. Recommended fields appear first; additional fields are expandable. Every already-configured category, including zero prices, remains visible in every scenario. Scenario selection never writes a price or guesses provider capability from a model name. Fixed-request and task-plugin configuration keep their separate existing paths.
- Zero-price contract: optional category switches distinguish inheritance from an explicitly free category. `tier-expr.ts` now preserves absent optional fields and emits explicit zero terms instead of materializing all missing fields as zeros and then dropping them. Existing saved expressions without a category remain unchanged; no stored-price migration or new default price is performed. A Go regression confirms every zero-priced category remains visible to the existing backend usage-normalization contract; backend billing implementation is unchanged.
- Linked behavior: extracted the existing draft number input for reuse without changing its input behavior, and added missing image-cache usage support to the linked token cost estimator. Existing tier conditions, cache TTL prices, fixed pricing, custom/raw expressions, request rules, model mappings, group/customer discounts, organization/subscription/wallet accounting and task plugins are preserved. Minor existing editor lint diagnostics were resolved without changing request-rule behavior; positional keys for existing ordered editable rows retain documented local lint exceptions rather than using mutable labels as keys.
- Languages: added all new scenario names, category descriptions, units, switch labels and zero/fallback states in English, Simplified Chinese, Traditional Chinese, French, Russian, Japanese and Vietnamese. Also supplied missing shared image-cache, 12-hour-write and per-token labels. Registered dynamic keys in `static-keys.ts` so synchronization retains them; existing locale entries and protected attribution strings were preserved.
- Validation: 35 focused frontend tests passed, covering scene switching without changes, configured/zero-price visibility, category enable/disable, advanced fields, opening existing expressions, round trips for every free category and multi-tier/TTL/fixed expressions, image-cache estimation, all seven locales, existing plaza/customer pricing and task-plugin usage. The full `pkg/billingexpr` Go suite passed. Default production build and targeted Oxlint/Oxfmt passed. Full TypeScript checking was run; it remains blocked by existing missing testing dependencies and unrelated project diagnostics, with no diagnostic in this round's changed files. Browser visual verification was unavailable because Chrome CDP was disconnected; React DOM interaction tests ran using Happy DOM. No production settings or paid upstream requests were used.
- Commit and push: not committed and not pushed; previous pending upstream-sync changes remain intact.

## 2026-11-13 - Preserve decimal input in task pricing

- Local reason: the active default model-pricing sheet's task matrix converted every keystroke to a number and immediately rendered it back, removing intermediate decimal points (`0.` / `2.`) and turning subsequent input into incorrect integer prices.
- Changed: `task-usage-pricing-editor.tsx` now uses the shared draft number input for fixed prices and every usage unit price. Added an opt-in text input mode to `pricing-number-input.tsx` to retain intermediate decimal text without native number sanitization; existing token-editor consumers keep the default number input behavior. Task row keys use their immutable enum combinations. Both existing task-editor placements in `model-pricing-sheet.tsx` receive the fix.
- Preserved: numeric expression generation and storage, finite/non-negative guards, explicit zero prices, free integer quantities, per-million Tokens conversion, enum tiers, resets, existing model/plugin prices, customer/group discounts, organization wallets, subscriptions and all earlier pending changes. No backend billing or persisted configuration migration was changed.
- Validation: 15 focused frontend regressions passed, including React DOM character-by-character `0.1`, `2.3` and `0.042` entry with parent expression rerenders, pasted image prices, blur, expression parse/reopen round trips, multi-resolution row isolation, free counts, cost calculation, zero/negative/non-finite handling and reset. Targeted Oxlint/Oxfmt and default production build passed. Full TypeScript checking was run and remains blocked by existing unrelated diagnostics and missing testing dependencies; no diagnostic remains in this round's changed files. Interaction verification used Happy DOM; no live browser or production settings were used.
- Commit and push: not committed and not pushed; previous pending changes remain intact.

## 2026-11-13 - Publish reviewed upstream and pricing changes

- Publication status supersedes the earlier local-only status of this batch's preceding 2026-11-13 entries: committed as `b82d21529` (`feat: integrate reviewed upstream fixes and improve pricing editors`) and successfully pushed to `origin/main` on 2026-11-13.
- Scope: reviewed upstream/authentication/relay fixes, Epay RSA support, multi-key channel recovery, task-plugin pricing diagnostics, GPT Image 2.6 parameter support, guided multilingual token pricing and task-price decimal input repair. Their existing preservation notes, intentionally skipped upstream changes and test limitations remain applicable.
- Validation at publication: staged diff whitespace checks passed; the previously recorded targeted regression and build results remain applicable. No source changes were made after those checks. GitHub Actions handles container image publishing; no local Docker image was built and workflow success is not asserted here.
- This documentation-only follow-up records the confirmed source push; it introduces no runtime changes.

## 2026-11-13 - Add Seedream 5.5 to the Doubao task plugin

- Local reason: add the requested `doubao-seedream-5.5` and `doubao-seedream-5-5-261028` models with the same billing scheme as Seedream 5.0 Pro.
- Changed: Doubao plugin version is now `1.4.0`; the friendly name maps to the dated upstream model, and both names appear in the generated model catalog, image route declarations and usage profiles. Both publish the existing low/high pixel output tiers, input-image count, layer flag and suggested first reference image free. The existing shared schema drives the pricing editor and model-plaza display, so no separate frontend or hardcoded price was introduced.
- Preserved: existing model profiles, alias mappings, explicit channel mappings, pricing expressions, administrator unit prices, precharge/settlement, group/customer ratios, organization wallets, subscriptions and ordinary OpenAI-channel billing. New models retain the existing generic newer-model protocol defaults rather than imposing unverified 5.0 Pro size/option restrictions; actual provider capabilities were not independently verified. The first-reference allowance remains an expression/editor configuration rule and is not subtracted twice from usage.
- Validation: focused Go plugin regressions passed for old/new catalog profiles, both new model names, alias-to-upstream request rewriting, OpenAI image decoding, submit-time high-tier estimates, final pixel-tier extraction, generated-image totals and reference-image counts. A sample expression using explicit floating-point max operands verified the resulting cost. `go build ./plugins`, gofmt and `git diff --check` passed. No live paid upstream request or browser session was used.
- Existing test limitations: the broad Doubao run exposed two pre-existing calls using `CallPath` without a member path; corrected those test invocations to `Call` so the package compiles. Several other existing tests still expect float64 while the JS engine exports int64 and pass completion bodies in the task-result argument instead of the third body argument; the native video test also panics on its float64 assertion. Those unrelated test/runtime areas were not rewritten. The expression runtime also rejected integer literals as max operands in the sample; no expression implementation was changed by this model-registration task.
- Commit and push: not committed and not pushed.

## 2026-11-13 - Expose native MiniMax H3 task endpoints

- Local reason: allow the six configured lowercase minimax-h3 models to use their native content-array protocol through the gateway, alongside the existing OpenAI video endpoint.
- Changed: Hailuo plugin version 1.3.0 declares POST /v2/video_generation and GET /v2/query/video_generation/:task_id, with native decoding and response rendering. Explicit Gin routes use platform API-key authentication, existing request limits, plugin/channel selection and the existing durable task submission pipeline. Query reads the local task using user, organization and plugin ownership; it does not distribute channels or charge again. Existing background polling supplies the native result and usage. Public responses use platform task IDs and public model names while retaining upstream video URLs and usage; explicit upstream model/channel metadata is excluded.
- Validation and billing: native requests reuse the existing H3 duration (4-15 integer seconds), content/media limits, resolution and ratio checks. The native-body marker is revalidated in both submission and usage extraction so other protocols cannot forge it to bypass multiplier bounds. Native optional fields, including explicit false and zero, remain present upstream. Request usage and completion usage reuse the existing output-seconds, input-reference-image and input-video-seconds meters. Channel model mapping applies before upstream submission and also works for polling.
- Linked surfaces: added endpoint templates to the active default model editor, API-key endpoint drawer, endpoint labels/filters and model-detail cURL/Python/JavaScript/TypeScript native samples. Backend default endpoint paths support explicitly configured model metadata. Seven locale files and static translation keys include the new labels. Existing configured model endpoint selections are not rewritten. API CORS applies only to the two exact new endpoint shapes under the existing public API policy; unrelated /v2 and dashboard endpoints remain excluded.
- Preserved: existing /v1/videos and legacy Hailuo models, administrator pricing/free-reference allowances, ordinary OpenAI billing, precharge/settlement/refunds, group/customer ratios, organization wallets, subscriptions, task isolation and all prior pending Seedream 5.5 edits. No default price, database migration or replacement billing path was added. Installed plugin copies must be updated/enabled with the new plugin source to register its declared routes.
- Validation: targeted plugin, middleware, router and common Go regressions passed for all six H3 variants, native request forwarding, explicit zero/false, mapped polling URLs, bounded estimates and final usage, forged-marker rejection, public IDs/model privacy, cross-user/cross-organization/plugin isolation, unauthenticated 401 responses, endpoint defaults and CORS scope. Existing Hailuo usage-profile and Doubao/video endpoint regressions passed in the same run. Changed backend packages build successfully; default frontend production build and targeted formatting checks passed. Targeted Oxlint reports pre-existing type-import, replaceAll, curly and unused-import diagnostics in the existing model-editor/sample files; those unrelated areas were not rewritten. No full repository test/typecheck pass is claimed. No live paid upstream request or browser interaction was performed; MySQL/PostgreSQL were not exercised, and no database behavior changed.
- Commit and push: not committed and not pushed.

## 2026-11-13 - Publish native H3 endpoints and Seedream 5.5

- Publication status supersedes the earlier local-only status of the preceding Seedream 5.5 and native H3 endpoint entries: source commit d31c47c31 (feat: add native H3 task endpoints and Seedream 5.5 models) was successfully pushed to origin/main on 2026-11-13 at the user's request.
- Scope and preservation: the two entries' behavior, retained local billing/customizations and validation limitations remain applicable. No additional runtime change is included in this publication record.
- Validation: staged diff whitespace checks passed; previously completed targeted regressions, backend package builds and default frontend production build remain applicable. GitHub Actions owns container image publishing; no local Docker image was built and workflow success is not asserted.
- Commit and push: source commit d31c47c31 confirmed pushed; this documentation-only follow-up records that receipt.

## 2026-11-12 - Show the current page in browser tab titles

- Local reason: every default-theme page kept the site name as its browser title, making open tabs difficult to distinguish.
- Changed: mounted a single reactive document-title component in the default root route. Public pages, authentication pages, console pages, organization pages, logs and individual settings sections now use `Page name | System name`, as requested. Navigation, back navigation, language changes and site-name updates refresh the title. Removed competing asynchronous startup title writes; route metadata stays lightweight without importing settings forms into the public entry point.
- Preserved: homepage site-name title, branded public SEO titles/descriptions, favicon initialization, cached status refresh, protected project identifiers, classic theme, routing, authentication, and all API/billing behavior. Dynamic detail titles do not include query parameters or task/user identifiers.
- Validation: targeted Oxlint and Oxfmt, default production build, and git diff --check passed. Browser verification against the local mock confirmed Chinese/English titles, client-side navigation, back navigation, the homepage title and the OpenAI-compatible public SEO title. Route coverage audit found title mappings or dynamic rules for all 59 rendered page routes, plus 13 redirect-only routes; all configured page-title keys already have Chinese translations. Full TypeScript checking reports 34 existing errors in unrelated files, including missing test dependencies; no edited file reports a type error. No production service was changed.
- Commit and push: implementation committed as `7766be69b` (`fix: update browser tab titles on navigation`) and pushed to `origin/main` on 2026-11-12. This push-status update is included in the following documentation-only commit.

## 2026-11-12 - Classify wallet funding sources

- Local reason: the unified wallet balance needed an auditable distinction between paid credits and system gifts without changing spendable-balance or relay billing semantics.
- Changed: added an idempotent wallet funding ledger, paid/gift/adjustment/unclassified classifications for administrator credits and redemption codes, automatic records for top-ups, registration/check-in/invitation/referral rewards, and private administrator ledger APIs. The wallet shows cumulative paid and gift credits; administrators can inspect paginated records with notes, references and operators.
- Preserved: `User.Quota` remains the single spendable balance; relay consumption, reservations, refunds, organization-wallet accounting, payment amounts and existing quota APIs remain unchanged. Refunds and settlement reversals never create funding records. Sensitive ledger notes and operator metadata are not exposed through the self endpoint.
- History limitation: no historical balance reconstruction or backfill is performed. Existing balances and old transactions remain unclassified; statistics begin when the ledger feature records a new event.
- Validation: default frontend production build, targeted Oxlint/Oxfmt, and `git diff --check` passed. Added backend regression coverage for idempotency, rollback, classification, privacy, redemption immutability, check-in/registration recording, adjustment bounds and exact lifetime totals. Go tests and gofmt could not run because no Go toolchain is installed in the workspace; full frontend typecheck remains blocked by existing unrelated diagnostics and missing test dependencies.
- Commit and push: committed as `910891a91` (`feat: track wallet funding sources and show chat refusals`) and pushed to `origin/main` on 2026-11-12. This confirmed status is recorded in the following documentation-only commit.

## 2026-11-12 - Show Claude refusal responses in Playground

- Local reason: Claude refusal responses were converted to `finish_reason=content_filter`; the Playground completed the stream with no visible assistant content, so users saw no response even though the request had ended.
- Changed: the Playground now recognizes refusal finish frames in streaming and non-streaming chat responses. Empty refusals display a localized notice asking the user to rephrase the prompt; any text already returned by the model is preserved. Added the notice to all frontend locale files and a regression test for both response modes.
- Preserved: upstream refusal handling, admin reject-reason logging, billing, usage accounting, retry behavior, non-refusal finish reasons, and existing wallet funding changes in the working tree.
- Validation: the focused Playground compatibility test passed (4 tests), targeted Oxlint and Oxfmt passed, the default frontend production build passed, and `git diff --check` passed. Full TypeScript checking remains blocked by pre-existing missing test dependencies and unrelated existing diagnostics. Go tests/build were not run because no Go toolchain is installed in the workspace.
- Commit and push: committed as `910891a91` (`feat: track wallet funding sources and show chat refusals`) and pushed to `origin/main` on 2026-11-12. This confirmed status is recorded in the following documentation-only commit.

## 2026-11-12 - Fix GHCR Go build import error

- Local reason: the GHCR Docker build failed because `model/checkin.go` retained an unused `common` import after the wallet funding refactor.
- Changed: removed the unused import; no runtime behavior changes.
- Preserved: check-in rewards, wallet funding ledger behavior, relay billing, and all frontend changes.
- Validation: inspected the failing compiler diagnostic, verified the import is no longer referenced, and ran `git diff --check`. The local Go toolchain is unavailable, so a local Go build was not possible; GHCR is the authoritative build check.
- Commit and push: committed as `de89700cc` (`fix: remove unused checkin import`) and pushed to `origin/main` on 2026-11-12. This confirmed status is recorded in the following documentation-only commit.

## 2026-11-12 - Sync upstream reliability fixes and add Epay RSA signing

- Local reason: catch up on selected upstream reliability fixes and support Epay gateways that require RSA signatures, while preserving the site's existing account, organization, subscription, wallet, billing and provider customizations.
- Integrated upstream commits: `706144769` (HMAC integrity for Redis authentication caches), `2de51a19e` (Redis Cluster cross-slot-safe cache keys), `9b473a3fe` (recompute two-factor failure counts after lockout expiry), `ada15c050` (preserve manually disabled channel state), `48a6c87f9` (persist OAuth inviter), `9c2c370a6` (retain SQLite WAL and busy timeout for bare paths), `651d5a213` (retain xAI streaming cache-token details), `ba5f73677` (use Gemini Embedding usage metadata), `0409deccf` (map DeepSeek developer role to system), `55515dbae` (recognize the exact bare streaming `[DONE]` marker), and `fcc241cdf` (retry channel selection from highest priority after affinity failure). `54788117d` (record accepted non-streaming requests after context cancellation) was audited and is already present; no duplicate code was added.
- Changed: added Epay MD5/RSA selection, merchant private-key and platform public-key settings, RSA request signing and callback verification. RSA activation validates both keys; the settings API does not return private key material. The payment settings UI saves keys before enabling RSA and stops on a failed option update. Upgraded `go-epay` to `v0.0.6` for its RSA support and added callback/signature regression coverage. Added authentication-cache integrity helpers and regression coverage for tampering, cross-identity cache reuse, database fallback, quota freshness and session revocation.
- Preserved: existing MD5 Epay configuration remains the default; RSA credentials are not used while MD5 is selected. Existing account balances and funding records, organization and subscription wallets/keys, billing and settlement behavior, custom token fields, model pricing, task plugins, channel settings and OAuth behavior outside inviter persistence remain intact. No wallet conversion or payment accounting semantics changed.
- Deferred / deliberately skipped: official Vertex Gemini Omni 1.2 Flash video plugin work remains deferred as requested. No other upstream items outside the selected fixes above were pulled in.
- Validation: `git diff --check`, Go formatting, changed-package Go build (`common`, `model`, `controller`, `service`, `relay/...`), default frontend production build, targeted Oxfmt/Oxlint, and overlay-based regression tests for authentication caches, two-factor lockout, channel status, Epay callbacks and option validation passed. Full controller/model test suites remain blocked by pre-existing missing symbols and legacy test compilation errors; full frontend typecheck remains blocked by existing missing test dependencies and unrelated diagnostics. MySQL/PostgreSQL matrix tests require configured external database URLs and were not run. No live payment gateway or production account was used.
- Commit and push: not committed and not pushed; the user requested this round remain local.

## 2026-11-11 - Configure Official WeChat QR scan reply

- Local reason: administrators need to customize the message sent after a user scans the Official WeChat login or binding QR code.
- Changed: added a persisted `WeChatOfficialScanReply` setting to the authentication settings page and use it in the callback. An empty value preserves the existing purpose-aware default message.
- Preserved: QR login/binding state transitions, callback signature verification, subscription auto-reply, custom menu replies, and the existing default scan message.
- Validation: default frontend production build, translation JSON validation, formatting, and `git diff --check` passed. The controller callback regression test was updated to assert the configured reply; Go tests could not run because the Go toolchain is unavailable in the environment.
- Commit and push: included in the local commit for these changes; pushing to origin/main.

## 2026-11-11 - Require dedicated keys for subscription usage

- Local reason: wallet-versus-subscription billing preference allowed ordinary API keys to consume quota plans automatically, making usage ambiguous now that subscriptions issue dedicated keys.
- Changed: ordinary API keys now bill only the wallet; subscription keys remain bound to their specific quota or token plan. Removed the billing preference selector and update API from both frontend themes, removed the backend preference endpoint and log field, and clarified the key behavior in the subscription page. The persisted user-setting field remains for backward compatibility but is ignored.
- Preserved: subscription-key group/model restrictions, plan purchase and settlement behavior, token-based billing, standalone Web Tools wallet charges, wallet accounting, and legacy serialized user settings.
- Validation: default-theme production build passed; classic-theme ESLint and Prettier checks passed; Oxfmt, mock syntax validation, and `git diff --check` passed. Added a service regression test proving a general key ignores a legacy `subscription_only` setting and uses wallet funds, while a dedicated subscription key still consumes its bound plan. Go tests could not run because Go is not installed. Classic-theme production build is blocked by the installed `date-fns-tz` package importing subpaths not exported by the installed `date-fns` version. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Show subscription model restrictions and preview examples

- Local reason: the preview's multi-model token plan already contained an allowlist, but the active default subscription cards did not display it; two other token fixtures omitted the model restrictions required by real plans.
- Changed: traced `/subscription-plans` to `SubscriptionPlansPage` and `SubscriptionPlansCard`; show token-plan model allowlists in plan cards, owned subscriptions, and purchase confirmation, with wrapping for long names. Local preview now includes a GPT-4.1-only plan, a GPT-4.1/Claude plan, and a plan with unlimited token allowance restricted to three named models.
- Preserved: real plan storage, model authorization, dedicated-key billing, Credits plans, pricing, and all pending source changes. No production plans were created or edited.
- Validation: targeted Oxlint and Oxfmt, mock syntax check, and default production build passed. Full typecheck remains blocked by existing unrelated errors and missing test dependencies; no diagnostics in the two changed subscription components. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Display subscription purchase wallet amounts as money

- Local reason: the active default purchase dialog appended Credits to the wallet cost and available balance even though they represent money used to buy the plan.
- Changed: the purchase dialog now converts the required and available wallet quota through the existing billing currency formatter and displays monetary values without the Credits suffix, including in token-display mode.
- Preserved: plan Credits/token entitlements, stored wallet quota, exchange rates, payment cost calculation, balance validation, and subscription payment APIs.
- Validation: targeted Oxfmt/Oxlint, default production build, and `git diff --check` passed. Full typecheck remains blocked by existing unrelated errors and missing test dependencies, with no diagnostics in the changed purchase dialog. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Add a test organization to the local preview

- Local reason: the user requested a local test organization, but the mock API had no organization endpoints to populate the existing organization selector and workspace.
- Changed: added a local-only “测试组织” fixture owned by the demo account, with one owner and zero balance. Added authenticated mock organization list/create/detail and the member, invitation, key, usage, transaction, and log reads required by the existing organization page. Initial fixture is recreated on mock restart; additional organizations are in memory only.
- Preserved: production organization APIs, memberships, wallets, billing, organization UI, and all pending subscription changes. No production organization or funding was created.
- Validation: mock syntax check and targeted formatting passed; targeted lint has only the existing server console warning. Restarted the local mock and verified organization name/owner, all six workspace subresource responses, anonymous rejection, and HTTP 200 from the frontend organization route. Browser rendering was not verified. `git diff --check` passed. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Keep organization management accessible from the workspace sidebar

- Local reason: the organization workspace sidebar exposed only Wallet, leaving no direct way back to organization management after navigating away.
- Changed: traced the active default sidebar through `useSidebarView` to `useSidebarData`; added “Manage organizations” below Wallet in organization space. Added `/organizations/manage` to reuse the current organization's management view without resetting the selected workspace. The route retains the organization feature guard and redirects users without an active organization to the existing selector; generated route metadata was updated.
- Preserved: personal-space `/organizations` selection behavior, organization creation and invitations, top workspace switching, existing management permissions, billing, classic frontend, and all pending changes.
- Validation: default production build and targeted Oxfmt/Oxlint passed. Full typecheck remains blocked by existing unrelated diagnostics and missing test libraries, with none in the changed files. `git diff --check` passed. Browser interaction was not verified. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Add AstraFlow Omni video generation and modality pricing

- Local reason: add the actual `gemini-omni-1.2-flash` model to AstraFlow using the provider's native interaction API and separate input/text-output/video-output token prices. The older documentation model `gemini-omni-1.1-flash-preview` is deliberately not substituted.
- Changed: AstraFlow factory version 1.1.0 declares model-specific usage profiles, native POST `/v1beta/models/interactions` and GET `/v1beta/models/interactions/:id`, all four task types, native multimodal/multiturn pass-through, synchronous immediate completion and asynchronous polling. Completion usage validates and splits modalities instead of treating all output tokens as video. Three bounded token estimates reserve quota; existing checked expression conversion, settlement/refund and terminal-task guards perform the accounting. Missing/invalid modality usage retains the reservation and records an anomaly.
- Changed: avoid a Gin wildcard collision by dispatching native submits through the existing Gemini POST namespace before distribution; ordinary Gemini requests keep their existing relay. Added the public model name to the narrow task view. Omni alone allows bounded 64 MiB JSON video responses and bounded inline artifact decoding. Range/HEAD content and authenticated task-log previews reuse existing ownership and artifact access checks; dashboard lists omit binary media without modifying native results. Successful accepted Omni responses are not retried after parsing/read errors.
- Changed: traced the production default plaza to `features/pricing/index.tsx` / `CatalogModelCard`; show three modality token prices and preserve customer multipliers/discount colors. Existing schema-based model detail tables display the same columns. Added translated text-output labels and `docs/astraflow-omni.md` with API, price, precharge and payload-limit configuration.
- Preserved: enhancement model native paths, all existing resolution/FPS combinations, ten-second precharge and duration settlement; ordinary OpenAI billing, other task plugins and their response limits; pricing overrides, group/customer ratios, quota saturation auditing, organization ownership and subscription key isolation. No upstream price history, new wallet currency, database migration or protected project identity changes were introduced.
- Validation: six Node plugin contract/regression tests, all 26 default pricing-library tests and five task-media tests passed; default production build, targeted frontend Oxlint/Oxfmt, plugin/mock syntax checks and `git diff --check` passed. Added Go regressions for route coexistence, plugin/profile registration, token usage, scoped limits, inline-content validation, media omission and Range/HEAD; Go tests and gofmt could not run because no local Go toolchain is installed. Full frontend lint/typecheck remain blocked by pre-existing unrelated errors/missing testing libraries; this round's changed files have no typecheck diagnostics. No live paid upstream request or browser playback was performed. Classic's pre-existing date-fns dependency build failure remains outside this round.
- Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11; user authorized bundling this with the preceding subscription, price-color, local-preview and organization-navigation changes. GitHub Actions remains responsible for building/publishing the deployment image after push.

## 2026-11-11 - Keep AstraFlow pricing terminology in Tokens

- Local reason: the user clarified that internal plugin pricing should retain Tokens terminology instead of the external-facing Chinese subscription wording.
- Changed: AstraFlow's three Omni usage labels now read 输入 Tokens, 文本输出 Tokens, and 视频输出 Tokens. Bumped the factory plugin to 1.1.1 so installed plugins can receive the metadata correction; aligned the integration guide's labels and USD / 1M Tokens unit.
- Preserved: usage field keys, internal `token` unit, expressions, million-token conversion, precharge, settlement, enhancement model behavior, and subscription/plaza terminology outside these plugin labels. No frontend rendering or accounting code changed.
- Validation: plugin syntax, the six existing Node contract tests, and `git diff --check` passed. This metadata/documentation-only correction does not require a frontend build or live upstream call.
- Commit and push: included in `693fec817` (`fix: retain Tokens terminology in AstraFlow pricing`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Add card and table views to the default model plaza

- Local reason: the default model plaza offered only a card grid, which is less efficient when comparing many models and their prices side by side.
- Changed: added an accessible card/table toggle to the active default catalog, persist the selection in local storage, and keep the existing search, filters, sorting, customer-specific prices, discount indicators, usage metrics, and incremental loading shared between views. Card and table views render discount and free badges through the same component, preserving label text, icon, dimensions, and colors. On the model plaza only, replaced the collapsing floating navigation with a full-width sticky bar and persistent bottom divider; it reserves its height so catalog content starts below it. Other public pages retain the existing floating navigation. After the supplied table reference, the table groups input/output/cache/modality/usage/tool price columns and shows the provider. Cache prices have separate columns for generic read/write, image cache, and configured 1h/12h write tiers. Subtle vertical dividers align across grouped headers, subheaders, and data cells. The model column remains fixed while scrolling horizontally, with an opaque header background so scrolled headings do not show through. The model name opens details; there is no separate trailing details action column or release date. Configured cache tiers, image/audio prices, task usage prices and tools appear as separate columns only when present in the filtered catalog. Card view remains the default.
- Follow-up: aligned the model plaza sticky header with the console app bar's shared 48px height and 8/12px horizontal padding; desktop navigation now follows the console's `lg` breakpoint, while the filter sidebar uses the shared header height for its sticky offset.
- Preserved: model detail routing, API data, price calculations, responsive card layout and classic-theme pricing page.
- Validation: targeted Oxfmt, default production build, cache-expression regression test, and `git diff --check` passed. Targeted Oxlint passes for the pricing page and public layout; the public header still reports six existing `no-nested-ternary` / `no-array-index-key` diagnostics in its existing navigation rendering. Browser verification confirmed the table renders in the mock catalog, retains its selected view after reload, scrolls horizontally at a narrow viewport, and keeps the fixed model heading opaque with aligned vertical dividers, no trailing action column, and no release date. Compared the card and table views: their 7-fold discount badge uses the same gold style; the mock catalog has no free-priced model, while both views use the shared free badge and detection logic. The latest full TypeScript check is blocked by missing test dependencies and existing diagnostics in unchanged files; the edited files reported no TypeScript errors. Browser scrolling confirmed the sticky public bar and divider stay above catalog content without overlap. No live backend API or production catalog was involved.
- Follow-up validation: default production build and Oxfmt passed. Browser preview confirmed the 48px full-width header and divider remain above the catalog while scrolling at desktop width; the responsive menu breakpoint is aligned to `lg`. The preview server remains available at `http://localhost:3002/pricing`.
- Commit and push: included in `2c45e91af` (`feat: add model plaza table view and align navigation`); pushed to `origin/main` on 2026-11-11.

## 2026-11-11 - Add Official WeChat account operations

- Local reason: administrators need to manage follow-up replies and custom menus for the already-supported Official WeChat callback without affecting QR login and account binding.
- Changed: added persisted subscription-reply and menu-draft options, a guarded admin menu-sync endpoint, local menu validation and WeChat menu create/delete calls, text replies for ordinary subscriptions and configured `CLICK` buttons, and a visual editor for up to three root buttons with one level of submenus and click/view actions.
- Preserved: existing Official WeChat QR login, QR binding, callback signature verification, plaintext callback mode, legacy WeChat login fields, server-side AppSecret/Token handling, and all unrelated OAuth providers. Menu drafts are local until an administrator explicitly syncs them; empty drafts delete the remote menu.
- Validation: default frontend production build, targeted Oxlint, Oxfmt, and `git diff --check` passed. Full TypeScript checking remains blocked by pre-existing missing test dependencies and unrelated diagnostics. Go tests/gofmt could not run because the local Go toolchain is unavailable; controller regression tests were added for subscription replies, menu click replies, validation limits, URL validation, and QR behavior remains covered by existing tests.
- Commit and push: feature implementation committed as `17606ad5e` (`feat: add official WeChat account operations`) and pushed to `origin/main` on 2026-11-11. This push-status update is included in the following documentation-only commit.

## 2026-11-11 - Align AstraFlow Omni model detail pricing

- Local reason: `google/gemini-omni-1.2-flash` showed AstraFlow token prices on the catalog card but ordinary Gemini input and Google Search prices in model details.
- Changed: the active default model detail view now selects the same configured tiered task-plugin pricing variant as the catalog card for its billing label and group pricing table. It omits built-in tool surcharges tied to regular-channel pricing while a task-plugin variant is displayed.
- Preserved: model capability metadata, descriptions, context limits, API details, performance metrics, ordinary model pricing when no configured task-plugin variant exists, and all backend billing behavior.
- Validation: targeted Oxfmt, default-theme production build, and `git diff --check` passed. Targeted Oxlint reported existing diagnostics elsewhere in `model-details.tsx`; none point to the changed lines. This local fix has not been committed or pushed.

## 2026-11-11 - Preserve precision for task token prices

- Local reason: task token prices such as `jev-1.14` at `0.042` were rounded to `0.04` in the catalog card and model detail view.
- Changed: shared task token-price formatting now preserves up to six fractional digits while removing insignificant trailing zeros; added a regression test for both `0.042` and `0.04`.
- Preserved: stored price values, billing expressions, quota calculations, non-token task-price formatting, and actual billing behavior.
- Validation: 17 targeted pricing tests, Oxfmt, default-theme production build, and `git diff --check` passed. Targeted Oxlint still reports one pre-existing `curly` diagnostic at `dynamic-price.ts:215`, outside this change. This local fix has not been committed or pushed.

## 2026-11-11 - Refresh model and API-key endpoint catalogs

- Local reason: recently registered model APIs were missing from the model editor endpoint templates and the API-key endpoint drawer.
- Changed: added model endpoint templates for image edit/query, OpenAI Responses retrieval, OpenAI video generation/query/content, AstraFlow submit/status and Gemini interaction retrieval, plus generic task-plugin submission, query, and artifact routes. Added the same user-callable routes to the API-key endpoint drawer.
- Preserved: endpoint routing, authentication, plugin selection, model mappings, and billing behavior; upstream-only provider URLs are not presented as gateway endpoints.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed. Targeted Oxlint reports the existing `no-import-type-side-effects` diagnostic at `models/constants.ts:1`; no new diagnostics were introduced by these endpoint entries. Go tests/build were not run because the local Go toolchain is unavailable.

## 2026-11-11 - Hide internal task-plugin routes from public endpoint viewer

- Local reason: the API-key endpoint viewer exposed AstraFlow's internal task protocol and generic task-plugin routes to external users.
- Changed: removed the AstraFlow and generic task-plugin protocol groups from the user-facing endpoint drawer. Admin-only model editor endpoint templates remain available for configuring supported model calls.
- Preserved: backend task routes, plugin execution, model editor configuration, all public OpenAI/Anthropic/Gemini/media endpoints, authentication, and billing behavior.
- Validation: targeted Oxfmt, default frontend production build, and `git diff --check` passed. Go tests/build were not run because the local Go toolchain is unavailable.

## 2026-11-11 - Display all multimodal token prices in model details

- Local reason: Gemini Omni model details incorrectly classified `input_tokens`, `text_output_tokens`, and `video_output_tokens` as the simple input/output token view, hiding its text and video output prices.
- Changed: simple task token pricing now applies only when all token usage fields are the conventional input/output pair; multimodal token schemas remain in the task pricing table so each configured field is shown.
- Preserved: ordinary input/output token pricing, catalog card display, group discounts, plugin variant selection, and all billing calculations.
- Validation: the focused pricing regression suite passed (18 tests), Oxfmt and the default-theme production build passed, and `git diff --check` passed after formatting the log. No live backend/catalog data was required.
- Commit and push: included in the local commit for these changes; pushing to origin/main.

## 2026-11-10 - Resolve dashboard identity for personalized public pricing

- Local reason: customer-specific model multipliers were effective for billing, but the public model plaza still displayed the general multiplier because optional authentication only read legacy cookies and ignored the default frontend's dashboard Bearer token. The earlier frontend resolution/cache fix did not cover this authentication gap.
- Changed: optional dashboard authentication now delegates requests carrying Authorization to the existing full user-authentication path, including signature, active-session/version, user-status, and user-ID checks. Public pricing responses return `Cache-Control: private, no-store` and vary by authentication headers/cookies so shared caches cannot reuse customer prices.
- Preserved: anonymous access without credentials, legacy-cookie behavior, the active default catalog card/detail rendering and account/workspace query keys, all configured multipliers, billing expressions, quota deductions, and task/plugin customization are unchanged.
- Validation: existing frontend pricing-data tests passed (3 cases). Added a regression test through the actual public pricing middleware/controller with dashboard tokens: customer 0.6 versus general 0.8, interleaved users/anonymous requests, a spoofed user-ID header, mismatched/missing user-ID headers, and revoked sessions. Backend tests and Go formatting could not run because the local Go toolchain is unavailable; `git diff --check` passed.
- Commit and push: included in `06950bc2f` (`fix: restore dashboard login and personalized responsive catalog`); pushed to `origin/main` on 2026-11-10.

## 2026-11-10 - Keep default catalog cards within mobile screens

- Local reason: the active default model plaza's implicit grid columns could grow to the cards' intrinsic content width on phones, leaving their right edges, arrows, and discount badges clipped by the public layout.
- Changed: traced the production route to `CatalogPricing` / `CatalogModelCard` in `web/default/src/features/pricing/index.tsx`; defined explicit single-column mobile tracks and shrinkable cards, carousel, price/info rows, and skeletons. The mobile skeleton now hides the desktop filter sidebar, matching the loaded page. Cleaned existing lint errors in the touched page with equivalent display-unit/filter/style logic and stable decorative keys.
- Preserved: desktop sidebar/three-column breakpoints, carousel artwork cropping, modality-tab horizontal scrolling, pricing and customer-discount data, task-plugin pricing, and backend billing behavior. The separate classic card path was deliberately unchanged.
- Validation: reproduced a roughly 418px-wide card column inside 320/375/390px viewports before the fix. Browser checks using the actual page with local API fixtures, both with and without a carousel, found zero overflowing cards at 320, 375, 390, 430, 768, and 1440px afterward; inspected the mobile screenshot. Production build, all 24 pricing-library tests, targeted Oxlint/Oxfmt, and `git diff --check` passed. Full typecheck remains blocked by existing unrelated diagnostics and missing test dependencies; neither changed frontend file reported a type error.
- Commit and push: included in `06950bc2f` (`fix: restore dashboard login and personalized responsive catalog`); pushed to `origin/main` on 2026-11-10.

## 2026-11-10 - Stop CORS from rejecting this deployment's login requests

- Local reason: the public API CORS feature reused a fixed dashboard origin list for every `/api/*` request. Browser login/refresh POSTs include Origin even on the same site, so deployments using another hostname could receive 403 before their authentication controllers ran. The secure refresh origin guard also failed same-host HTTPS deployments behind an HTTP reverse proxy unless explicitly listed.
- Changed: dashboard CORS now accepts the deployment's exact host/port origin, the configured ServerAddress origin, and explicitly trusted session origins in addition to existing first-party origins. Same-host HTTPS requests forwarded over HTTP are recognized without trusting forwarded-host/proto headers. The refresh/logout origin guard shares the same exact-host reverse-proxy handling. Rejected CORS requests now return `CORS_ORIGIN_FORBIDDEN` with a descriptive message instead of an empty body.
- Preserved: public `/v1/*` disabled/allowlist/wildcard policies, explicit-origin dashboard credentials, foreign-origin blocking, refresh/logout origin protection, login/session validation, billing, and all earlier pending catalog fixes. No wildcard was added to dashboard origins.
- Validation: added middleware regression coverage for login and refresh with direct HTTPS, proxy TLS termination, trusted origins with internal hosts, configured ServerAddress, spoofed forwarded hosts, wrong ports, HTTP downgrade, malformed/null origins, and public wildcard isolation from dashboard routes. `git diff --check` passed. Go tests/gofmt cannot run because the local Go toolchain is absent; production deployment and actual browser recovery remain unverified.
- Commit and push: included in `06950bc2f` (`fix: restore dashboard login and personalized responsive catalog`); pushed to `origin/main` on 2026-11-10. Production recovery still requires deployment and browser verification.

## 2026-11-10 - Color discounted task prices in model details

- Local reason: task pricing rows applied the group multiplier numerically but rendered the discounted values with the default text color, unlike token and image pricing rows.
- Changed: task pricing fixed prices, usage-unit prices, and free-quantity labels now use the success color whenever the active group multiplier is below 1.
- Preserved: original-price groups, billing calculations, displayed amounts, task conditions, and all non-task pricing presentation remain unchanged.
- Validation: targeted frontend lint, production build, and `git diff --check` passed. No backend changes; commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-10 - Move user subscriptions to a dedicated Credits/Tokens page

- Local reason: subscription plans were embedded in the wallet, mixing balance top-ups with recurring model-access plans.
- Changed: added an authenticated `/subscription-plans` page, moved the full plan browser and purchase flow there, added a `Credits | Tokens` segmented switch, and documented `1 quota = 1 Credit`. The wallet now keeps a compact link to the subscription page. Added personal sidebar visibility/configuration for the new entry and retained the existing admin subscription-management route.
- Preserved: quota and token billing modes, payment methods, purchase limits, subscription preference, subscription keys, backend `quota` storage, deduction logic, organization wallet behavior, and the existing purchase dialog/API contracts.
- Validation: frontend production build, targeted Oxfmt, and `git diff --check` passed. Targeted Oxlint still reports the repository's existing React Compiler diagnostics in the touched wallet, purchase-dialog, and sidebar-settings files; no new build or type errors were reported. Full typecheck remains blocked by existing unrelated diagnostics and missing test dependencies; commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-10 - Add local preview authentication fixtures

- Local reason: the standalone subscription page requires an authenticated session, while the frontend mock server had no login, self-user, or subscription-plan endpoints for local preview.
- Changed: added a clearly local-only demo account (`demo@example.com` / `demo123456`), bearer-token session responses, and representative Credits/Tokens plans to `web/default/mock/server.mjs`.
- Preserved: production authentication, subscription APIs, payment behavior, and all non-mock server code are unchanged.
- Validation: `node --check mock/server.mjs` and local login/plan endpoint requests passed. This fixture is for local preview only; commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-10 - Localize subscription token terminology and expand preview plans

- Local reason: Chinese subscription billing should distinguish model tokens from API access tokens, and the local preview needed enough plan variety to review the Credits/Tokens switch.
- Changed: subscription-specific token labels now use “词元” in Chinese while API key and general usage terminology remains unchanged; local mock data now includes three Credits plans and three token plans with varied periods, resets, limits, and group/model scopes.
- Preserved: production subscription billing contracts, internal `billing_mode` values, quota/token accounting, and non-subscription translations remain unchanged.
- Validation: targeted formatting, `node --check web/default/mock/server.mjs`, frontend production build, and `git diff --check` passed. Commit and push: included in `3c3154a6d` (`feat: add AstraFlow Omni and subscription workspace updates`); pushed to `origin/main` on 2026-11-11.

## 2026-11-09 - Hide billing expressions from user log details

- Local reason: regular users should see the amount they paid without needing to interpret the stored dynamic billing expression, while administrators retain the detailed pricing breakdown.
- Changed: tiered billing logs now record the rounded pre-group quota as `original_quota` for the billing detail view, falling back to the pre-consume estimate when settlement usage is unavailable. The default usage-log details dialog renders the dynamic expression section only for administrators and adds a localized Original Cost row when the field is present.
- Preserved: actual deductions, group multipliers, expression evaluation, admin raw-data access, and historical logs without `original_quota` are unchanged.
- Validation: added focused backend coverage for settled and estimated original quotas; frontend production build and `git diff --check` passed. The Go toolchain is unavailable locally, and full Oxlint remains blocked by pre-existing repository diagnostics (including an unchanged details-dialog warning). Commit and push: pending.

## 2026-11-09 - Avoid false no-match billing labels in usage logs

- Local reason: image/video and other usage-based expressions can settle correctly without the token-oriented tier parser producing a matched tier label, which made normal charges appear as “No matching results”.
- Changed: usage-log summaries now suppress the no-match label when no runtime match is available, preserve explicit request-rule/base-tier matches, and safely use the sole parsed tier when an expression has only one tier. The billing dialog likewise omits an empty matched-tier row.
- Preserved: billing expressions, runtime tier selection, quota calculation, and DeepSeek peak/off-peak display behavior are unchanged.
- Validation: targeted dynamic-pricing tests (13 cases), frontend production build, and `git diff --check` passed; Go tests remain unavailable because the local Go toolchain is missing. Commit and push: pending.

## 2026-11-09 - Show user-specific model multipliers in the catalog

- Local reason: model cards and details showed the generic multiplier instead of a user's configured per-model override because the frontend recomputed an effective multiplier from separate values, despite the pricing API already returning the resolved per-model multiplier.
- Changed: default-theme pricing data now prefers the backend-resolved `model_group_ratio` for each model and isolates React Query pricing entries by user and active organization.
- Preserved: older API responses without per-model resolved ratios keep the previous fallback calculation; billing and quota deduction logic are unchanged.
- Validation: focused pricing-data tests (3 cases), frontend production build, formatting, and `git diff --check` passed. Full typecheck remains blocked by existing repository errors and missing test dependencies; no new diagnostics were reported in the changed pricing files. Commit and push: pending.

## 2026-11-09 - Restore task result previews in usage logs

- Local reason: successful asynchronous image, video, and audio tasks only exposed a video link in the task log, and the link opened outside the dashboard instead of previewing the result in place.
- Changed: task logs now detect image/video/audio outputs and show a media preview dialog with native image, video, and audio controls. A session-authenticated dashboard endpoint returns signed task artifact URLs so browser media elements can play proxied content without an API key; stored task result URLs remain a video fallback when a plugin does not enumerate artifacts. Results already pointing to the gateway video proxy reuse its channel-aware proxy flow to avoid a self-request loop. Added localized video playback failure text.
- Preserved: existing task details and failure dialogs, audio result URLs, the public task artifact API response shape, and upstream credential isolation remain unchanged.
- Validation: task media extraction tests (4 cases), frontend production build, and `git diff --check` passed. Full frontend typecheck remains blocked by pre-existing repository errors and missing test dependencies; Go formatting/tests could not run because the Go toolchain is unavailable. Commit and push: pending.

## 2026-11-09 - Configure browser CORS for public APIs

- Local reason: customers need browser applications on external domains to call public relay APIs without adding each origin to a compiled-in allowlist.
- Changed: added a Security settings policy for `/v1/*` with disabled, allowlist, and allow-all modes; allowlist entries are validated HTTP(S) origins, wildcard access returns `Access-Control-Allow-Origin: *` without cookies, and preflight methods/headers remain explicitly bounded. `/api/*` and dashboard routes keep the existing first-party origin list and credential behavior.
- Preserved: existing first-party CORS behavior by default, API-key authentication, backend and admin route authorization, and non-browser API requests.
- Validation: frontend production build, targeted media/pricing tests (7 cases), Oxlint/Oxfmt on the changed CORS UI, and `git diff --check` passed. Full frontend typecheck remains blocked by pre-existing repository diagnostics and missing test dependencies; Go tests could not run because the local Go toolchain is unavailable.
- Commit and push: pending.

## 2026-11-08 - Collapse duplicate model-detail task pricing

- Local reason: the model detail page rendered two task-pricing tables when the model-level and plugin-level configurations produced the same visible usage prices.
- Changed: task-pricing section deduplication now compares the normalized usage schema and parsed display tiers, so equivalent expressions and schema metadata render once even when their raw expression formatting or object key order differs. Distinct prices or usage definitions remain separate.
- Preserved: group ratios, plugin-specific overrides, model-level dynamic pricing, task pricing units, and all billing calculations remain unchanged; this only affects the public model-detail display.
- Validation: `bun run build`, targeted Oxfmt checks, and `git diff --check` passed.
- Source commit and push status: `54613348e` (`fix: refine ordinary and plugin pricing display`) pushed successfully to `origin/main`.

## 2026-11-08 - Separate ordinary and task-plugin pricing editor views

- Local reason: the model pricing editor rendered model-level pricing and task-plugin overrides together, making the two billing scopes difficult to distinguish.
- Changed: added a segmented switch for `OpenAI Compatible` and `Task plugin pricing`; the selected scope controls which editor is visible, while the existing pricing fields, plugin rows, draft state, and save payload remain unchanged. The switch appears only when task-plugin pricing is loading or available and resets to the ordinary view when no plugin matches the model.
- Preserved: all pricing calculations, expression serialization, plugin override precedence, model plaza display, and the existing per-token/per-request/expression tabs.
- Validation: `bunx oxfmt --check src/features/system-settings/models/model-pricing-sheet.tsx`, `bun run build`, and `git diff --check` passed.
- Source commit and push status: included in `54613348e` (`fix: refine ordinary and plugin pricing display`), pushed successfully to `origin/main`.

## 2026-11-08 - Seed ordinary OpenAI Seedream usage before pre-consume

- Local reason: ordinary OpenAI-compatible Seedream image requests failed before submission when their tiered expression referenced response usage fields such as `images_above_1_5k`; the initial pre-consume ran before the upstream response and evaluated those fields as `nil`.
- Changed: the tiered pricing path now derives a bounded Seedream estimate from the validated image request (`n`, `size`, and reference-image count) before the first expression run. The image relay still replaces this estimate with validated upstream `usage` and output-size facts for final settlement.
- Preserved: task-plugin billing, native VolcEngine/Ark image billing, ordinary token expressions, response-usage settlement, request payload redaction, and all unrelated models remain on their existing paths.
- Validation: added a regression test covering the ordinary Seedream pre-consume expression and passed `git diff --check`. Go tests and `gofmt` are unavailable because the Go toolchain is not installed in this environment.
- Source commit and push status: included in `54613348e` (`fix: refine ordinary and plugin pricing display`), pushed successfully to `origin/main`.

## 2026-11-08 - Allow task usage fields in the pricing preview estimator

- Local reason: the model pricing editor rejected valid Seedream fields such as `images_above_1_5k` in its local preview with `Unsupported task usage field`.
- Changed: the frontend estimator now receives the model's declared task usage fields and evaluates them as zero-valued preview inputs, while keeping server-side expression and billing validation authoritative.
- Preserved: actual billing, task usage settlement, unsupported-field validation on the server, and token estimator behavior.
- Validation: `bun run build` passed. Frontend typecheck remains blocked by existing unrelated repository errors and missing test dependencies; `git diff --check` passed.
- Commit and push: committed in `dd55501fb` (`feat: configure public API CORS policy`) and pushed to `origin/main` on 2026-11-09.

## 2026-11-08 - Fix Seedream billing build errors

- Local reason: the GHCR build reported an undefined `gjson.Array` symbol and a duplicate `cloneAnyMap` declaration in the Seedream billing helper.
- Changed: switched array detection to `gjson.Result.IsArray()` and reused the existing helper implementation from `billing_expr_request.go`.
- Preserved: Seedream usage estimation, response settlement, and all other billing behavior.
- Validation: `git diff --check` and source inspection; Go tests/build remain unavailable locally because the Go toolchain is not installed.
- Commit and push: pending.

## 2026-11-08 - Allow compatible ordinary and task usage expressions to share pricing

- Local reason: an OpenAI-compatible channel and a task plugin can expose the same model and the same response usage facts, so requiring duplicate plugin pricing created unnecessary configuration while unrelated token pricing must remain isolated.
- Changed: ordinary `u(...)` expressions now inherit to a shared task endpoint only when every plugin candidate without a plugin-specific override declares the referenced fields with matching types and units; incompatible candidates still require `plugin::model` pricing. Applied the same compatibility result to task validation and pricing snapshots, including the single-plugin ordinary/task case, while preserving existing plugin override precedence.
- Preserved: ordinary token expressions, fixed pricing, task-plugin-specific overrides, provider routing, and all existing billing/pre-consume/settlement paths keep their previous behavior. No model plaza display or price fallback behavior was changed.
- Validation: `git diff --check` and source inspection; Go tests and `gofmt` are unavailable because the Go toolchain is not installed in the environment.
- Commit and push: not committed or pushed.

## 2026-11-08 - Isolate ordinary response-usage billing from task plugins

- Local reason: OpenAI-compatible Seedream 5.0 channels return image usage facts (`input_images`, `generated_images`, and output pixel sizes), while native VolcEngine channels and the Doubao task plugin already have their own billing contracts.
- Changed: recognized synchronous OpenAI Seedream image requests may use the model's ordinary expression with validated `u(...)` fields. The request path estimates output tiers and references, then settles from bounded upstream usage and pixel-size facts. A separate `response_usage_billing` snapshot flag converts these direct usage prices to quota without changing task-plugin conversion. Shared endpoints with incompatible usage schemas require an explicit plugin pricing override instead of silently inheriting ordinary pricing.
- Preserved: task-plugin expressions, native VolcEngine/Ark billing, ordinary models without a response-usage profile, retries, and existing token/ratio pricing remain on their original paths. Async ordinary requests using a response-usage expression are rejected before submission because their response usage is unavailable to the synchronous settlement path. Invalid or missing output usage retains the reservation estimate, and request payloads are excluded from stored billing context.
- Validation: added unit coverage for direct response-usage quota conversion, Seedream model/channel scoping, estimated and actual image facts, malformed usage fallback, and cross-channel billing-state restoration. `git diff --check` passed. Go tests and `gofmt` could not run because the Go toolchain is not installed in this environment.
- Commit and push: not committed or pushed.

## 2026-11-07 - Document active model-plaza component ownership

- Local reason: a prior pricing-card fix changed the legacy card component while the reported page used the default catalog card, so the visible model-plaza behavior did not change.
- Changed: added a frontend architecture rule to `AGENTS.md` requiring route/component tracing before UI edits and documenting the default model-plaza `CatalogModelCard` versus the separate classic card path.
- Preserved: existing frontend behavior and all protected project identity information.
- Validation: reviewed the active route and component references with `rg`; no runtime code changed.
- Source commit and push status: `765c7ce76` (`docs: document active model plaza component`); pushed successfully to `origin/main`.

## 2026-11-07 - Show configured reference media pricing on active model cards

- Local reason: the active model plaza uses `features/pricing/index.tsx`; earlier reference-media card work only covered the legacy card, so configured H3 input prices still appeared as `输入：-`.
- Changed: the active catalog card now renders configured reference image and reference video prices separately from generated video output, including localized `张`/`秒` units and free image quantities. Video duration detection now prefers the output duration field when a schema also contains an input-video duration field, and the H3 task schema declares image count as `张`.
- Preserved: billing expressions, usage extraction, pre-consumption, settlement, unconfigured input display, model details, and unrelated model cards remain unchanged. When no input-media price is configured, the card still shows `输入：-`.
- Validation: targeted dynamic pricing and task-plugin tests passed (20 tests); the Rsbuild production build passed; Oxfmt, `node --check plugins/tasks/hailuo/plugin.js`, and `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Source commit and push status: `40a6c927b` (`fix: show task input pricing on catalog cards`); pushed successfully to `origin/main`.

## 2026-11-07 - Extend H3 task profiles and free-count pricing

- Local reason: MiniMax H3 variants need stable lowercase model names, independently configurable resolution capabilities, and usage pricing that can make an initial number of reference images free.
- Changed: added lowercase H3 model aliases with per-model resolution profiles and case-insensitive legacy matching; extended the task pricing editor and expression parser with count-based free quantities encoded as `max(u("field") - N, 0) * price`; propagated those quantities through previews, task pricing details, catalog cards, and localized input summaries for reference images and videos.
- Preserved: existing Hailuo submission, upstream usage extraction, pre-consumption and settlement continue using the upstream actual usage values; token/second pricing and existing task expressions remain compatible, and the plugin map can narrow a model's supported resolutions independently.
- Validation: H3 plugin passed `node --check`; targeted frontend task-plugin and dynamic-price tests passed (7 and 11 tests); `git diff --check` passed. Full frontend typecheck remains blocked by existing unrelated repository errors and missing test dependencies; Go tests could not run because Go is not installed.
- Commit and push: included in `0bcfc0f77` (`feat: extend image task usage billing`); pushed to `origin/main` on 2026-11-07.

## 2026-11-07 - Add Seedream 5.0 Pro free reference-image metadata

- Local reason: Seedream 5.0 Pro returns `usage.input_images` and includes the first reference image at no charge.
- Changed: the Doubao task plugin marks one input image as a count-pricing editor default for `doubao-seedream-5.0-pro`; the generic task pricing UI carries that suggestion into the generated `max(u("input_images") - 1, 0) * price` expression and the model-card/detail display. Completion settlement now honors `usage.generated_images` even when `data` contains only a subset of output payloads, conservatively assigning unknown-size outputs to the higher pixel tier.
- Preserved: the expression remains the only billing source after saving, other Seedream models keep their existing input-image behavior, and output pricing still uses the actual `generated_images`/`data[].size` facts returned by upstream.
- Validation: plugin syntax and targeted frontend pricing tests pass; Go tests cannot run locally because Go is not installed. Commit and push: included in `0bcfc0f77` (`feat: extend image task usage billing`); pushed to `origin/main` on 2026-11-07.

## 2026-11-07 - Allow plugin free-quantity metadata in embedded validation

- Local reason: the GHCR plugin validation failed because `freeQuantity` was intentionally added to the Doubao usage schema but the embedded metadata decoder still rejected it as an unknown property.
- Changed: added an integer, count-field-only `freeQuantity` metadata property with a 0–128 bound to the plugin usage schema decoder and validation.
- Preserved: free quantity remains editor metadata only; saved billing expressions remain the source of truth, and all existing plugin usage fields keep their validation rules.
- Validation: Doubao plugin syntax and frontend pricing tests pass; the local Go toolchain is unavailable, so the container plugin check could not run locally. Commit and push: included in `d6a88a1b6` (`fix: accept task free quantity metadata`); pushed to `origin/main` on 2026-11-07.

## 2026-11-07 - Remove duplicate case-insensitive H3 profile model declaration

- Local reason: the GHCR plugin validation rejected the Hailuo usage profile because `minimax-h3` and `MiniMax-H3` were declared together even though model profile matching is already case-insensitive.
- Changed: kept only the canonical lowercase H3 model in the profile; legacy `MiniMax-H3` requests continue to resolve to it through case-insensitive lookup.
- Preserved: H3 model aliases, resolution profiles, billing facts, and all non-H3 Hailuo profiles.
- Validation: plugin syntax and targeted frontend pricing tests pass; Go/container plugin checks are unavailable locally. Commit and push: included in `4fbccbb3b` (`fix: remove duplicate H3 profile alias`); pushed to `origin/main` on 2026-11-07.

## 2026-11-07 - Hide unpriced task tiers from public details

- Local reason: task pricing details rendered every condition row, including resolutions with no configured price, as rows containing only dashes.
- Changed: public task pricing tables now include only tiers with a fixed price, unit price, or free quantity; unconfigured condition rows are omitted.
- Preserved: configured tiers, billing expressions, and the task pricing editor remain unchanged.
- Validation: targeted frontend pricing tests and Oxfmt passed; `git diff --check` passed. Commit and push: included in `c65e9c278` (`fix: show task input media pricing on cards`); pushed to `origin/main` on 2026-11-07.

## 2026-11-05 - Make quota subscription amounts editable as money and inherit subscription key groups

- Local reason: quota plans were edited with internal quota units, and subscription keys only supported token plans without preserving the plan's group scope.
- Changed: default subscription-plan editing converts quota units to the configured display currency for quota plans and converts the amount back on save; token plans remain raw token counts. Subscription keys can be created for either billing mode. A single allowed group is bound directly; multiple allowed groups are inherited as an automatic routing set; unrestricted plans keep the user's normal group access. Authentication and billing now carry the subscription group snapshot and pre-consume the exact subscription referenced by the key.
- Preserved: wallet and Web Tools billing behavior, existing token-plan model restrictions, unrestricted plans, and the user's uncommitted Sora resolution validation changes.
- Validation: targeted Oxfmt, locale JSON parsing, and diff checks passed. Targeted Oxlint reports only existing diagnostics in the touched UI files. Frontend typecheck is blocked by existing unrelated repository errors and missing test dependencies; Go tests were unavailable because the Go toolchain is not installed.
- Commit and push: pending.

## 2026-11-05 - Enter organization workspace from the top switcher

- Local reason: selecting a concrete organization in the top workspace switcher incorrectly opened the organization management page instead of the selected workspace.
- Changed: organization entries now preserve the selected organization and navigate directly to the dashboard workspace; the personal-space item also returns to the dashboard, while Manage organizations continues to open the organization selector/management page.
- Preserved: organization selector card behavior and organization management page flow.
- Validation: targeted Oxfmt and `git diff --check` passed; full frontend typecheck remains blocked by existing repository errors and missing test dependencies.
- Commit and push: pending.

## 2026-11-05 - Add reviewed product update newsletters

- Local reason: administrators need periodic, reviewable product update emails covering new models and manually maintained discounts, with recipient targeting and marketing opt-out support.
- Changed: added promotion, digest, and per-recipient delivery records; scheduled and manual draft generation; reviewer notification; admin APIs and settings UI for editing drafts, choosing audiences, approving sends, inspecting delivery outcomes, and retrying/resuming failed work. Delivery runs in system tasks and rechecks account status and marketing preference before each email. Marketing emails include signed unsubscribe links. The existing manual marketing email sender also respects opt-outs.
- Preserved: newsletter generation never sends automatically; only an administrator's explicit approval starts delivery. Promotions are informational and do not change pricing or billing, and no model price history is recorded. Existing unset marketing preferences continue to default to enabled.
- Validation: frontend production build, targeted Oxlint, Oxfmt, locale JSON parsing, and `git diff --check` passed. Full frontend typecheck remains blocked by existing unrelated type errors and missing test dependencies. Go tests and `gofmt` were unavailable because the Go toolchain is not installed.
- Commit and push: committed as `74ae51005` (`feat: expand subscriptions and marketing email workflows`) and pushed to `origin/main` on 2026-11-05.

## 2026-11-05 - Fix duplicate subscription group field blocking container build

- Local reason: the GHCR build failed in `go run ./cmd/check-task-plugins` because `RelayInfo` declared `SubscriptionAllowedGroups` twice.
- Changed: retained the subscription group snapshot field at its primary billing metadata location and removed the duplicate declaration.
- Preserved: subscription group filtering, billing, logging, and all unrelated local changes.
- Validation: source inspection and `git diff --check` passed; the local Go toolchain is unavailable, so the Go compiler and plugin check could not run locally.
- Commit and push: committed as `f0b1965e2` (`fix: remove duplicate subscription group field`) and pushed to `origin/main` on 2026-11-05.

## 2026-11-05 - Fix subscription query variable redeclaration blocking container build

- Local reason: the next GHCR build reached the main binary compile and failed because the idempotency lookup and subscription selection declared `query` twice in the same transaction closure.
- Changed: renamed the idempotency lookup variable to `existingQuery`; query conditions and subscription selection behavior are unchanged.
- Preserved: subscription pre-consume selection, request idempotency, group restrictions, and all unrelated changes.
- Validation: source inspection and `git diff --check` passed; the local Go toolchain is unavailable, so the Go compiler and tests could not run locally.
- Commit and push: committed as `9be6bd63e` (`fix: avoid subscription query redeclaration`) and pushed to `origin/main` on 2026-11-05.

## 2026-11-04 - Route Doubao Seedream through the unified Images API

- Local reason: Seedream requests sent to `/v1/images/generations` bypassed the Doubao task plugin because it did not claim the `openai_image` protocol, so the image-specific usage facts were absent and the configured tiered expression charged zero.
- Changed: registered Doubao Seedream models for the shared `openai_image` host protocol and added OpenAI Images request decoding/rendering that reuses the existing Ark request conversion, pixel-tier pre-consume, and actual output-size settlement.
- Preserved: the existing native Doubao image route, Responses API behavior, OpenAI-compatible channels not claimed by plugins, and existing Seedream model aliases and pricing expressions.
- Validation: added regression coverage for unified endpoint decode, submit-time 2K billing facts, and completion settlement across actual 1K/2K outputs. `bun --check` and `git diff --check` passed; Go test execution is pending local toolchain availability.
- Commit and push: included in `3b986df67` (`fix: bill Doubao images through unified endpoint`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Record Alibaba image task performance and elapsed time

- Local reason: successful synchronous Alibaba Qwen image generations bypass the background task poller's performance sampler, and task consumption logs left `use_time` at its zero default.
- Changed: synchronous terminal task results in the OpenAI Images task bridge now use the relay request timer for performance samples; task consumption logs store elapsed whole seconds from relay start, clamped at zero for invalid timestamps.
- Preserved: asynchronous tasks continue to be sampled by the existing terminal polling path, billing and task response payloads are unchanged, and ordinary request log timing behavior is unchanged.
- Validation: added a task billing regression test for elapsed log time; `git diff --check` passed. Go tests and gofmt could not run because the Go toolchain is unavailable locally.
- Commit and push: included in `8cdad1ae1` (`fix: improve task image and video pricing display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Show localized units in model pricing details

- Local reason: model detail pricing rendered every count-based task usage price with the generic “Count” label, even when the plugin schema supplied a localized unit such as “张”.
- Changed: model detail pricing now uses each task usage field's localized `unitLabel` for count-based units, matching the admin pricing configuration and plugin metadata.
- Preserved: token and duration units, fallback labels for schemas without `unitLabel`, price calculations, and billing expressions are unchanged.
- Validation: added focused frontend coverage for localized image count units; targeted Bun tests passed, Oxlint passed after refactoring unit selection, and `git diff --check` passed.
- Commit and push: included in `8cdad1ae1` (`fix: improve task image and video pricing display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Correct image pricing summary on model cards

- Local reason: external model cards summarized image task prices as generic input/output prices, used a single output rate instead of the configured tier range, and rendered the raw `count` unit.
- Changed: image task cards identify Seedream (`input_images` / `images_*`) and Qwen Image 3 (`input_image_count` / `image_count`) usage fields, show input image pricing separately from the output range, and render the plugin-provided localized image unit.
- Preserved: token pricing summaries, non-image task summaries, model detail pricing tables, and billing behavior remain unchanged.
- Validation: added pricing entry coverage for Seedream and Qwen Image 3 input/output image fields and preserved unit metadata; targeted Bun tests and Oxlint passed, and `git diff --check` passed.
- Commit and push: included in `8cdad1ae1` (`fix: improve task image and video pricing display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Display resolution-tiered video prices as output rates

- Local reason: resolution-tiered task video models showed the same per-second amount as both input and output and exposed the raw unit name `second` on marketplace cards.
- Changed: task models with per-second usage and output resolution/FPS tiers now show no input price, combine the configured rates into the output price range, and localize the unit label. Detection uses schema units and localized dimension metadata rather than fixed usage field names.
- Preserved: image task summaries, token summaries, non-video task summaries, and billing calculations are unchanged.
- Validation: added coverage for resolution-based video rates and a plugin schema whose duration field is named `input_video_duration`; targeted Bun tests, Oxlint and formatting checks passed, and `git diff --check` passed.
- Commit and push: included in `8cdad1ae1` (`fix: improve task image and video pricing display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Hide task plugin names from model pricing details

- Local reason: model detail pricing headings exposed the internal task plugin name (for example, “Doubao 任务定价”) to end users.
- Changed: plugin-backed pricing sections now use the neutral localized “Task pricing” title while retaining the pricing rows and plugin-specific billing metadata internally.
- Preserved: pricing calculations, provider selection, model cards, and admin configuration labels remain unchanged.
- Validation: `git diff --check` passed. Targeted frontend tests were not added because this is a static title change; frontend test execution remains covered by the existing pricing tests.
- Commit and push: included in `8cdad1ae1` (`fix: improve task image and video pricing display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Apply task price summaries to the active model catalog

- Local reason: the active Model Square renders `CatalogModelCard` from `pricing/index.tsx`; the earlier image/video summary logic was only added to the separate legacy `ModelCard`, so catalog cards kept showing generic duplicated input/output prices and raw units.
- Changed: the active catalog `usePriceRows` now uses a tested task-price summary helper to display localized image input labels and per-image output ranges, and video output ranges with no input price and localized seconds.
- Preserved: token pricing, request pricing, filters, model details and billing behavior remain unchanged.
- Validation: all 9 tests in `bun test src/features/pricing/lib/dynamic-price.test.ts` passed. The Rsbuild production build passed, formatting and `git diff --check` passed, and Oxlint passed for the new helper and its test. Whole-repository typecheck remains blocked by existing diagnostics in unrelated modules; the filtered output showed no diagnostics in the changed pricing files.
- Commit and push: included in `5f49c0999` (`fix: wire task pricing into catalog cards`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Display output-only image tier prices on catalog cards

- Local reason: image task models that configure output image prices without a separately billed input-image field fell back to generic pricing and repeated the output unit price as both input and output.
- Changed: catalog image pricing now recognizes output image tiers independently, shows `-` for the unpriced input side, and displays the output rate using the configured image unit label.
- Preserved: models that separately bill input images retain their input price and output tier range; video, token, and billing calculations are unchanged.
- Validation: all 10 tests in `bun test src/features/pricing/lib/dynamic-price.test.ts` passed; targeted Oxlint and `git diff --check` passed. Oxfmt was run on the changed test file and its check passed afterward.
- Commit and push: included in `a69639dea` (`fix: show Wan3 reference video pricing`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Show Wan 3.0 reference video pricing on catalog cards and details

- Local reason: Wan 3.0 charges the combined reference-video input and generated-video durations, but its shared per-second rate was shown as output-only in the catalog and as one generic column in model details.
- Changed: added a validated, display-only `pricingDisplay` usage-schema marker for Wan 3.0 and Wan 3.0 Prime. Catalog cards now show the configured per-second range under both reference input and generated output with an explicit combined-duration note; model details show the same rate in separate reference-input and generated-output columns for each configured resolution.
- Preserved: the billing expression, pre-consumption, usage facts, and settlement still use the existing combined `seconds` field and do not change charges. Other Alibaba video models retain their existing display. Also includes the prior output-only image tier card fix.
- Validation: 17 targeted frontend tests passed, Rsbuild production build passed, all locale JSON files parsed, targeted Oxlint/Oxfmt and `git diff --check` passed. Go tests could not run because the Go toolchain is not installed in this environment; full Oxlint on the catalog page reports pre-existing diagnostics outside the changed lines.
- Commit and push: included in `a69639dea` (`fix: show Wan3 reference video pricing`); pushed to `origin/main` on 2026-11-04.

## 2026-11-04 - Refine catalog task price labels

- Local reason: the catalog repeated Wan 3.0's combined-duration billing note even though the model details already explain it, and equal image prices appeared as a redundant range such as `¥0.12–¥0.12`.
- Changed: removed the combined-duration note from catalog cards while keeping it in model details; identical price-range endpoints now collapse to one unit price.
- Preserved: Wan 3.0 input/output labels and rates remain on the card, and all billing calculations and detail-page pricing explanations are unchanged.
- Validation: all 11 tests in `bun test src/features/pricing/lib/dynamic-price.test.ts` passed; Rsbuild production build, targeted Oxlint/Oxfmt, and `git diff --check` passed.
- Commit and push: pending.

## 2026-11-04 - Validate configured Sora video resolutions

- Local reason: configured Sora per-second prices must not silently accept a resolution the administrator did not price, including custom provider-supported dimensions such as `1080x720`.
- Changed: Sora parameter pricing now rejects explicit unconfigured resolutions with HTTP 400. Custom dimensions are accepted when configured as an exact tier; a single-tier default remains available only when the request omits a resolution.
- Preserved: validation only runs for Sora-channel models with enabled Sora parameter pricing; existing standard size aliases, upstream request bodies, and other video models remain unchanged.
- Validation: added regression coverage for configured custom dimensions and rejection of unconfigured dimensions. `gofmt` and Go test execution were unavailable because Go is not installed; `git diff --check` passed.
- Commit/push: not committed or pushed.

## 2026-11-03 - Return provider video URL alongside gateway proxy

- Local reason: clients using `/v1/videos/{id}` need the upstream result URL in the response metadata as well as the gateway's content proxy URL.
- Changed: successful OpenAI video task queries now set `metadata.url` to the upstream result URL when available and add `metadata.proxy_url` for the gateway `/content` endpoint. URL resolution prefers the persisted task result, then renderer metadata, then known URL fields in the stored upstream task response. Added relay tests for the paired URLs and persisted-result precedence.
- Preserved: the proxy endpoint and its credentialed streaming behavior remain available; when no upstream URL can be resolved, the existing metadata URL is retained. Task logs and billing data are unchanged.
- Validation: `git diff --check` passed. Targeted Go tests could not run because Go is not installed or available on PATH in this environment.
- Source commit: `2cd997466` (`feat: expose upstream video result URL`); pushed successfully to `origin/main`.

## 2026-11-03 - Hide mapped upstream model names in user task logs

- Local reason: ordinary users could see a mapped provider model name in the raw task response shown by task-log details, even though the task model field itself displayed the requested alias.
- Changed: the user task-log projection now recursively replaces provider model values and failure-reason references with the requested model alias, and removes explicit upstream-model fields while preserving task usage and other response data. JSON numbers are preserved as raw values. Added controller regression coverage for nested model fields, error text, preserved usage, stored-data immutability, and the unchanged admin projection.
- Preserved: administrators retain original provider diagnostics; `/v1/videos/{id}` continues to return the gateway content URL, which fetches the video through the gateway and avoids exposing expiring signed provider URLs.
- Validation: `git diff --check` passed. Targeted Go regression tests and `gofmt` could not run because neither Go nor `gofmt` is installed or available on PATH in this environment.
- Source commit: `7da8dedf1` (`fix: hide mapped models from user task logs`); pushed successfully to `origin/main`.

## 2026-11-03 - Exclude asynchronous failures without HTTP status codes from performance metrics

- Local reason: video and other asynchronous providers can return terminal failures without an HTTP status code; operators need an opt-in way to keep these provider validation failures out of model success-rate metrics.
- Changed: added `perf_metrics_setting.exclude_task_failures_without_status_code`, defaulting to false. When enabled, only status-less asynchronous task failures are excluded; failures with an explicit HTTP status still follow the existing excluded-status-code rules. Added the administrator switch and translations in the Monitoring & Alerts settings.
- Preserved: task logs, refunds, billing, synchronous relay metrics, and failures with explicit HTTP statuses are unchanged.
- Validation: added focused Go regression coverage for default behavior, opt-in exclusion, explicit included statuses, and existing excluded statuses. Targeted Oxlint and Oxfmt, locale JSON parsing, and `git diff --check` passed. Go tooling was unavailable locally, so the Go test and gofmt could not run.
- Commit and push: included in `e94c2ce62` (`feat: refine organization workspace navigation and AstraFlow tasks`); pushed successfully to `origin/main` on 2026-11-03.

## 2026-11-03 - Rename MediaKit task plugin to AstraFlow and expose upstream task routes

- Local reason: AstraFlow uses shared native asynchronous task paths for all models and clients must call the platform-compatible paths directly.
- Changed: renamed the embedded plugin directory/key to `astraflow`, changed its display name, and exposed `POST /v1/tasks/submit` plus `GET /v1/tasks/status?task_id=...` before the generic `/v1/tasks/:key` routes are registered. Added the generic `taskIdQuery` route declaration so task plugins can read query-string task IDs; existing path-parameter query routes remain unchanged.
- Preserved: the upstream request and status URLs, ten-second pre-consume, actual-duration settlement, model-specific usage schema, and OpenAI protocol routes.
- Validation: Bun plugin checks and `git diff --check` remain the available local checks; Go tests remain unavailable because the Go toolchain is not installed.
- Commit and push: included in `e94c2ce62` (`feat: refine organization workspace navigation and AstraFlow tasks`); pushed successfully to `origin/main` on 2026-11-03.

## 2026-11-03 - Add AstraFlow video enhancement task plugin

- Local reason: add an AstraFlow task plugin for the video enhancement API (`POST /v1/tasks/submit` and `GET /v1/tasks/status?task_id=...`).
- Changed: renamed the embedded plugin to `astraflow` and exposed the same unprefixed native paths as the upstream platform, allowing future AstraFlow models to share these routes. The plugin keeps bearer authentication, remote video artifact proxying, and usage facts for `seconds`, `resolution`, and `fps`. Resolution tiers are `720p`, `1080p`, `2k`, `4k`, `6k`, and `8k`; FPS tiers are `30`, `60`, and `120`. The admin pricing matrix has 18 resolution/FPS combinations with `seconds` as its only billable quantity and a per-second price. The plugin pre-consumes ten seconds, then reconciles the charge to the actual upstream duration after completion; the client request remains in the upstream-native shape. Completion usage can also update returned resolution/FPS when present.
- Preserved: upstream request shape (`model`, `input.video_url`, `parameters.resolution`, `parameters.fps`), provider URLs, and existing task plugin billing/settlement behavior. Prices remain administrator-configured through task billing expressions; no hard-coded currency rates were added.
- Validation: added focused plugin registration, request forwarding, status parsing, completion usage, and artifact URL regression coverage. Bun checks confirmed 10-second pre-consume, preservation of the native request body, actual-duration completion facts, and FPS rejection outside 30/60/120; `git diff --check` passed. Go tests could not run because the Go toolchain is unavailable.
- Commit and push: local changes are intentionally uncommitted and unpushed at the user's request.

## 2026-11-03 - Separate personal and organization workspace navigation

- Local reason: organization members should choose a workspace before entering its dashboard, and organization navigation should not expose personal-only pages.
- Changed: the organization entry now acts as a personal workspace selector without auto-opening the first organization; creation and invitation acceptance remain on the personal selector, while the create form is hidden after entering an organization. When an organization is active, the personal sidebar group becomes an Organization group and hides Friends Hub, Member Tiers, Support Tickets, and Profile. Added the localized Organization label across all frontend locales.
- Preserved: multi-organization membership, invitation acceptance, header workspace switching, organization APIs, and existing organization detail tabs remain unchanged.
- Validation: targeted Oxlint and Oxfmt passed for the changed frontend files, all seven locale files parse successfully, and `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable.
- Commit and push: included in `e94c2ce62` (`feat: refine organization workspace navigation and AstraFlow tasks`); pushed successfully to `origin/main` on 2026-11-03.

## 2026-11-03 - Accept numeric enum selectors in native task requests

- Local reason: AstraFlow's native request requires `parameters.fps` as a JSON number, while its billing usage schema stores FPS enum values as strings; request validation incorrectly rejected valid `fps: 30` payloads with `plugin usage enum must be a string`.
- Changed: request-side plugin usage validation now compares finite numeric enum selectors using their canonical string form. Completion usage validation remains string-only, and enum membership is still enforced.
- Preserved: upstream-native request bodies, plugin pricing facts, settlement behavior, and strict completion usage validation for all task plugins.
- Validation: added focused Go regression coverage for numeric request enum selectors, rejected enum values, and strict completion facts. `git diff --check` passed; Go tests and gofmt could not run because the Go toolchain is unavailable locally.
- Commit and push: included in `a7192f777` (`feat: improve organization selector and task validation`); pushed successfully to `origin/main` on 2026-11-03. The status correction is recorded in `a81b20c59`.

## 2026-11-03 - Add friendly Seedream 5.0 model aliases

- Local reason: expose stable customer-facing Seedream 5.0 Pro and Flash model names without dated snapshot suffixes while retaining the official Ark snapshot IDs upstream.
- Changed: added `doubao-seedream-5.0-pro` and `doubao-seedream-5.0-flash` to the Doubao plugin with their matching capability and usage profiles. Image request construction resolves them to `doubao-seedream-5-0-pro-260628` and `doubao-seedream-5-0-flash-260915` respectively; existing dated names remain supported.
- Preserved: provider request format, channel model mapping behavior, image capability validation, and existing billing expressions for the dated models.
- Validation: `bun --check plugins/tasks/doubao/plugin.js` and `git diff --check` passed. Added plugin regression coverage for alias profile registration and upstream model rewriting; Go tests could not run because the Go toolchain is unavailable locally.
- Commit and push: included in `ebf88d5b8` (`feat: add friendly Seedream 5.0 aliases`); pushed successfully to `origin/main` on 2026-11-03.

## 2026-11-03 - Add searchable organization card selector

- Local reason: the personal organization selector needed a clearer overview for users who belong to multiple organizations.
- Changed: added breadcrumb context, a top-right organization creation dialog, client-side organization-name search, responsive organization cards showing the icon, name, active member count, and creation time, plus an explicit no-match state. The organization list response now includes the active member count without adding a database column.
- Preserved: pending invitations remain in the personal selector, card selection still enters the existing organization workspace, and all organization workspace tabs and controls remain unchanged.
- Validation: pending targeted Oxlint/Oxfmt, locale JSON parsing, and frontend checks; Go tests remain unavailable locally because the Go toolchain is not installed.
- Commit and push: included in `a7192f777` (`feat: improve organization selector and task validation`); pushed successfully to `origin/main` on 2026-11-03. The status correction is recorded in `a81b20c59`.

## 2026-11-02 - Keep Seedance automatic duration out of billing validation

- Local reason: native Seedance `duration: -1` was accepted by the Doubao decoder and retained for the provider, but recursive host usage validation also inspected its internal request copy and rejected it as a negative billing quantity before submission.
- Changed: only for the Doubao plugin, the usage-validation copy omits `duration: -1` when it is paired with the plugin's internal original native request. The original request remains unchanged and is still forwarded with `duration: -1`; the existing positive fallback estimate and completion usage settlement remain in effect.
- Preserved: rejection of negative/zero duration values other than the exact native sentinel, negative `seconds`, all other plugin validation, and unrelated in-progress work.
- Validation: added host regressions for the exact native sentinel, immutability of the forwarded request, invalid durations, negative seconds, and non-Doubao plugins. Changed Go files passed `gofmt`, the Doubao plugin passed `node --check`, and `git diff --check` passed. Go tests cannot run locally because Go 1.25.0 is below the repository's Go 1.26.10 requirement; no toolchain or Docker image was installed.
- Source commit and push: `59d06604f` (`feat: sync Alibaba task plugin and model pricing`) pushed successfully to `origin/main`; this commit includes the Seedance automatic-duration validation fix, Alibaba protocol backport, model-specific pricing editor, and their regression tests.

## 2026-11-02 - Fix organization Midjourney build import

- Local reason: GitHub image compilation failed with `controller/midjourney.go:311:46: undefined: constant` after the organization workspace changes.
- Changed: import the existing `constant` package used to scope the current user's Midjourney task list to the selected organization.
- Preserved: personal/organization task isolation, task authorization, billing, existing routes, and protected project identity.
- Validation: formatted the handler and passed `git diff --check`; Go parser object-resolution checks across 779 production Go files found no unresolved selector bases or unused imports after the fix. Full local Go compilation remains unavailable because Go 1.25.0 is below the required Go 1.26.10; GitHub image build must confirm compilation. No local Docker build or toolchain installation.
- Source commit and push: `6f492ad6d` (`fix: import organization context constant in Midjourney controller`) pushed successfully to `origin/main`; this follow-up records the confirmed push. Image compilation/publication remains subject to GitHub Actions.

## 2026-11-02 - Fix per-model task pricing fields and backport compatible Alibaba updates

- Local reason: the model pricing editor ignored `usageProfiles` from task plugin options and used the global image/video schema, generating `u("image_count") * 0` for Wan3, which the backend correctly rejected.
- Integrated local fix: `web/default/src/features/channels/api.ts` now types the existing per-model metadata; `features/pricing/lib/task-plugin-usage.ts` resolves a replacement model schema with case-insensitive matching and default fallback, matching the backend. `model-pricing-sheet.tsx` uses that schema for both model and plugin pricing editors. Added five regression cases, including preserving video prices while reediting an old zero image term. Corrected the touched API response message type and existing sheet lint errors (conditional rendering and stable Sora draft row IDs, which are stripped during serialization).
- Upstream reviewed: Alibaba plugin commit `c59f6fd553921702cb47dacadc9731fa01548e96` (2026-10-30), official version 1.5.0. Integrated into `plugins/tasks/alibaba/plugin.js`: OpenAI Images JSON/multipart protocol, file references, URL/Base64 output, and Wan3 21:9. The compatible local backport is version 1.4.1; this is not a full upgrade to official 1.5.0. Added `plugins/alibaba_image_protocol_test.go` and corrected the existing Responses test to inspect the Wan3 model profile.
- Already present: model-specific usage profiles, image count bounds, explicit zero/false preservation, and Wan3 combined input/output billable seconds. Both local and latest upstream expose only `seconds` and `resolution` for Wan3; separate input/output duration pricing is not implemented by this change.
- Deferred: official 1.5.0 native route/status wrapping/stream forwarding/request-header changes and `duration-auto@1` depend on host upgrades absent here. Intentionally skipped: blindly replacing the plugin with a version the current host cannot register, and changing existing billing semantics or saved prices.
- Preserved: existing host capability declarations, `/ali` native routes, JSON/SSE settlement, image-model pricing, legacy default-schema fallback, protected project identity, and all unrelated organization workspace changes.
- Validation: five Bun regression tests passed; targeted Oxlint passed (one existing harmless spread warning); targeted Oxfmt and `git diff --check` passed. `node --check` and a Node plugin smoke run passed for JSON/multipart/fileRef, explicit zero/false, count bounds, URL/Base64 rendering, nested task data, Wan3 21:9 and input/output duration summation. Full frontend typecheck remains blocked by 34 existing errors outside this change; no errors in the changed files. Go tests were added but not executed because Go is unavailable on this session's PATH; no toolchain was installed. No live provider call or deployment performed.
- Local commit and push status: included in `59d06604f` (`feat: sync Alibaba task plugin and model pricing`) and pushed successfully to `origin/main`.

## 2026-11-02 - Add first-version organization workspaces

- Local reason: add the agreed first version of personal and organization workspaces for team-funded API usage.
- Changed: added organization, membership, invitation, monthly member usage, wallet transaction, ownership transfer, organization API key, and organization-scoped usage-log models and APIs; organization keys carry organization context through authentication, shared-wallet pre-consume/settlement/refund, synchronous and asynchronous task billing, performance/log/usage accounting, and token-cache invalidation. Added database-compatible quota reservation with monthly limits; default-frontend organization management and workspace switching; scoped keys, usage logs, tasks, dashboard, wallet, and model suggestions; organization key ownership/lifecycle details; user/workspace/role cache isolation; and localized UI strings.
- Expanded scope: added the OrganizationEnabled switch under System Settings → Operations → System Behavior, persisted organization ownership on online payment orders for all five existing providers, organization wallet ledger and atomic personal-to-organization transfers, and business email notifications with durable invitation-expiry reminders in the existing scheduler. Existing paid orders and submitted tasks keep their original wallet even after membership changes or feature disablement. Added operator/user guidance in `docs/organization-workspaces.md`.
- Integration review: organization billing totals require an active manager; CORS includes the workspace header and PATCH; ClickHouse new/old log tables receive the organization field with a zero default for historical personal logs. Playground retains personal billing and shows its funding destination when an organization is selected; its personal model/group lookup explicitly bypasses the workspace header.
- Preserved: personal keys, personal balances, subscriptions, existing model/channel pricing, personal usage and logs, protected project identity, and existing non-organization routes. Ordinary organization members only see their own keys, usage, and masked organization financial data; owner/admin operations remain role-gated.
- Validation: `bun run build` passed in `web/default`; targeted frontend lint, locale JSON parsing, Go formatting, and `git diff --check` passed. Added behavior/regression cases for permissions, workspace separation, member budget periods, task settlement/refunds, transfer rollback, provider callbacks/idempotency, payment identity, and notification/reminder delivery. Backend tests could not run because the repository requires Go 1.26.10 and this machine has Go 1.25.0; no toolchain was downloaded. Frontend full typechecking also has existing unrelated errors. No real checkout, email delivery, multi-database runtime validation, or local Docker build was performed; static review is not a substitute for those checks. Final settlement can create organization debt when actual usage exceeds reservation; subsequent paid requests require sufficient balance.
- Source commit and push: backend `16dcd44e5` (`feat: add organization workspaces and shared billing`) and frontend `70ff4f412` (`feat: add organization workspace management UI`) pushed successfully to `origin/main`; this documentation follow-up records the confirmed push. GitHub Actions handles the image build and publishing; no production deployment is asserted here.

## 2026-11-02 - Accept Seedance native automatic duration

- Local reason: Seedance's native `/api/v3/contents/generations/tasks` contract uses `duration: -1` to request an automatically selected duration, but the Doubao plugin rejected every non-positive value.
- Changed: the native duration validator accepts exactly `-1` for `duration`; the original provider body preserves that sentinel, while the internal billing request omits it so it cannot become a negative billing multiplier. Values below `-1`, zero, and values above 3600 remain rejected.
- Preserved: native provider fields are forwarded unchanged, normal positive duration validation remains in place, and billing falls back to a safe positive estimate until completion usage is available.
- Validation: added native plugin coverage for acceptance and upstream preservation of `-1`, positive billing estimation, and rejection of `-2`, `0`, and `3601`; `node --check` and `git diff --check` are run for this change. Go tests remain unavailable because the repository requires Go 1.26.10 while this machine has Go 1.25.0.
- Commit and push: pending.

## 2026-11-02 - Hide disabled real-name verification in profile

- Local reason: the profile always displayed a real-name verification tab even when the feature was disabled by the administrator.
- Changed: the profile settings card reads the existing identity-verification query and renders the tab and content only when its enabled flag is true; the remaining tabs use two equal columns and a hidden active identity tab falls back to account bindings. Pending or unsuccessful responses keep the entry hidden.
- Preserved: existing verification APIs, submission rules, administrator views, and the independent mandatory verification policy remain unchanged; earlier uncommitted encryption-secret changes are preserved.
- Validation: `git diff --check` passed. Targeted Oxlint reported only the pre-existing skeleton index-key violation; the same file passed with that single rule disabled. No full build or additional tests for this small visibility change.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-02 - Hide personal sidebar configuration for ordinary users

- Local reason: ordinary users should not see the personal sidebar configuration card in their profile.
- Changed: profile now shows the sidebar configuration card only for administrator roles with the existing sidebar settings permission; unknown roles keep the card hidden while the profile loads.
- Preserved: administrator permission restrictions, current sidebar visibility settings, and other profile cards; earlier uncommitted work remains intact.
- Validation: targeted Oxlint for `profile/index.tsx` and `git diff --check` passed; no full build for this small visibility change.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-02 - Hide profile Passkey card when disabled by administrator

- Local reason: the user requested hiding optional security cards when administrators have not enabled them.
- Changed: profile mounts the Passkey card only when the existing public `passkey_login` flag is true, hiding the card and avoiding its management requests when disabled or unknown.
- Preserved: Passkey authentication and existing credentials are unchanged. Two-factor enrollment is controlled separately by the switch described in the next entry.
- Validation: targeted Oxlint and `git diff --check` passed; no full build for this small visibility change.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-02 - Add administrator switch for two-factor enrollment

- Local reason: profile security cards should be hidden when the administrator has disabled that feature, and ordinary users previously had no way to toggle global 2FA enrollment availability.
- Changed: added `two_fa.enrollment_enabled` under Basic Authentication, defaulting to true for compatibility; the public status and per-user 2FA status expose the setting. Setup and enable endpoints reject new enrollment while disabled. The profile hides the 2FA card when enrollment is disabled and the user has no enabled 2FA, while users who already enabled it retain management and disable controls. Frontend labels are translated across supported locales.
- Preserved: existing 2FA credentials and authentication remain intact when enrollment is disabled; Passkey visibility continues to follow its existing admin switch.
- Validation: targeted Oxlint passed; `git diff --check` passed. Full frontend typecheck reports repository errors outside these changes and missing test dependencies. Added a regression test proving both setup and enable requests are rejected before any database access when enrollment is disabled; execution and Go formatting remain unavailable because the Go toolchain is not installed.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-02 - Fix authentication version writes blocked by GORM permissions

- Local reason: starting two-factor setup failed with `user authentication version update conflicted` because the explicit auth-version updater used the User schema whose `AuthVersion` field is create-only.
- Changed: transactional auth-version increments and upgrade initialization now write through the users table directly, avoiding the create-only schema guard while retaining the row lock, compare-and-swap predicate, transaction rollback, and Redis fence. This fixes the shared updater used by two-factor creation/deletion, Passkey changes, and other security operations.
- Preserved: legacy User Save/Updates cannot overwrite auth versions; existing security/session policies and pending feature changes remain intact.
- Validation: `git diff --check` passed. Added database contract coverage for 2FA creation/deletion, stale saves, rollback, and idempotent initialization to the existing SQLite/MySQL/PostgreSQL test harness. Tests could not run because Go is unavailable locally.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-02 - Add saved marketing email preference and administrator visibility

- Local reason: users need a default-on product-news and promotional-email preference, with its saved state visible to administrators for future campaigns.
- Changed: added `marketing_email_enabled` to the existing user-settings JSON and settings update API. An omitted value defaults to enabled, explicit false survives serialization, and clients omitting the field preserve the saved choice. Added the profile preference switch and a read-only enabled/disabled field in the administrator Edit User drawer, using freshly fetched user details. Added labels and descriptions in all seven frontend locales; no database migration is required.
- Preserved: no email sending, campaign integration, or administrator editing of this preference was added; account/security notifications and existing uncommitted work remain intact. Minor existing lint violations in the touched components were corrected without changing behavior.
- Validation: targeted Oxlint passed with one pre-existing parseInt style warning; frontend formatting, locale JSON parsing, and `git diff --check` passed. Full frontend typecheck still fails on existing unrelated errors and missing test dependencies; no errors were reported in the files changed for this preference. Go compilation/tests remain unavailable because the Go toolchain is not installed.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-11-01 - Add wallet invoice information visibility switch

- Local reason: the wallet invoice information card needs an administrator-controlled visibility setting.
- Changed: added `payment_setting.invoice_profile_enabled`, defaulting to `true`, to the billing settings; exposed it through public status; and made the wallet page skip both the invoice profile request and card rendering when disabled.
- Preserved: saved invoice profiles, payment invoice snapshots, and invoice APIs remain available; existing installations keep the card visible by default.
- Validation: `git diff --check` and `bun run build` in `web/default` passed. Go tests were not run because Go is unavailable in this environment.
- Commit and push: included in `b4b9f07df` (`fix: simplify catalog task price display`); pushed to `origin/main` on 2026-11-04.

## 2026-11-01 - Fix public sidebar visibility and relocate documentation link

- Local reason: ordinary users did not receive the administrator sidebar module configuration, and the top-navigation documentation URL was exposed under billing quota settings.
- Changed: included `SidebarModulesAdmin` in the public status payload, guarded the member tiers route with the existing sidebar module setting, and moved the documentation URL editor to Site Settings → System Information while preserving the existing `general_setting.docs_link` option. After the initial Header navigation placement caused the settings page to fail for the operator, the field was removed from that form and placed in the simpler System Information form.
- Preserved: the existing navigation configuration format, documentation URL option, administrator sidebar editor, and all other routes remain unchanged.
- Validation: `git diff --check` and `bun run build` in `web/default` passed. Go tests were not run because Go is unavailable in this environment.
- Commit and push: pending.

## 2026-11-01 - Prevent SEO fallback content flash on the interactive site

- Local reason: the server-rendered SEO fallback was inserted as visible body content and appeared before the deferred frontend bundle initialized.
- Changed: wrapped public and not-found fallback pages in standard `<noscript>` blocks so JavaScript-enabled users do not see raw SEO text during startup, while users without JavaScript retain readable fallback content.
- Preserved: page metadata, crawlable fallback copy, route-specific public content, and the frontend fallback cleanup behavior.
- Validation: `git diff --check` passed. Go tests were not run because Go is unavailable in this environment.
- Commit and push: pending.

## 2026-11-01 - Forward JSON requests through the upload endpoint

- Local reason: Seedance asset-upload providers can accept JSON references such as a remote asset URL, while `/v1/upload` previously accepted multipart requests only.
- Changed: accept `application/json` on `POST /v1/upload`; extract the top-level `model` only for channel selection, then replay the original stored request bytes to the upstream unchanged. Existing multipart streaming remains supported.
- Preserved: upstream path, authentication, fixed per-request billing, response passthrough, request-size limits, and the no-persistence behavior.
- Validation: added middleware coverage for model extraction and byte-for-byte request replay, plus controller coverage for upstream JSON forwarding. `git diff --check` passed; Go tests could not run because Go/gofmt are unavailable in this environment.
- Commit and push: pending.

## 2026-11-01 - Document the tentative real-name verification plan

- Local reason: the project needs a reviewed design before implementing optional two-factor identity verification and the separate policy that can require verification before API key creation.
- Changed: added `docs/real-name-verification-plan.md` covering the Alibaba Cloud AppCode integration, result/error handling, encrypted storage, administrator access, user/admin APIs, independent enforcement switch, key-creation paths, privacy controls, compatibility, and validation plan.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred pending confirmation.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Switch the tentative real-name provider to POST verification

- Local reason: the proposed Alibaba Cloud Market provider uses a POST form request and returns `error_code` plus `result.isok`, avoiding identity data in an upstream GET query string.
- Changed: updated `docs/real-name-verification-plan.md` to use `zidv2.market.alicloudapi.com/idcheck/Post`, `cardNo`/`realName`, AppCode authentication, the `error_code=0` and `result.isok=true` success rule, and HTTP 400/403 and quota handling.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred pending confirmation.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Record real-name provider integration verification

- Local reason: a live test was requested after switching the tentative provider.
- Changed: recorded the verified POST form request, AppCode authentication, HTTP `200`, `error_code=0`, and `result.isok=true` success path in `docs/real-name-verification-plan.md` without storing credentials or identity data.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: live provider request succeeded; `git diff --check` passed. No automated tests were needed for this documentation-only update.
- Commit and push: pending.

## 2026-11-01 - Add enterprise verification to the tentative plan

- Local reason: a second Alibaba Cloud Market provider was supplied for enterprise four-factor verification.
- Changed: expanded `docs/real-name-verification-plan.md` with the enterprise endpoint, POST-plus-query request shape, AppCode configuration, the documented-but-unconfirmed `key` parameter, per-field result semantics, strict success rule, error-code handling, `seqNo` correlation, separate encrypted enterprise data, user/admin API shapes, and validation coverage.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Verify the enterprise identity provider

- Local reason: a live enterprise verification request was requested after adding the provider to the plan.
- Changed: recorded the successful enterprise response in `docs/real-name-verification-plan.md`: HTTP `200`, `code=10000`, all four `*_result` fields equal to `1`, and a returned `seqNo`; the test also confirmed that omitting the documented `key` parameter currently succeeds.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: live provider request succeeded; `git diff --check` passed. No automated tests were needed for this documentation-only update.
- Commit and push: pending.

## 2026-11-01 - Lock the user to one verification method after success

- Local reason: the confirmed product behavior is to let an unverified user choose personal or enterprise verification, then lock the selected type and verified data after success.
- Changed: updated `docs/real-name-verification-plan.md` so each user has one current verification record, can switch methods only before success, and enterprise details are retained as part of the user's encrypted verification data.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Confirm exceptional administrator verification reset

- Local reason: the user confirmed administrators may reset a locked personal or enterprise verification record in exceptional cases.
- Changed: updated `docs/real-name-verification-plan.md` to require an administrator-provided reason and audit entry, return the user to the unverified state so they may choose either method again, preserve existing keys, and reapply the new-key gate when enabled.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Enforce real-name verification for all model services

- Local reason: the user changed the enforcement policy from gating only new API key creation to disabling all model/API services for accounts without a completed verification.
- Changed: updated `docs/real-name-verification-plan.md` so the independent enforcement switch blocks all model/API requests made with existing or new keys until either personal or enterprise verification succeeds; key creation is also blocked, while profile and verification recovery flows remain accessible. Administrator reset re-applies the service block until reverification.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Extend the real-name gate to all business services

- Local reason: the confirmed policy is to make all platform business services unavailable to unverified users when enforcement is enabled, rather than limiting the gate to model/API traffic.
- Changed: updated `docs/real-name-verification-plan.md` to block model/API, subscription, top-up, invoice, and other business services for unverified users while keeping login, profile, verification, help, and necessary account recovery accessible.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Make personal and enterprise verification independently available

- Local reason: personal and enterprise verification providers are configured separately, and the available user choices must follow which providers are enabled and configured.
- Changed: updated `docs/real-name-verification-plan.md` with independent method switches and credentials: one available method means only that method is shown, both available methods allow a choice, and disabling a method does not revoke an existing successful verification. Enforcement cannot be enabled when no method is available.
- Preserved: no application code, database schema, runtime configuration, or existing user/Key behavior was changed; implementation remains deferred.
- Validation: `git diff --check` passed; this is documentation-only and no Go or frontend tests were needed.
- Commit and push: pending.

## 2026-11-01 - Implement real-name verification and service enforcement

- Local reason: the user confirmed the reviewed personal/enterprise verification design and requested implementation.
- Changed: added independently configurable personal and enterprise verification under the default frontend Authentication settings; added server-side Alibaba verification clients, encrypted verification records, user verification APIs, profile UI, administrator summary/full-view/reset APIs and UI, audit logging for resets, and a mandatory verification gate for model/API requests, API key creation, subscriptions, top-up, invoice actions, and initial registration keys. `REAL_NAME_ENCRYPTION_KEY` is required before a method can be enabled; AppCodes remain server-only.
- Preserved: existing authentication methods, existing successful verification records when a method is later disabled, existing keys during administrator reset, profile/verification/recovery access, and unrelated untracked worktree files.
- Validation: `bun run build` in `web/default` passed; `git diff --check` passed. Go tests could not run because Go and `gofmt` are unavailable in this environment. Backend compile/test validation remains pending in an environment with Go 1.22+.
- Commit and push: pending.

## 2026-11-01 - Reuse existing stable secret for real-name encryption

- Local reason: deployments already configured `CRYPTO_SECRET` were blocked from enabling real-name verification because a second dedicated environment variable was mandatory.
- Changed: real-name encryption now prefers `REAL_NAME_ENCRYPTION_KEY`, then reuses an explicitly configured `CRYPTO_SECRET` or `SESSION_SECRET`; generated process-local defaults are excluded. Admin full-detail viewing continues to decrypt records server-side and returns readable identity fields only through the protected administrator endpoint.
- Preserved: identity data remains encrypted at rest, masked summaries remain the default, existing records using the dedicated key continue to use it, and no plaintext fallback was added.
- Validation: `git diff --check` passed; Go tests and `gofmt` are unavailable in this environment.
- Commit and push: included in `5c910e72e` (`feat: add marketing email preference and refine profile security`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-10-31 - Unify public video task failure details

- Local reason: `/v1/video/generations/{id}` collapsed media billing failures into a generic message, while `/v1/videos/{id}` could expose upstream gateway codes, request IDs, and raw provider diagnostics.
- Changed: recognize missing video unit-price failures and return a useful public-safe `invalid_media_billing` explanation; sanitize OpenAI video retrieval errors through the same projection used by the legacy task endpoint. Successful video metadata and usage behavior remain unchanged.
- Preserved: full task response data for administrator diagnostics, provider-specific routing, task settlement, and the existing public task/status fields.
- Validation: added regression coverage for media billing error mapping and OpenAI video error sanitization; `git diff --check` passed. `gofmt` and Go tests could not run because Go is unavailable in this environment.
- Commit and push: pending.

## 2026-10-30 - Expose task usage details in public video queries

- Local reason: native video task queries hid the provider usage block even though it contains the actual tool and token counts needed to reconcile billing.
- Changed: public `/v1/video/generations/{task_id}` responses now allowlist `usage.tool_usage`, `usage.total_token`, `usage.total_tokens`, and `usage.completion_tokens` from persisted task data, preserving explicit zero values and omitting the block when no usage is available.
- Preserved: public response redaction, upstream `metadata.url` on success, gateway `result_url`, administrator raw task data, and pending/failed URL rules.
- Validation: added usage assertions, formatted changed files, and passed `git diff --check`; full Go tests remain unavailable with local Go 1.25.0 while the repository requires Go 1.26.10.
- Source commit and push: `7fdd33d1c` (`fix: expose video task usage details`) pushed successfully to `origin/main`; this documentation follow-up records the confirmed push.

## 2026-10-30 - Include upstream video URL metadata on native task queries

- Local reason: clients using `/v1/video/generations/{task_id}` also need the provider result URL in the native-compatible `metadata.url` field after successful completion.
- Changed: the public native task projection now includes `metadata.url` only for successful tasks, using the recorded upstream video URL; pending and failed tasks omit metadata. The separate `result_url` remains the gateway content URL.
- Preserved: public field allowlisting, redacted errors, admin task details, ownership checks, and OpenAI `/v1/videos` behavior.
- Validation: added assertions for the upstream metadata URL and omission on pending/failed tasks; formatted changed files and passed `git diff --check`. Full Go tests remain unavailable with local Go 1.25.0 while the repository requires Go 1.26.10.
- Source commit and push: `b3e40fd11` (`fix: expose video metadata URLs on task queries`) pushed successfully to `origin/main`; this documentation follow-up records the confirmed push.

## 2026-10-30 - Preserve OpenAI video metadata URL for plugin tasks

- Local reason: JS task plugins rendered their own OpenAI video object after the host created the task, but dropped the host-generated `metadata.url`; completed `/v1/videos/{id}` responses could therefore omit the upstream video URL.
- Changed: merge the host-generated video metadata into the plugin-rendered OpenAI response. The URL remains empty while a task is pending or failed and is populated from the recorded provider result after success.
- Preserved: public task query field allowlisting, gateway content proxy behavior, task ownership checks, and provider-specific rendering fields.
- Validation: formatted the adaptor and passed `git diff --check`; full Go tests remain unavailable with local Go 1.25.0 while the repository requires Go 1.26.10.
- Source commit and push: pending.

## 2026-10-30 - Minimize public video task query responses

- Local reason: `/v1/video/generations/{task_id}` serialized the admin task DTO, exposing internal record/user/channel IDs, platform, quota, upstream model mapping, raw provider task IDs/errors, and upstream asset URLs. Failed tasks also exposed their error text as `result_url` through a legacy fallback.
- Changed: introduced a dedicated public field allowlist retaining the `code/data` envelope, public task/model identity, action, lifecycle timestamps, status/progress, a gateway content URL on success, and categorized safe error messages on failure. The legacy `fail_reason` contains the same safe message. Gemini/Vertex realtime queries retain their existing response shape but now use the gateway URL and safe errors. `GetResultURL` no longer returns results for unfinished/failed tasks.
- Preserved: user ownership checks, full administrator task DTO/raw data, persisted failure reasons for diagnostics/performance exclusions, billing/refunds, native provider route formats, and the OpenAI video content download endpoint.
- Validation: formatted new/changed DTO and regression files and passed `git diff --check`. Added regression cases for public field allowlisting, safe error categories and unsupported parameters, preserved admin data, unfinished task handling, and successful legacy result URLs. Project tests cannot run with local Go 1.25.0 (repository requires Go 1.26.10); no toolchain was downloaded.
- Source commit and push: `266c5ca26` (`fix: minimize public video task details`) pushed successfully to `origin/main`; this documentation follow-up records the confirmed push.

## 2026-10-30 - Recognize wrapped task HTTP status codes

- Local reason: an additional Seedance failure format uses `status_code=400` rather than `HTTP 400`, so the asynchronous performance exclusion fix did not recognize it.
- Changed: accept explicit `status_code=` and `status_code:` failure markers alongside existing HTTP markers; added regression cases for the supplied Seedance error, persisted reasons, spacing, unexcluded HTTP 500 with business code 400, business-only codes, and longer non-HTTP codes.
- Preserved: configured status ranges, synchronous relay handling, unknown failure sampling, task logs, refunds, and historical aggregates. Provider business code `10001` does not determine exclusion.
- Validation: `git diff --check` passed; full package tests remain unavailable with local Go 1.25.0 (repository requires 1.26.10).
- Source commit and push: pending.

## 2026-10-30 - Honor performance exclusions for asynchronous task failures

- Local reason: asynchronous video polling records terminal failures independently of the synchronous relay failure path, bypassing configured success-rate status exclusions even when the failure reason explicitly contains `HTTP 400`.
- Changed: task performance sampling now applies the existing excluded-status configuration to explicit HTTP failure markers in the task result or persisted failure reason, including provider errors wrapped inside successful polling responses. Unidentified failures remain counted; provider business codes are not treated as HTTP statuses.
- Preserved: task status persistence, failure details, usage logs, refund/settlement behavior, successful task metrics, and synchronous request exclusions. Previously aggregated metrics are not rewritten.
- Validation: `git diff --check` passed. Added targeted regression cases for embedded Seedance 400 failures, persisted and polling errors, status ranges, excluded server statuses, unexcluded/unknown failures, and successful tasks. Tests could not run: the installed Go version is 1.25.0 while this repository requires 1.26.10; no toolchain was downloaded.
- Source commit and push: `cbfe725b4` (`fix: honor status exclusions for async task metrics`) pushed successfully to `origin/main`; this documentation follow-up records the confirmed push.

## 2026-10-30 - Bill upload requests by configured model price

- Local reason: `/v1/upload` used the model field for channel selection but did not apply that model's configured price, so successful uploads appeared free in usage logs.
- Changed: upload requests now use the selected model's fixed per-request price through the shared billing session, pre-consume before forwarding, settle on upstream 2xx, and refund on failure. Successful logs record the actual quota and request billing unit; user/channel usage totals include the charge. Token-ratio-only pricing is rejected because upload responses do not report billable token usage. Token-subscription keys remain subject to the existing allowed-endpoint/model validation.
- Preserved: synchronous multipart streaming and upstream response passthrough; no file persistence, no fabricated token usage, and no `/v1/files` behavior change. Model performance samples still record success and latency with zero generated tokens.
- Validation: added upload status and fixed-price requirement regression coverage; `git diff --check` passed. Go tests were not run because Go/gofmt are unavailable in this environment.
- Commit and push: pending.

## 2026-10-29 - Use plugin task prices on external model cards

- Local reason: Seedance models can expose a legacy top-level compatibility expression while their real token pricing lives in `billing_plugin_variants`; external cards therefore fell back to `Dynamic Pricing`.
- Changed: external model cards now select the task pricing variant with a usage schema and render its input/output token price range.
- Preserved: plugin-specific pricing remains authoritative on model details and settlement, while regular model cards keep their existing pricing behavior.
- Validation: targeted frontend formatting and `git diff --check`; full typecheck remains blocked by existing repository errors and missing test dependencies.
- Source commit and push: pending.

## 2026-10-29 - Apply plugin task prices to catalog cards

- Local reason: the model plaza uses `CatalogModelCard` and its `usePriceRows` path, while the earlier fix only covered the reusable detail-style `ModelCard`.
- Changed: catalog cards now select the task pricing plugin variant, map Seedance `tokens` to output pricing, and render the same input/output range format.
- Preserved: existing catalog card discounts, regular token prices, cache rows, and detail-page pricing.
- Validation: targeted frontend formatting and `git diff --check`.
- Source commit and push: pending.

## 2026-10-29 - Simplify dynamic task pricing on model cards

- Local reason: external model cards exposed the generic “Dynamic Pricing” label instead of a useful price summary for task-token models such as Seedance.
- Changed: task-token cards now show `Input: -` and `Output: <min>–<max> / 1M tokens` (or the selected token unit), remove the redundant dynamic-pricing badge, and preserve two decimal places for small task-token prices where needed.
- Preserved: full tier conditions and exact pricing tables on the model detail page, regular token pricing, request pricing, and task billing behavior.
- Validation: targeted frontend formatting and `git diff --check`; no broad build was run for this display-only change.
- Source commit and push: pending.

## 2026-10-29 - Clarify OpenAI video endpoint samples

- Local reason: the model detail API examples labeled the two OpenAI-compatible video creation routes inconsistently and omitted their corresponding query routes.
- Changed: renamed the creation examples to OpenAI Video Generation API and OpenAI Videos API; added separate GET examples for `/v1/video/generations/{task_id}` and `/v1/videos/{video_id}`. Query tabs are derived from the creation endpoint and do not become separate pricing or model filters.
- Preserved: existing endpoint types, pricing behavior, model-card endpoint badges, and video creation request bodies.
- Validation: targeted frontend formatting and `git diff --check`; no broad build was run for this display/sample change.
- Source commit and push: pending.

## 2026-10-29 - Show task token facts in usage logs

- Local reason: asynchronous task logs store completion units under `other.usage_facts.tokens`, while the legacy top-level token columns remain zero. The detail dialog therefore hid Token Breakdown and the common log table showed `-`.
- Changed: common log rows now display task token facts in the Tokens column, and the detail dialog uses them as output/total tokens when legacy input/output fields are empty.
- Preserved: synchronous input/output token display, cache breakdowns, billing details, and existing log payloads.
- Validation: targeted frontend formatting and `git diff --check`; no broad build was run for this small display-only change.
- Source commit and push: pending.

## 2026-10-29 - Use native Doubao task usage for tiered settlement

- Local reason: native Doubao `/api/v3/contents/generations/tasks` responses expose actual video usage, but the Go task adaptor only populated legacy token fields. Tiered expressions therefore kept the submission estimate when `UsageFacts` was empty.
- Changed: parse `usage.completion_tokens` into `TaskInfo.UsageFacts["tokens"]`, with `total_tokens` and the singular `total_token` accepted as fallbacks; retain the legacy completion/total token fields for non-tiered billing. Added regression coverage for the provider response shape and both fallbacks.
- Preserved: native Doubao task routing, video URL/status handling, existing expression tier and resolution rules, and legacy token recalculation.
- Validation: `git diff --check` passed. Go tests and `gofmt` were unavailable because the Go toolchain is not installed in this environment.
- Source commit and push: pending.

## 2026-10-29 - Add video generation endpoint templates

- Local reason: the model endpoint selector was missing the existing `/v1/video/generations` and `/v1/videos` routes.
- Changed: added selectable endpoint templates for both routes, a distinct `video-generation` endpoint type and default path, non-chat classification, pricing conversion handling, localized labels, and a video request sample for the selected endpoint.
- Preserved: the existing `/v1/videos` endpoint type and route remain unchanged; `/v1/video/generations` remains the existing host route.
- Validation: `bun run build`, `bunx oxfmt --check` on touched frontend files, locale JSON parsing, and `git diff --check` passed. Go tests/build and `gofmt` were unavailable because Go is not installed.
- Source commit and push: `efa5ff09a` (`feat: add video generation endpoint templates`), pushed to `origin/main`; this log status update is included in the following documentation commit.

## 2026-10-29 - Add native Doubao video task endpoints

- Local reason: customers using Volcengine Ark's native video API need to keep the official request body and `/api/v3` create/query paths instead of converting everything through the OpenAI-compatible `/v1/videos` endpoint.
- Changed: exposed authenticated native Doubao task creation and polling at `/api/v3/contents/generations/tasks` and the existing `/doubao/api/v3/...` compatibility path, with the official aliases kept inside the API middleware group; added native endpoint types, model inference for Seedance video models on Doubao/VolcEngine channels, endpoint templates, model-detail cURL/Python/TypeScript/JavaScript examples, and API-key access-point entries. Native plugin requests preserve provider fields and content order while only rewriting the routed model and gateway-owned draft task IDs; duration is bounded before billing and route model scopes distinguish Seedance video from Seedream image models.
- Preserved: the existing OpenAI-compatible `/v1/videos` protocol, image generation route, task ownership/public-ID handling, pricing expressions, channel selection, and plugin hot-loading. `/api` remains reserved in plugin manifests; the public unprefixed aliases pin to the canonical Doubao plugin declarations.
- Validation: `node --check plugins/tasks/doubao/plugin.js`, `bun run build`, `bunx oxfmt --check` on touched frontend files, locale JSON parsing, and `git diff --check` passed. Frontend typecheck remains blocked by existing missing test dependencies and unrelated repository errors; Go tests/build and `gofmt` were unavailable because Go is not installed.
- Source commit and push: `a74e1d612` (`feat: expose native Doubao video API endpoints`), pushed to `origin/main`; this log status update is included in the following documentation commit.

## 2026-10-29 - Localize and clean up task pricing display

- Local reason: task pricing details showed English plugin usage labels, empty fixed-price columns, and an unpriced default row in the model marketplace.
- Changed: hide unused fixed/unit-price columns and empty unconditioned default rows; localize task pricing units and Doubao Seedance usage labels/conditions for all supported frontend languages, including the `zhCN`/`zhTW` language codes.
- Preserved: billing expressions, price calculations, plugin override precedence, and explicitly conditioned zero-price tiers.
- Validation: locale JSON parsing, Doubao plugin syntax check, targeted Oxfmt, and `git diff --check` passed. `bun run typecheck` remains blocked by pre-existing missing test dependencies and unrelated type errors; no diagnostics referenced changed files. Local preview was started at `http://localhost:8080/pricing`.
- Commit and push: code committed as `f07dea0ae`; the changelog was committed as `dfe2a8080`. Both commits were pushed to `origin/main` on 2026-10-29.

## 2026-10-29 - Preserve token unit format in Chinese pricing

- Local reason: Chinese model pricing displayed the token unit as `100 万 Token`, while the requested marketplace format is `1M tokens`.
- Changed: simplified and traditional Chinese locales now preserve the `1M tokens` label used by the pricing table.
- Preserved: all billing calculations, other locale translations, and task pricing behavior.
- Validation: targeted Oxfmt and `git diff --check` passed.
- Commit and push: code committed as `70b2e114a`; changelog committed as `b80474c5b`. Both were pushed to `origin/main` on 2026-10-29.

## 2026-10-29 - Persist task pricing snapshots for completion settlement

- Local reason: asynchronous Seedance task logs could undercharge when the upstream completion token count differed from the submission estimate because the tiered pricing snapshot was not stored with the task.
- Changed: persist `relayInfo.TieredBillingSnapshot` in both task submission billing contexts, including the protocol bridge path, so polling can evaluate the completed task with the upstream usage facts and configured tier price.
- Preserved: existing pre-consumption, non-tiered task billing, plugin routing, and legacy task records without a snapshot.
- Validation: targeted source inspection and `git diff --check`; Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit and push: code committed as `d4db9aa2d` and pushed to `origin/main` on 2026-10-29; this changelog status follow-up is committed separately.

## 2026-10-29 - Add synchronous multipart upload relay

- Local reason: the Seedance asset-upload workflow needs an upload endpoint that immediately forwards multipart data to its selected upstream and returns the upstream response, without creating a gateway file record.
- Changed: register `POST /v1/upload`, route by the leading multipart `model` field, forward the multipart body as a stream to the selected channel's same `/v1/upload` path using channel credentials/proxy/header overrides, and stream the upstream status, headers, and body back to the caller. No file metadata or durable upload is created.
- Preserved: the unrelated placeholder `/v1/files` routes and all existing video/task endpoint behavior.
- Validation: added middleware and controller regression tests; `git diff --check` passed. The first GitHub Actions image build exposed an invalid `RelayInfo.ApiKey` field initializer; removed it and kept the key on `ChannelMeta.ApiKey`. Go tests could not run locally because Go/gofmt are unavailable in this environment.
- Commit and push: initial upload relay source fix committed and pushed after the failed build. A follow-up corrected upstream path passthrough after review.

## 2026-10-28 - Declare Seedance aliases in the Doubao plugin

- Local reason: third-party Seedance channels use the public model aliases `doubao-seedance-2.0`, `doubao-seedance-2.0-fast`, `doubao-seedance-2.0-mini`, and `doubao-seedance-2.5`, which were absent from the built-in plugin metadata and therefore did not expose their model-specific usage schema for plugin pricing.
- Changed: declared all four names with the matching Seedance capability profiles; mapped them to the corresponding existing video-input billing ratios for legacy per-call pricing; bumped the plugin version to `1.3.0`; added regression coverage for model discovery, usage schemas/facts, ratios, and unsupported resolutions.
- Preserved: existing versioned Ark model names, endpoint routing, protocol behavior, and administrator-defined task billing expressions. The plugin metadata does not invent or hardcode a new token price.
- Validation: Bun syntax and runtime smoke checks plus `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Source commit: `b1afc79c5`, pushed to `origin/main` with documentation commit `4fa474466` on 2026-10-28.

## 2026-10-28 - Let ordinary channels compete on shared task endpoints

- Upstream commit: `880211326`.
- Changed: shared Responses, image, and video submit endpoints now select ordinary relay channels and matching task-plugin channels together under the existing group, priority, weight, affinity, and retry rules; ordinary winners bypass plugin decoding and request rewriting, while plugin winners keep the native plugin preparation path. Added endpoint-aware channel filters and switched the host protocol router to the shared selection middleware.
- Preserved: native plugin-only routes, task-plugin identity routing, multipart/request-header handling from the preceding batch, plugin protocol validation, ordinary channel pricing, and local subscription billing.
- Validation: `git diff --check` passed. Go tests/build were not run because the Go toolchain is unavailable; shared endpoint selection still needs runtime integration coverage for ordinary/plugin priority and retries.
- Commit: `64c39b5ae` (local only; not pushed).

## 2026-10-28 - Bill OpenAI 12-hour prompt-cache writes separately

- Upstream commit: `e9d4d6353`.
- Changed: preserved OpenAI Responses cache-write TTL details through JSON, streaming, compaction, usage merging, and Chat-to-Responses conversion; added `cc12h` expression billing with the provider's 2x short-write multiplier and the corresponding ratio-mode settlement, GPT built-in pricing, legacy-price conversion, model pricing displays, usage-log breakdown, estimator support, and localized labels. Long-lived writes fall back to the documented short-write multiple when an expression does not declare a separate term.
- Preserved: existing Claude 5-minute/1-hour handling, local subscription token billing, tool surcharges, image/audio pricing, model-card layout customizations, and the existing default-theme model plaza/detail UI.
- Validation: targeted frontend formatting and `git diff --check` passed; usage-merge and tiered-normalization regression tests were added. Go tests/build and `gofmt` were unavailable because the Go toolchain is not installed; frontend typecheck still reports pre-existing unrelated errors.
- Commit: `e75dd9316` (local only; not pushed).

## 2026-10-28 - Add Resend mail, cache dashboard metrics, and multimodal embeddings

- Upstream commits: `32e587406`, `603a5ceb5`, and `afe73b08f`.
- Changed: added Resend as an alternative mail provider with a separately configured sender address and display name while retaining SMTP/TLS settings; persisted cache-read and cache-write token counters through hourly quota data and exposed them beside total tokens in the dashboard; added Alibaba Bailian native multimodal embedding conversion for `qwen3-vl-embedding` families with text, image, and video inputs, usage mapping, and Gemini media rejection to avoid silently billing unsupported media.
- Preserved: existing SMTP templates, marketing mail settings, secret-key redaction, subscription and expression billing, total-token semantics, SQLite/MySQL/PostgreSQL GORM aggregation, text-only embedding compatibility, and existing channel routing.
- Validation: `git diff --check` passed. Frontend typecheck reports pre-existing errors outside these changes; Go tests/build were not run because the Go toolchain is unavailable. Added focused cache aggregation and embedding conversion regressions.
- Commit: `e646c98a7` (`feat: sync mail dashboard and embedding updates`). Local only; not pushed.

## 2026-10-28 - Harden task plugin inputs and retry billing

- Upstream commits: `556517fa5`, `dbe97beb9`, `0034b2491`, and `55e2ae54d`.
- Changed: allow unscoped native task-plugin submit/dynamic routes to decode multipart requests under the global body limit; pass canonical client headers to plugin drivers while excluding gateway credentials; increase the default asynchronous task timeout to 72 hours; reprice each task submission retry and reserve any increased charge before contacting the upstream; accumulate wallet reservations so a failed retry refunds the full amount.
- Preserved: model-scoped plugin routes remain JSON-only, URL-encoded forms remain rejected, existing multipart/file/part/count limits, task plugin request contracts, local subscription funding and settlement, image pre-consume behavior, and explicit `TASK_TIMEOUT_MINUTES` overrides.
- Validation: `git diff --check` passed. Added focused multipart/header and wallet retry reservation regressions, and a 60/73-hour timeout regression. Go tests/build were not run because the Go toolchain is unavailable.
- Commit: `e1b87c8a3` (local only; not pushed).

## 2026-10-28 - Sync billing, limiter, protocol, and stream reliability fixes

- Upstream commits: `94cc3ff09`, `e2a0c4b16`, `0165fef98`, `4d962e464`, `1dafb19a4`, `783735607`, `7e6596728`, `0c2af9780`, and the relevant JSON-order portions of `d0b840e75`.
- Changed: bill unlabelled Claude cache writes as 5-minute writes; retry Redis rate limiting with the script body after `NOSCRIPT`; preserve Gemini text beside tool calls, Claude tool argument number precision, adjacent Claude assistant tool calls, top-level OpenAI-to-Gemini image configuration, nested schema/property order during controlled request filtering and parameter overrides; propagate Responses stream write errors and treat delivered terminal events as successful; use a cumulative byte-based write deadline for slow SSE clients.
- Preserved: local subscription and expression billing, DeepSeek tool routing, existing stream keepalive and client-disconnect draining, channel-specific request filtering, tool billing counters, image-generation settlement, and the current relay conversion registry.
- Validation: `git diff --cached --check` passed. Added targeted Go regression tests for unsplit Claude cache writes, Redis script flush recovery, Claude tool-call merging, Responses completion lifecycle, stream write budgets, and nested schema order. Go tests/build were not run because the Go toolchain is unavailable in the environment.
- Commit: `cf5a3c6e0` (`fix: sync billing and stream reliability updates`). Local only; not pushed.

## 2026-10-28 - Fix task-plugin checker compilation after upstream sync

- Local reason: the Docker image build failed in `go run ./cmd/check-task-plugins` because the synced parameter-override code referenced the undefined `common.RawMessage` type.
- Changed: use the existing `common.JSONRawMessage` alias when preserving raw JSON array elements, and add a regression test that verifies object key order is retained during array append operations.
- Preserved: parameter override behavior, raw JSON preservation, task-plugin registration, and all upstream-synced functionality.
- Validation: `git diff --check` passed; Go tests and Docker build could not run locally because Go and Docker are unavailable in this environment. The GitHub Actions failure is the reproduced build evidence.
- Commit and push: source fix committed as `ab60acced` and pushed to `origin/main` on 2026-10-28; this log update follows.

## 2026-10-28 - Fix channel selection build compatibility

- Local reason: the next GitHub Actions image build failed because `service/channel_select.go` called the undefined `common.LogText` helper.
- Changed: pass the warning format string and arguments directly to the existing variadic `logger.LogWarn` function.
- Preserved: channel pin override diagnostics, channel selection behavior, routing priorities, and all upstream-synced functionality.
- Validation: `git diff --check` passed; Go tests and Docker build could not run locally because Go and Docker are unavailable in this environment.
- Commit and push: source fix committed as `8395c693f` and pushed to `origin/main` on 2026-10-28; this log update follows.

## 2026-10-28 - Fix distributor syntax after shared routing sync

- Local reason: the GitHub Actions image build reported a cascade of syntax errors in `middleware/distributor.go` after the shared channel/task-plugin routing change.
- Changed: close the outer channel-selection `else` block after the new affinity/random-selection wrapper, restoring the intended function nesting.
- Preserved: pin handling, affinity selection, auto-group price ordering, task-plugin filters, retry behavior, and all existing routing logic.
- Validation: `git diff --check` passed; Go tests and Docker build could not run locally because Go and Docker are unavailable in this environment.
- Commit and push: source fix committed as `d45459536` and pushed to `origin/main` on 2026-10-28; this log update follows.

## 2026-10-28 - Fix task-plugin route type compatibility

- Local reason: the GitHub Actions image build reached Go type checking and rejected `pinned.Route.Type` (`jsplugin.RouteType`) where the existing body validation helper accepts a string.
- Changed: convert the declared route type at the helper boundary, preserving the existing route constants and body validation behavior.
- Preserved: JSON/multipart route rules, model-scoped restrictions, query handling, and task-plugin routing behavior.
- Validation: `git diff --check` passed; Go tests and Docker build could not run locally because Go and Docker are unavailable in this environment.
- Commit and push: source fix committed as `f75f142c2` and pushed to `origin/main` on 2026-10-28; this log update follows.

## 2026-10-27 - Replace default frontend logo assets

- Local reason: the operator supplied the OmniRouters transparent logo and requested replacing the remaining default New API logo asset.
- Changed: replaced the default and classic theme `public/logo.png` assets with `omnirouters-logo-transparent.png`, and generated PNG-backed ICO favicons from the same transparent source for both themes.
- Preserved: runtime-configured logo URLs, external COS HTML, email templates, and unrelated upstream compatibility references.
- Validation: confirmed both theme PNG assets and both ICO assets were generated from the supplied source; no build or broad test run was performed for this binary-only asset change.
- Commit and push: source change committed as `4fb51d39e`, changelog follow-up as `991a6e2a0`; both pushed to `origin/main` on 2026-10-30.

## 2026-10-27 - Preserve same-origin access for complete custom pages

- Local reason: complete HTML configured for the home/about pages runs in a sandboxed `srcDoc` iframe. Without `allow-same-origin`, the browser assigns it an opaque `null` origin, so relative public API calls such as `/api/pricing` are treated as cross-origin and rejected by the server's credentialed CORS policy.
- Changed: added `allow-same-origin` only to complete-document home/about `srcDoc` frames, keeping the existing sandbox restrictions and leaving external URL frames unchanged. The configured document now inherits the current site origin and can use same-origin public APIs.
- Preserved: custom HTML isolation from the surrounding React DOM, existing theme/language postMessage handling, public API access controls, and all external iframe behavior.
- Validation: `git diff --check` and `bun run build` in `web/default` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit and push: included in `9255d78e3` (`fix: allow Seedance automatic duration`); pushed successfully to `origin/main` on 2026-11-02.

## 2026-10-27 - Add 404, llms.txt, dynamic sitemap, and JSON-LD metadata

- Local reason: the operator requested the next SEO/GEO fixes after reviewing the external site audit.
- Changed: unknown frontend paths now return HTTP 404 with a no-JavaScript error fallback; added a dynamic plain-text `/llms.txt`; removed disabled `/rankings` from the sitemap using the existing module setting; added Organization and WebSite JSON-LD to indexable pages and FAQPage JSON-LD to the two API guide pages.
- Preserved: SPA handling for known frontend routes, dynamic site origin/system name/logo, public billing copy, existing robots rules, and all private/API route behavior.
- Validation: targeted router regression tests added and `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit and push: pending.

## 2026-10-27 - Remove upstream attribution from the default frontend footer

- Local reason: the operator confirmed OmniRouters is maintained as an independent project and authorized removing visible upstream project attribution from its generated site footer.
- Changed: removed the generated New API attribution block from the standard and custom default-theme footers, changed the footer branding fallback to OmniRouters, and deleted the attribution's unused translations across all seven supported locales.
- Preserved: OmniRouters copyright text, configured footer HTML, user agreement/privacy links, source-file license and copyright notices, and existing integration references outside the generated footer.
- Limitation: the configured homepage and About pages load external HTML from COS; those independently hosted documents are not in this repository and their embedded footer text is unchanged by this source change.
- Validation: `git diff --check`, Node JSON parsing for all seven frontend locale files, and `bun run build` passed. Go tests/build were not run because this change is frontend-only and the Go toolchain is unavailable in this environment.
- Commit and push: pending.

## 2026-10-27 - Show subscription metadata on API keys

- Local reason: subscription Key rows needed to identify their type and bound plan, show subscription expiry and shared allowance, and remain understandable after the subscription expires; the token-plan model picker also needed to include all active models with search support.
- Changed: removed the frontend/backend text-modality restriction from token-plan model selection; loaded all active models across paginated responses; added searchable multi-select input and localized labels; enriched masked Key responses with batched subscription plan/status/expiry/quota/reset metadata; added type, effective subscription status, plan, shared quota, and mobile Key-list display.
- Preserved: general and campaign Key behavior, existing Key expiry and status handling, subscription binding isolation, wallet/tool billing, and existing quota display for non-subscription Keys.
- Validation: `git diff --check`, JSON parsing for all seven frontend locale files, and `bun run build` passed. Go tests/build were unavailable because the Go toolchain is not installed in this environment; backend code was reviewed manually for GORM compatibility and response behavior.
- Commit and push: pending.

## 2026-10-27 - Add token-based subscription keys

- Local reason: subscription plans needed a token-based allowance with dedicated keys that share the purchased subscription and tool fees charged separately from the wallet.
- Changed: added quota/token billing modes and allowed model snapshots to plans and user subscriptions; added subscription-key creation and key-type metadata; restricted subscription keys to supported model request protocols and selected models; added raw input/output token pre-consume and settlement with wallet-funded Search/Fetch and built-in tool surcharges; added database migration fields, admin configuration, user key creation UI, token allowance display, localized labels, and Key-list type/subscription status, plan, expiry, shared-quota, and reset information.
- Preserved: legacy quota-based subscriptions and general API keys, existing wallet and channel quota accounting, model routing, standalone tool pricing, SQLite/MySQL/PostgreSQL schema compatibility, and existing uncommitted usage-log UI changes.
- Validation: JSON parsing for all seven frontend locale files, `git diff --check`, and `bun run build` passed. Go tests/build were unavailable because the Go toolchain is not installed in this environment; Go code was reviewed manually for type/import and cross-database usage.
- Commit: `04d43aca6` (`feat(subscription): add token-based subscription keys`). Documentation follow-up: `3f5e4f66f`. Push: confirmed at `origin/main` on 2026-10-27.

## 2026-10-27 - Render complete custom HTML documents in a sandbox

- Local reason: complete HTML pasted into the homepage or About setting was rendered as a sanitized fragment, so its head, scripts, global CSS, language switch, and theme switch could not work.
- Changed: detect complete `<!doctype html>`/`<html><head>` documents and render them through the existing sandboxed content frame with `srcDoc`; keep HTML fragments on the existing DOMPurify and Shadow DOM path. Parent theme and language context continue to be delivered through the existing postMessage bridge.
- Preserved: fragment sanitization, iframe URL support, parent application isolation, and the no-`allow-same-origin` sandbox boundary for pasted documents.
- Validation: source inspection and `git diff --check`; frontend production build not run yet.
- Commit and push: pending.

## 2026-10-27 - Add server-rendered public SEO content

- Local reason: public route HTML contained only the React root while homepage, About, pricing, and rankings page content loaded after JavaScript, leaving crawlers without page content.
- Changed: the Go web fallback now writes crawlable route-specific HTML into the main document for `/`, `/about`, `/pricing`, and `/rankings`, including configured static content summaries, current public model names, and the cached weekly ranking snapshot; both default and classic frontends remove the fallback before mounting their interactive page.
- Preserved: existing SPA routes, custom HTML sandbox rendering, external content isolation, and dynamic branding/SEO metadata. Remote COS HTML is summarized as escaped text and is never executed during server rendering.
- Validation: `git diff --check`; frontend production build not run after this follow-up. Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit and push: pending.

## 2026-10-27 - Restrict anonymous system status fields

- Local reason: anonymous `/api/status` exposed deployment metadata, administrative module settings, passkey trust policy, and internal pricing controls alongside the public frontend bootstrap configuration.
- Changed: added role-aware status filtering; anonymous and common-user requests receive only the public branding, login/OAuth, public billing, navigation, legal, and public content fields, while enabled administrator/root dashboard sessions retain the complete status response. Kept the existing endpoint and compatibility behavior for frontend and external API clients.
- Preserved: public login/register initialization, OAuth client configuration, Turnstile site key, public announcements/FAQ, administrator dashboard status consumers, and the admin-only `/api/status/test` route.
- Validation: added anonymous-field regression coverage and ran `git diff --check`; Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit and push: pending.

## 2026-10-26 - Show total tokens in usage log details

- Local reason: usage log details showed input/output and cache token breakdowns but did not show their aggregate token count.
- Changed: added a localized `Total Tokens` row calculated as input tokens plus output tokens in the usage log detail dialog.
- Preserved: cache read/write rows, billing calculations, log data contracts, and all other usage log views.
- Validation: `git diff --check` and targeted source inspection passed; no full frontend build run for this small UI change, per user preference.
- Commit and push: pending.

## 2026-10-25 - Reassess SEO/GEO report after public deployment

- Local reason: the operator confirmed the production site was updated and requested a fresh evaluation using the deployed result.
- Changed: revised `docs/seo-geo-feasibility-report-2026-10-25.md` from a pre-deployment feasibility plan into a post-deployment assessment; recorded the deployed version header `main-20261025-30133ae`, successful public checks for `robots.txt`, `sitemap.xml`, homepage, pricing, and both long-tail pages, and moved the recommendation from technical repair to 4–8 weeks of indexing, query, paid-funnel, and margin attribution monitoring.
- Preserved: the $10 minimum top-up, no registration credit, historical GA4/registration/API/recharge baseline, the decision to defer an unsupported competitor page, and the requirement to judge SEO/GEO by attributable paid use and margin.
- Validation: refreshed the report against live HTTP responses; sitemap XML parsed with 8 URLs; page metadata and no-JavaScript fallbacks were checked; `git diff --check` passed. Search Console/Bing indexing status and source-to-recharge attribution remain unavailable and are explicitly marked as pending.
- Commit and push: `dbca99ff4` pushed to `origin/main` on 2026-10-25. The push response raced with the remote ref update; GitHub was verified at this commit before finalizing this log entry.

## 2026-10-25 - Use configured logo for favicon requests

- Local reason: direct text routes such as `/robots.txt` do not contain HTML favicon metadata, so browsers requested the static default `/favicon.ico` and showed the New API logo despite a configured site logo. Live verification showed the static file middleware took precedence over the initially added route.
- Changed: added a dynamic favicon middleware before static asset serving. It redirects `/favicon.ico` to the configured `Logo` URL and falls back to `/logo.png` when no logo is configured; added router regression tests for the redirect, fallback, and middleware ordering.
- Preserved: page metadata/logo replacement, default fallback behavior, static frontend assets, and classic/default theme rendering.
- Validation: live browser confirmed the deployed `/favicon.ico` still served the default 48×48 image before this follow-up. `git diff --check` passed. Go tests could not run because Go is unavailable in this environment.
- Commit and push: the first route attempt was `8b2c41bf4`; middleware ordering correction and updated test coverage were pushed in `3576004fc` to `origin/main` on 2026-10-25. The server must be redeployed before the live behavior changes.

## 2026-10-25 - Publish two high-intent API long-tail pages

- Local reason: the operator approved starting long-tail SEO implementation after reviewing the SEO/GEO feasibility report; the first pages target developers with an existing API integration need rather than free-credit traffic.
- Changed: added `/openai-compatible-api` with OpenAI SDK/Python guidance, endpoint and model compatibility boundaries, pricing requirements, FAQ, and copyable code; added `/multi-provider-ai-api` with OpenAI/Anthropic/Gemini endpoint guidance, model-specific routing boundaries, pricing requirements, FAQ, and cURL example; registered both routes, generated the TanStack route tree, added route-specific server metadata, sitemap entries, and no-JavaScript HTML fallbacks; preserved route-specific client titles when system branding loads.
- Preserved: the $10 minimum top-up, no registration credit, live model catalog as the availability source of truth, protected new-api and QuantumNous attribution, existing public/private route behavior, and the decision to defer an unsupported competitor page.
- Validation: `git diff --check` passed; targeted Oxlint passed for all new/changed SEO page files except the pre-existing non-null assertion in `src/main.tsx`; `bun run build` passed; full `bun run typecheck` and repository lint remain blocked by pre-existing unrelated errors; local browser preview verified both page content, code examples, FAQ, links, and responsive public layout. Go tests remain unavailable because Go is not installed in this environment.
- Commit and push: pending.

## 2026-10-25 - Serve crawlable SEO endpoints and page metadata

- Local reason: the public reverse-proxied site returned the SPA HTML shell for `/robots.txt` and `/sitemap.xml`, and public routes did not have route-specific canonical metadata in the initial HTML.
- Changed: registered plain-text `robots.txt` and XML `sitemap.xml` handlers; listed only public canonical routes in the sitemap; added route-aware title, description, robots, canonical, and Open Graph URL metadata; gave the homepage an AI API gateway title and description; added a small public `noscript` content fallback; marked account, admin, API, and error routes `noindex, nofollow`.
- Preserved: the React SPA routing and embedded theme assets, private route behavior, reverse-proxy forwarded host/protocol handling, and protected project identities.
- Validation: added router tests for forwarded-origin robots/sitemap responses, public canonical metadata, private noindex metadata, and the no-JavaScript fallback. `git diff --check` passed. Go tests could not run because Go is unavailable in this environment; production deployment and public `curl` checks remain pending.
- Commit and push: pending.

## 2026-10-25 - Add keyword and long-tail SEO strategy

- Local reason: the operator asked whether the homepage keyword set was too small, whether broad terms have meaningful traffic, and whether long-tail keywords should be used.
- Changed: added a keyword-strategy section to `docs/seo-geo-feasibility-report-2026-10-25.md`; separated broad topic terms, commercial long-tail terms, and task-oriented terms; excluded free-credit keywords that conflict with the $10 minimum top-up and no-registration-credit policy; defined three candidate landing pages and paid-funnel validation criteria.
- Preserved: the existing $10 minimum recharge, no registration credit, and requirement to validate SEO/GEO by attributable recharge, paid API use, and margin.
- Validation: targeted text review completed. Search result observations are directional only; exact monthly volume and conversion require Search Console and a keyword tool. No production data or containers were changed.
- Commit and push: pending.

## 2026-10-25 - Update SEO/GEO feasibility report with real recharge baseline

- Local reason: the operator confirmed approximately $115 in real recharge revenue from 2026-10-01 through 2026-10-25, while the earlier report only had API consumption data and GA4 revenue of zero.
- Changed: added the real recharge baseline and approximate daily average to `docs/seo-geo-feasibility-report-2026-10-25.md`; clarified that recharge, consumed quota, balance, upstream cost, payment fees, refunds, and SEO attribution are separate accounting facts; updated the conclusion and Docker Compose first-step reconciliation.
- Preserved: the $10 minimum top-up and no registration credit policy; the recommendation to defer large SEO/GEO spending until paid cohorts and margin are attributable.
- Validation: `git diff --check` and targeted text review passed. No production data or containers were changed.
- Commit and push: pending.

## 2026-10-25 - Make SEO landing pages site-aware

- Local reason: SEO landing pages hardcoded the overseas domain, USD minimum top-up, and registration-credit policy, which made them inaccurate on other deployments.
- Changed: API examples and canonical URLs now follow the current site origin; `/api/status` publishes a limited read-only billing summary for the configured display currency, active primary top-up minimum, and registration credit; React pages and no-script SEO fallback render those values without exposing payment credentials.
- Preserved: provider routing, payment validation, existing billing configuration, SEO page paths and content structure, and protected project/author identity metadata.
- Validation: `bun run build`, targeted Oxfmt, targeted Oxlint for the SEO pages/status types, and `git diff --check` passed. `go test ./router` could not run because Go is unavailable in this environment. Oxlint including `main.tsx` reported existing non-null assertion and array-index rule violations there.
- Commit and push: pending.

## 2026-10-24 - Respect explicit model endpoint selections

- Local reason: the model plaza merged channel-inferred protocols into the model's explicitly configured endpoints, so an OpenAI-compatible channel added an OpenAI sample to a model configured only for the Decision Model endpoint.
- Changed: when valid model endpoint configuration exists, use its declared endpoint types as the model's public supported endpoint set; retain channel-based inference for models without valid explicit endpoint configuration. Added regression tests for explicit override, fallback, and stable ordering.
- Preserved: channel routing/adaptors, endpoint paths and methods, and inference for models without an endpoint declaration.
- Validation: `git diff --check` passed. Go is unavailable in this environment, so the focused model tests could not run.
- Commit and push: pending.

## 2026-10-24 - Wait for payment method selection before applying fees

- Local reason: the wallet initialized its quote using the first configured payment method, so its fee appeared in the total before the user selected a method.
- Changed: initialize and update unselected quotes without a payment method or fee; apply the matching quote and fee only after explicit selection.
- Preserved: per-method/global fee fallback after selection, payment confirmation flow, and all payment provider calculations.
- Validation: `git diff --check` passed. Frontend build/tests were not run for this narrow state/quote change.
- Commit and push: pending.

## 2026-10-24 - Convert Stripe local-currency quotes before Checkout

- Local reason: Stripe top-up quotes are calculated in the configured local currency, but Checkout was receiving that raw amount while the configured Stripe Price used USD, causing a 7,416 local-currency quote to be charged as US$7,416 instead of US$1,030.
- Changed: convert the local quote into USD using the configured USD exchange rate when the Stripe Price currency is USD; keep non-USD Price amounts in the existing local-currency unit. Reject invalid exchange rates and cover both paths with regression tests.
- Preserved: displayed quote calculation, fee/discount math, configured Stripe product/currency, and non-USD charging behavior.
- Validation: `git diff --check` passed. Added conversion regression tests, but Go is unavailable in this environment so backend tests could not run.
- Commit and push: pending.

## 2026-10-24 - Improve wallet copy across locales

- Local reason: wallet labels such as `quota`, `handling fee`, and `invoice information` were understandable but less natural for international users and inconsistent with common payment terminology.
- Changed: use clearer balance, spending, payment-fee, billing-information, redemption-code, and referral wording across the wallet/profile components and all supported default-frontend locales; backend-configured payment method names remain unchanged.
- Preserved: payment method configuration, billing calculations, and all wallet behavior.
- Validation: `git diff --check` passed. Locale JSON parsing/build checks were not run because frontend dependencies are unavailable.
- Commit and push: pending.

## 2026-10-24 - Make model endpoint templates multi-select

- Local reason: the model editor's endpoint template picker allowed only one template and replaced the full endpoint configuration, making it difficult to define models exposed through multiple API protocols.
- Changed: endpoint templates can now be selected together; additions merge into the existing JSON, deselection removes only the corresponding template entry, and existing values for selected templates are preserved. Added Decision Model (`POST /v1/systemone`) and DeepSeek Search/Fetch (`POST /v1/tools/search`, `POST /v1/tools/fetch`) templates, with existing locale labels reused.
- Preserved: custom endpoint entries and user-edited template values remain intact while selecting or removing templates.
- Validation: `git diff --check` passed. Frontend typecheck/format checks were unavailable because `web/default/node_modules` is not installed.
- Commit and push: pending.

## 2026-10-24 - Hide Responses built-in tool prices from model details

- Local reason: `openai-response` endpoint availability was incorrectly treated as proof that every model supports Web Search Preview, File Search, and Image Generation, so the model plaza displayed fees for tools some upstream models do not support.
- Changed: removed those three Responses built-in tools from the public pricing tool list; added regression coverage for their omission and for unchanged Chat/Anthropic web search, Gemini Search, and DeepSeek Search/Fetch display rules.
- Preserved: Responses endpoint support and request forwarding, all tool billing configuration and runtime billing, and all other public tool display rules.
- Validation: `git diff --check` passed. The focused Go regression test could not run because Go is unavailable in this environment.
- Commit and push: pending.

## 2026-10-24 - Add a dedicated decision model API example

- Local reason: decision models exposed through the `POST /v1/systemone` endpoint previously reused a generic API example that did not show the required `state` and `questions` request fields.
- Changed: added a Decision Model API sample for curl, Python, and JavaScript/TypeScript with the TypeSafe-compatible request body and `/v1/systemone` endpoint label.
- Preserved: all existing API examples, endpoint selection behavior, and the TypeSafe plugin request contract.
- Validation: `git diff --check` passed. Frontend typecheck/build was not run because `web/default/node_modules` is not installed.
- Commit and push: pending.

## 2026-10-24 - Clarify amount-based recharge discount guidance

- Local reason: the discount dialog described exact amount matching as a minimum threshold and rendered a 5% discount as `5折`, which means 50% off in Chinese.
- Changed: show the current multiplier and localized percentage discount (for example, `0.95 = 5% 折扣`); clarify in all frontend locales that the configured recharge amount must match exactly.
- Preserved: discount calculation and payment behavior.
- Validation: `git diff --check` and locale JSON parsing passed. Frontend build was not run for this small copy-only change.
- Commit and push: pending.

## 2026-10-24 - Use savings wording on recharge cards

- Local reason: recharge cards reused the generic `Save` button label for the discount amount, which rendered as `保存` in Chinese and was confusing.
- Changed: use the contextual `You save` label for the savings amount and translate it as `立省` in Simplified and Traditional Chinese.
- Preserved: discount amounts, payment calculations, and other generic Save button labels.
- Validation: `git diff --check` and locale JSON parsing passed. Frontend build was not run for this small copy-only change.
- Commit and push: pending.

## 2026-10-24 - Localize recharge discount badges

- Local reason: recharge preset cards formatted the discount badge as hard-coded English `5% OFF`, even when the rest of the wallet UI was translated.
- Changed: render the recharge discount badge through localized translations across all supported frontend locales; savings text uses the contextual `You save` translation.
- Preserved: discount percentage calculations, pricing display, and payment behavior.
- Validation: `git diff --check` and locale JSON parsing passed. Frontend build was not run for this small presentation change.
- Commit and push: pending.

## 2026-10-24 - Calculate top-up fees from the undiscounted amount

- Local reason: handling fees were calculated from the discounted base, so a 5% discount followed by a 5% fee on a 1,000 top-up yielded a 997.50 payment instead of offsetting to 1,000.
- Changed: calculate Epay, Stripe, and Waffo Pancake fees from the undiscounted amount; Stripe Checkout now charges a dynamic total in the configured Price currency while retaining its product and tax behavior, and applies currency-specific minor-unit conversion. Use the same fee basis in the wallet summary and confirmation dialog, and suppress the crossed-out price when the fee fully offsets the discount.
- Preserved: credited top-up amount, discount calculation, zero-fee payment behavior, and payment provider-specific fee configuration.
- Validation: `git diff --check` passed. Added controller tests for Stripe fee calculation and zero-, two-, and three-decimal currencies, but Go is unavailable in this environment, so backend tests could not run. Frontend typecheck reported existing errors in unrelated modules and missing test-library packages; the wallet files changed here reported no type errors.
- Commit and push: pending.

## 2026-10-22 - Upgrade Go toolchain for CVE-2026-111943

- Upstream commit: `7d8b91268` (`fix: upgrade Go to 1.26.10 for CVE-2026-111943 (#7942)`).
- Changed: upgraded `go.mod`, `Dockerfile`, and `Dockerfile.dev` to Go 1.26.10; changed Electron and release workflows to read the Go version from `go.mod`.
- Preserved: the existing frontend build stages, classic frontend packaging, workflow action versions, dependency set, and all application behavior.
- Validation: checked all five affected files and ran `git diff --check`; Go tests/build were unavailable because the Go executable is not installed in this environment.
- Result: CVE changes committed as `e715a5a94` and pushed to `origin/main`; this log entry is included in the follow-up documentation commit.

## 2026-10-20 - Integrate five upstream updates

- Upstream commits: `ca2cae676`, `55bb6b903`, `25372e30b`, `6cf0d90b5`, `ff3684658`.
- Integrated: Responses reasoning items now serialize an empty `summary` array; notification rate limits use one TTL window rather than calendar-hour keys and reject non-positive durations; Claude streaming sends keepalives during request preparation and retries, then hands off to stream scanning; DeepSeek V4.1 Flash suffixes, `@effort`/`@thinking`, Search/Fetch endpoints, routing, request billing and Claude/Responses tool billing are supported; Chat-to-Responses preserves image detail, including through the local Claude-to-Chat-to-Responses conversion chain.
- Already present: local stream keepalive infrastructure and parts of DeepSeek V4 suffix support were reused. The local reasoning/tool billing and response error handling were retained while adding provider-specific behavior.
- Deferred or intentionally skipped: upstream commit `058c8231b` (audit-log index) was excluded by request. Upstream-only `web/src` changes and its direct Claude-to-Responses converter were not copied; the local frontend uses `web/default`, and Claude conversion remains on the existing multi-hop path.
- Validation: `bun run build` in `web/default` and `git diff --check` passed. Go tests and `gofmt` could not run because Go is not installed or available on PATH in this environment; backend compilation and runtime behavior remain unverified locally.
- Resulting local commit: `0045da654` (`feat(upstream): sync five selected updates`); pushed to `origin/main`. Publication status is recorded in follow-up commit `42556c83d`.

## 2026-10-20 - Fix Alpha Search relay-info build failure

- Local reason: GitHub Actions failed while compiling `relay/common` because the upstream-sync branch referenced an undefined `GenRelayInfoAlphaSearch` constructor.
- Changed: construct Alpha Search relay info through the shared base initializer, set its relay format, retain path-derived relay mode, and add a regression test for those fields.
- Preserved: the existing Alpha Search request forwarding, billing, retry behavior, and all unrelated local functionality.
- Validation: `git diff --check` passed. Local Go tests and `gofmt` could not run because Go is not installed or available on PATH; GitHub Actions is the available backend compile check.
- Commit/push: source commit `cf691245f` (`fix(relay): initialize alpha search relay info`) pushed to `origin/main`.

## 2026-10-20 - Add Claude server tool usage fields

- Local reason: GitHub Actions exposed missing Claude DTO fields referenced by the DeepSeek Search/Fetch billing integration.
- Changed: added Anthropic's `web_fetch_requests`, `code_execution_requests`, and `tool_search_requests` fields and preserved their cumulative values when usage snapshots are merged; added a merge regression test.
- Preserved: existing web-search usage merging, Claude response conversion, and provider-specific billing behavior.
- Validation: `git diff --check` passed. Local Go tests and `gofmt` could not run because Go is not installed or available on PATH; GitHub Actions is the backend compile check.
- Commit/push: source commit `fb19632cd` (`fix(claude): add server tool usage counters`) pushed to `origin/main`.

## 2026-10-20 - Fix Claude token-count handler build failure

- Local reason: GitHub Actions found that the new Claude token-count handler called a nonexistent service function.
- Changed: use the existing `service.EstimateRequestToken` entry point with the validated Claude request metadata.
- Preserved: token counting configuration, Claude request validation, and the no-upstream/no-billing behavior of the handler.
- Validation: `git diff --check` passed. Local Go tests and `gofmt` could not run because Go is not installed or available on PATH; GitHub Actions is the backend compile check.
- Commit/push: source commit `b96e6bf28` (`fix(claude): use existing token estimate service`) pushed to `origin/main`.

## 2026-10-20 - Separate web tool endpoints in the API access drawer

- Local reason: `/v1/tools/search` and `/v1/tools/fetch` are DeepSeek-style web tool endpoints rather than standard OpenAI-compatible endpoints, so grouping them under OpenAI Compatible was misleading.
- Integrated: moved both endpoints into a dedicated localized `Web Tools` protocol card. Their POST paths, server-node selection, URL generation, and endpoint selection behavior are unchanged.
- Preserved: OpenAI-compatible endpoint contents, backend routing and billing behavior, and all other protocol cards.
- Validation: `bunx oxfmt --check` for the changed frontend files, locale JSON parsing, `bun run build` in `web/default`, and `git diff --check` passed. `bun run typecheck` remains blocked by pre-existing missing test-package declarations and unrelated type errors; no backend changes were made.
- Commit and push: pending.

## 2026-10-20 - Expose built-in web tool prices in the model plaza

- Local reason: Search/Fetch and other built-in tool calls can add a per-call surcharge, but the public model plaza only showed token or task prices.
- Integrated: added `tool_prices` to the public pricing payload, rendered tool fees on model cards and a per-group `$/1K calls` table on model details, and added local fixtures for OpenAI, Anthropic, Gemini, and DeepSeek examples. Independent `deepseek-search` and `deepseek-fetch` models are excluded from the extra-tool table to avoid double display.
- Preserved: existing billing and settlement calculations, group multipliers, model pricing, endpoint routing, and custom tool configuration behavior. This change only publishes and formats existing tool prices.
- Validation: `bun run build` passed; targeted `bunx oxfmt --check` and `git diff --check` passed. `bun run typecheck` remains blocked by pre-existing missing test dependencies and unrelated type errors. Local mock API and frontend preview are running at `http://localhost:3000` and `http://localhost:8080`.
- Commit and push: pending.

## 2026-10-20 - Add web tool endpoints to the API access drawer

- Local reason: the API key endpoint drawer did not expose the platform's `/v1/tools/search` and `/v1/tools/fetch` entry points, even though they are available through the gateway.
- Integrated: added both POST endpoints to the OpenAI-compatible endpoint list before the existing model-list endpoint, with localized labels for all supported frontend languages. Existing endpoint selection, URL generation, default selection, and server-node handling are unchanged.
- Preserved: backend routing and billing behavior, all existing protocol endpoints, and the model-list endpoint's final position.
- Validation: `bunx oxfmt --check` for the changed frontend files, locale JSON parsing, `bun run build` in `web/default`, and `git diff --check` passed. `bun run typecheck` remains blocked by pre-existing missing test-package declarations and unrelated type errors; no backend changes were made.
- Commit and push: pending.

## 2026-10-20 - Integrate tool prices into group pricing tables

- Local reason: tool fees were shown in a separate detail section, while the model plaza already presents input, output, and cache prices as one pricing surface.
- Integrated: removed the duplicate tool-pricing section and appended only configured tool columns after cache-related columns in each group pricing table. Tool columns follow a stable order (`Web Search Preview`, `Web Search`, `File Search`, provider search tools, and `Image Generation`), apply the active group multiplier and recharge-price display, show `/1K calls`, and use the same green discount styling as input/output prices.
- Preserved: public `tool_prices` metadata, model-card tool summaries, task/plugin billing, image/video pricing, server-side billing, and independent DeepSeek Search/Fetch model handling. Dynamic tier rows retain their existing tier prices; configured tool columns are appended to those tables using the group multiplier only because tool fees are group-level values rather than tier values.
- Validation: local GPT-4.1 and Gemini detail pages showed the merged columns and group-adjusted values; `bun run build`, targeted `bunx oxfmt --check`, and `git diff --check` passed. `bun run typecheck` remains blocked by existing missing test dependencies and unrelated repository type errors.
- Commit and push: pending; GitHub push was not requested.

## 2026-10-20 - Localize discount expiry and web tool labels

- Local reason: the group pricing table should identify the displayed timestamp as the discount expiry, and newly exposed tool columns still fell back to English in several supported locales.
- Changed: renamed the group-table column to localized `Discount expiration time` and completed translations for tool fees, call units, DeepSeek Search/Fetch, Google Search variants, Web Search Preview, and the related explanatory labels across English, Simplified Chinese, Traditional Chinese, French, Japanese, Russian, and Vietnamese.
- Preserved: pricing calculations, tool ordering, group multipliers, discount styling, model-card layout, and backend billing behavior.
- Validation: locale files were checked for the new keys, targeted Oxfmt, `bun run build`, and `git diff --check` passed. The repository's existing case-colliding locale keys still prevent PowerShell's default `ConvertFrom-Json` parser from validating the whole files; no new JSON syntax errors were introduced.
- Commit and push: pending; GitHub push was not requested.

## 2026-10-20 - Localize system announcement timeline dates

- Local reason: the notification popover's timeline rendered every left-side date with a fixed `en-US` locale, so the date did not follow the selected interface language.
- Changed: pass the active i18next language through `toIntlLocale` and use it when formatting timeline dates; invalid publication dates now omit the date label instead of rendering `Invalid Date`.
- Preserved: the existing Notice/Timeline tabs, translated labels and empty states, announcement ordering, expand/collapse behavior, and legacy plain-text notice support.
- Validation: targeted Oxfmt, `bun run build` in `web/default`, and `git diff --check` passed. Local preview verification is pending for a populated announcement timeline; no mock announcement data was added.
- Commit and push: pending; GitHub push was not requested.

## 2026-10-20 - Keep announcement timeline dates on one line

- Local reason: localized dates such as `9月12日` could wrap inside the narrow, pill-shaped date label in the notification timeline.
- Changed: widened the date column slightly, forced the date label to stay on one line, and replaced the bordered rounded pill with a lightweight text label.
- Preserved: timeline connectors, announcement ordering, translated date formatting, expand/collapse behavior, and all Notice/Timeline content.
- Validation: targeted Oxfmt, `bun run build` in `web/default`, and `git diff --check` passed; the local mock still has no populated announcement data for a visual date sample.
- Commit and push: pending; GitHub push was not requested.

## 2026-10-20 - Apply discount color to dynamic pricing cells

- Local reason: tool prices in a dynamic-pricing group used the green discount color, while input/output/cache cells with the same discounted displayed price remained uncolored.
- Changed: dynamic pricing table cells now use the success color when the effective displayed multiplier (group ratio times the selected pricing-condition multiplier) is below 1.
- Preserved: price calculation and formatting, tool-price color logic, non-discounted styling, dynamic condition selection, and all billing behavior.
- Validation: targeted Oxfmt, `bun run build` in `web/default`, and `git diff --check` passed.
- Commit and push: pending; GitHub push was not requested.

## 2026-10-20 - Preserve fixed request prices in model details

- Local reason: dynamic detail pricing divided `fixed(amount)` by one million, incorrectly treating its USD-per-request amount as a USD-per-million-token coefficient.
- Changed: fixed request prices are formatted directly after the group multiplier and optional recharge conversion in model detail rows. Added a regression test for `tier("request", fixed(0.005))`.
- Preserved: token coefficient scaling, group discounts, recharge display conversion, expression billing, and settlement behavior.
- Validation: targeted Oxfmt, the fixed-request-price regression test, `bun run build` in `web/default`, and `git diff --check` passed.
- Commit and push: implemented in `0a3fe4dc9`, pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Preserve fixed request prices on catalog cards

- Local reason: catalog cards use a separate request-price range formatter which still divided fixed per-request prices by one million after the detail view fix.
- Changed: removed token scaling from card request-price ranges and extended the fixed-price regression test to cover the model-card summary data.
- Preserved: token price scaling, group multipliers, recharge conversion, and task pricing.
- Validation: targeted Oxfmt, the fixed-price detail and catalog-summary regression test, `bun run build` in `web/default`, and `git diff --check` passed.
- Commit and push: pending.

## 2026-10-20 - Correct DeepSeek Search and Fetch API examples

- Local reason: model detail examples treated `/v1/tools/search` and `/v1/tools/fetch` as OpenAI Chat Completions endpoints, generating invalid request bodies.
- Changed: added endpoint-specific examples for DeepSeek Search (`query`, optional `count`) and Fetch (`url`) in cURL, Python, TypeScript, and JavaScript.
- Preserved: existing examples and request handling for OpenAI, Anthropic, Gemini, embeddings, and image-generation endpoints.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed. Targeted Oxlint reports pre-existing issues in this file; repository-wide `bun run lint` also fails on numerous pre-existing errors outside this change.
- Commit and push: implemented in `0a3fe4dc9`, pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Add independent model developer metadata

- Local reason: a model may be developed by one company while being served through a different channel supplier, so using the supplier for the public model prefix and icon was inaccurate.
- Changed: added a persisted developer vendor reference to model metadata, exposed developer name/icon in pricing responses, added an unrestricted developer selector above channel suppliers in the model editor, and made public model names/icons prefer the developer while retaining channel suppliers separately.
- Preserved: legacy supplier bindings, supplier filtering, channel availability, custom model icons, and models without a developer selection.
- Validation: `bun test src/features/pricing/lib/dynamic-price.test.ts`, targeted Oxfmt, `bun run build` in `web/default`, and `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in the current environment.
- Commit and push: pending.

## 2026-10-20 - Refresh model API call examples

- Local reason: align model detail API examples with the reference layout and make streaming versus non-streaming requests explicit.
- Changed: moved authentication guidance above the code samples; reorganized the sample toolbar with readable endpoint names, language tabs, a streaming mode switch, and a copy-code action; updated OpenAI and Anthropic samples to generate streaming and non-streaming request bodies and SDK examples; changed cURL API-key placeholders to `<YOUR_API_KEY>`. Corrected the shared CodeMirror gutter spacing so line 1 aligns with the first code line.
- Preserved: existing endpoint availability, API paths, model names, and non-chat samples for embeddings, image generation, Gemini, and web tools.
- Validation: frontend production build, Oxfmt, and `git diff --check` passed. Verified the first code line and gutter number align in local browser preview. Full TypeScript checking remains blocked by existing missing test dependencies and unrelated errors in other files.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Link API authentication guidance to token creation

- Local reason: users reading the model API authentication instructions had to leave the model page and locate the token creation action themselves.
- Changed: added a localized Create API Key button in the Authentication section. It opens the existing token page with a one-time `create=true` search parameter, automatically opens the existing creation dialog, and removes the parameter from the URL.
- Preserved: the existing token page and dialog flow, token creation behavior, and all API example content.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed. Local preview confirms the Authentication button routes to `/keys?create=true`; the token dialog could not be observed end-to-end because the preview is signed out.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Keep model plaza filters off the mobile first screen

- Local reason: the desktop model filters collapsed into a tall stack above the catalog on phones, pushing the model list far below the first screen.
- Changed: the left filter rail is now desktop-only. Mobile visitors start at the Models heading and existing search, price, sort, and modality controls; advanced input type, context length, vendor, and group filters remain available from a compact filter button that opens a side sheet.
- Preserved: all existing filter state and matching behavior, the desktop sticky rail, catalog cards, and model navigation.
- Validation: tested at a 375px mobile viewport; the model list starts immediately below the compact header, modality chips stay on one horizontal row with overflow scrolling, and the filter sheet still exposes input type, context length, vendor, and group controls. `bun run build`, targeted Oxfmt, and `git diff --check` passed.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Remove tool fees from model cards

- Local reason: tool fee summaries added extra content to model plaza cards that the user does not want displayed.
- Changed: removed the tool fee summary from model cards.
- Preserved: tool pricing on model detail pages, public pricing metadata, and backend tool billing.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Anchor model context metrics at card bottom

- Local reason: context length and maximum output shifted upward on cards with fewer pricing rows, leaving inconsistent vertical alignment across the catalog.
- Changed: anchored the context and maximum-output row to the bottom of the card content, directly above provider availability, and tightened the gap to the provider information.
- Preserved: card pricing, descriptions, provider information, and responsive grid behavior.
- Validation: visual behavior follows the card's existing flex-column layout; no build run for this small spacing adjustment, per user preference.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

## 2026-10-20 - Unify group pricing metadata on model details

- Local reason: model details used separate layouts for token-based and expression-based pricing, and the standalone model page did not pass configured model-ratio expiration data to the pricing section.
- Changed: passed group/model discount expiration data into standalone model details and displayed group ratio plus discount expiration together with each group across token, expression, image-resolution, and video-resolution pricing views.
- Preserved: price calculations, discount expiry behavior, task and tool pricing, and the administration settings schema.
- Validation: targeted source inspection confirms each pricing branch uses the shared metadata display and the standalone page passes expiry data. No production build run per user preference.
- Commit and push: `bef2b2b84` pushed to `origin/main` on 2026-10-20.

- Follow-up: moved ratio and discount-expiry labels into table headers for tabular pricing, with values in each group's row; expression pricing tables show them as columns before input/output prices, with values in each tier row.

## 2026-10-19 - Expand local pricing mock catalog

- Local reason: the local preview needed representative model-square data so the standalone model pages could be reviewed without a production backend.
- Integrated: expanded `web/default/mock/server.mjs` with additional vendors, model metadata, available vendor bindings, group multipliers, RPM/TPM/RPD limits, and complete catalog response fields. The mock catalog now covers chat, reasoning, embedding, image, and video models with 35 entries including deterministic variants.
- Preserved: mock-only behavior, production API responses, real pricing calculations, and unrelated worktree changes remain unchanged.
- Validation: `node --check mock/server.mjs`, mock API verification (35 models and 9 vendors), browser verification of populated model cards, a rich `gpt-4.1` detail page, API code samples, and RPM/TPM/RPD limits, `git diff --check`, and `bun run build` passed.
- Commit/push: local preview changes are pending commit and push.

## 2026-10-19 - Move model metadata into the detail header

- Local reason: the standalone model page kept context, max output, knowledge cutoff, release metadata, and modality/capability blocks separated below the header, while the intended catalog layout presents the key model facts directly below the description.
- Integrated: replaced the old standalone quick-stat and capability sections with two compact metadata cards under the model description: icon-based input/output modalities, and context/max-output limits. Removed release-date and price summary fields because those values are not part of the maintained model metadata and the full pricing table remains below.
- Preserved: the pricing tables, API/performance tabs, backend model metadata, modality accessibility labels, and unrelated worktree changes remain unchanged.
- Validation: `bun run build` in `web/default`, local mock browser verification of `/pricing/gpt-4.1`, and `git diff --check` passed. The live backend preview still depends on a running backend; mock data was used for the visual check.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Simplify model metadata card labels

- Local reason: the combined context/max-output card repeated its two field labels in a redundant card-level heading.
- Integrated: removed the redundant card-level heading while retaining the individual context and maximum-output labels.
- Preserved: the two-card layout, modality icons, values, accessibility labels, and all pricing/detail behavior remain unchanged.
- Validation: `bunx oxfmt --check` and `git diff --check` passed; local browser verification remains on `/pricing/gpt-4.1`.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Align model metadata cards

- Local reason: removing the combined heading left the context/max-output content vertically tighter than the modality card.
- Integrated: added a matching metric-row height and vertical alignment so the two cards share the same visual rhythm without restoring the removed heading.
- Preserved: labels, modality icons, values, accessibility text, and all other model detail behavior remain unchanged.
- Validation: `bun run build`, `bunx oxfmt --check`, local browser screenshot verification, and `git diff --check` passed.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Add spacing between metadata labels and values

- Local reason: the context and maximum-output values sat too close to their labels, making their vertical position look unlike the modality icons beside them.
- Integrated: added a small value offset beneath both right-card labels so the numeric row aligns with the visual center of the modality icon row.
- Preserved: the two-card layout, labels, values, modality icons, and all other model detail behavior remain unchanged.
- Validation: targeted formatting and `git diff --check` passed; the existing local preview remains available for visual verification.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Fine-tune metadata value alignment

- Local reason: the context and maximum-output values still sat slightly high compared with the modality icon row.
- Integrated: increased the value offset beneath both right-card labels by one spacing step.
- Preserved: card dimensions, labels, modality icons, and all other model detail behavior remain unchanged.
- Validation: targeted formatting and `git diff --check` passed; local browser verification follows the adjustment.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Remove overview performance summary

- Local reason: the overview page's TPS, average latency, and success-rate row was not needed in the compact model detail layout and duplicated the dedicated performance tab.
- Integrated: removed the overview performance summary and its query/formatting helpers while retaining the performance tab and detailed performance view.
- Preserved: model metadata cards, pricing, API details, performance tab behavior, and backend data remain unchanged.
- Validation: `bunx oxfmt --check src/features/pricing/components/model-details.tsx`, `bun run build`, local browser verification of `/pricing/gpt-4.1`, and `git diff --check` passed.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Remove redundant model metadata section

- Local reason: the standalone detail page repeated provider, type, group, endpoint, tag, and parameter metadata in a separate bottom section after the header already presents the key model facts.
- Integrated: removed the redundant bottom model metadata section and its unused display helpers.
- Preserved: model description, modality icons, context/max-output values, pricing, performance, API tabs, and backend data remain unchanged.
- Validation: `bun run build`, targeted `bunx oxfmt --check`, local browser verification, and `git diff --check` passed.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Consolidate model pricing into group pricing

- Local reason: the standalone model page repeated base pricing above the group pricing section, while video resolution prices, task plugin prices, and conditional peak/off-peak multipliers needed to stay visible after the duplicate section was removed.
- Integrated: removed the overview base-price block; standard prices remain in the group table, video resolution and audio surcharge prices render inside each group, task/plugin pricing renders inside each group, and dynamic request-condition multipliers render beneath the matching group tier table.
- Preserved: existing billing calculations, group ratios, expiry display, pricing units, API/performance tabs, and the raw-expression fallback remain unchanged.
- Mock data: added `deepseek-v4-flash` with weekday/time peak rules and `type-safe-demo` with TypeSafe and Quality Check task plugin variants for local preview validation.
- Validation: `node --check mock/server.mjs`, `bunx oxfmt --check`, `bun run build`, `git diff --check`, and browser checks for normal, video, peak/off-peak, and task-plugin model detail pages passed.
- Commit/push: local source changes are pending commit and push.

## 2026-10-19 - Add selectable dynamic pricing periods

- Local reason: dynamic model details showed request-condition multipliers as a separate list, while the displayed tier prices stayed at the off-peak base even when a peak condition was selected for review.
- Integrated: dynamic group pricing now exposes a per-group billing-period selector with an off-peak base option and one option for each parsed request rule. Selecting a rule applies its multiplier to the displayed input, output, cache-read, cache-write, and other tier prices. The duplicate conditional-multiplier list was removed from the model detail page; usage-log detail rendering keeps its existing matched-rule breakdown.
- Preserved: this is display-only and does not change server-side expression evaluation or billing, and standard, video, task-plugin, and special-expression pricing paths remain unchanged. Added localized labels for the new selector.
- Validation: targeted Oxfmt checks, `bun run build` in `web/default`, mock browser verification of the default and peak prices for `deepseek-v4-flash-mock-09`, and `git diff --check` are complete. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Make dynamic pricing period selection global

- Local reason: the first selectable dynamic-pricing implementation repeated the period selector inside every group card, and the overview card retained a redundant top-level pricing heading.
- Integrated: moved the single billing-period selector beside `Pricing by Group`, shared its selected multiplier across every dynamic group, removed the per-group selectors, and removed the redundant `Pricing` heading above the section.
- Preserved: idle/peak display-only behavior, actual server-side billing, non-dynamic pricing, video pricing, task-plugin pricing, and usage-log condition details remain unchanged.
- Validation: targeted formatting, `bun run build` in `web/default`, mock browser verification of the global selector and synchronized peak prices, and `git diff --check` are complete. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Reuse the global selector for video resolutions

- Local reason: video models use resolution tiers such as 720p and 1080p rather than peak/off-peak request conditions, but their detail page still expanded every resolution below each group.
- Integrated: the shared selector now accepts model-specific condition options. Dynamic token models keep the billing-period selector, while per-request video models expose a global resolution selector and show only the selected resolution price inside every group. The audio-generation surcharge remains visible as a separate fixed request charge.
- Preserved: video group ratios, recharge-price formatting, task-plugin pricing, dynamic expression billing, and all server-side billing behavior remain unchanged.
- Validation: targeted formatting, `bun run build` in `web/default`, mock browser verification of the video selector and selected-resolution display, and `git diff --check` completed successfully. Backend tests are not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Present video pricing as a group table

- Local reason: video model pricing needed to keep the global resolution selector while matching the compact group-pricing table layout used by the reference design.
- Integrated: replaced the per-group video pricing cards with one table containing group, ratio, expiration time, the selected resolution price, and the audio-generation surcharge when configured. The resolution selector remains global and updates the resolution column header and values.
- Preserved: server-side billing, resolution-tier calculations, audio surcharge calculations, recharge-price formatting, group expiry display, and all non-video pricing paths remain unchanged.
- Validation: `bunx oxfmt --check src/features/pricing/components/model-details.tsx`, `bun run build` in `web/default`, and `git diff --check` passed. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Rename the video pricing column

- Local reason: the video pricing table column should describe the priced content as video output rather than repeat the selected resolution in its heading.
- Integrated: renamed the video price column to the localized `Video output` label while keeping the resolution selector and selected-resolution price behavior unchanged.
- Preserved: table structure, resolution switching, audio surcharge, group pricing, and all non-video pricing paths remain unchanged.
- Validation: targeted formatting, `bun run build` in `web/default`, and `git diff --check` completed successfully. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Reuse resolution pricing for image expressions

- Local reason: image-generation models using `param("resolution")` tier expressions should present the same compact selectable pricing layout as video models.
- Integrated: detected image-generation expressions with fixed resolution tiers, added a global resolution selector, and rendered a group table with ratio, expiration time, and a localized `Image output` price shown per image. Added a local `seedream-4.0` mock using 1K/2K/4K tiers for preview verification.
- Preserved: expression evaluation and billing remain server-side, fallback tiers remain supported, video pricing keeps its `Video output` label, and ordinary dynamic/text models keep their existing tier tables and billing-period selector.
- Validation: `bunx oxfmt --check`, `node --check mock/server.mjs`, `bun run build` in `web/default`, `git diff --check`, and local browser verification of `seedream-4.0` passed. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Add a JEV 1.14 mock model

- Local reason: the local model catalog needed a representative JEV model to review the TypeSafe plugin pricing flow.
- Integrated: added `jev-1.14` to the mock catalog with Alibaba Cloud, Tencent Cloud, and OpenRouter vendor bindings, OpenAI-compatible endpoint metadata, model limits, and a TypeSafe usage-based plugin variant with a validation example.
- Preserved: production model data, server-side plugin billing, existing `type-safe-demo`, and all unrelated mock catalog entries remain unchanged.
- Validation: `node --check mock/server.mjs`, `git diff --check`, and local browser verification of `/pricing/jev-1.14` passed. The detail page showed group prices and TypeSafe task pricing for both available groups.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Display simple TypeSafe pricing as input/output columns

- Local reason: JEV models with one simple TypeSafe token-pricing variant duplicated the same information in a separate task card instead of matching the ordinary text-model price table.
- Integrated: simple single-variant plugins containing only `input_tokens` and `output_tokens` now render those prices directly as `Input` and `Output` columns, with group multipliers applied and the shared `1M tokens` unit note. The redundant task card is hidden for this narrow shape; complex or multi-variant plugins retain their detailed task sections.
- Preserved: TypeSafe billing expressions, server-side settlement, group pricing, cache columns for token models, and all other model pricing layouts remain unchanged.
- Validation: `bunx oxfmt --check`, `bun run build` in `web/default`, `git diff --check`, and local browser verification of `/pricing/jev-1.14` passed. Backend tests were not applicable because no backend code changed.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-19 - Match live plugin pricing schemas in the model square

- Local reason: live TypeSafe pricing metadata declares only `input_tokens`, while the local preview fixture had both input and output fields. The model square therefore left JEV models in a task-pricing card, rendered duplicate plugin sections, and could show an empty or zero-valued ordinary price table.
- Changed: simple token task pricing now accepts the fields actually declared by the billing schema and only renders input/output columns that have parsed prices; top-level and plugin task sections with the same billing definition are de-duplicated. No output price is synthesized when the upstream schema does not declare one.
- Preserved: task schemas with non-token fields, unsupported expressions, provider-specific billing differences, group multipliers, and raw task-pricing fallback behavior.
- Validation: targeted Oxfmt, `bun run build`, and `git diff --check` passed. Repository-wide lint remains blocked by pre-existing errors in unrelated files; live provider data still requires deployment for end-to-end verification.
- Commit/push: pending.

- Follow-up: production TypeSafe responses may expose a plugin variant with an omitted or `ratio` billing mode while still carrying a usable token expression. The simple token-table adapter now selects any variant with a non-empty expression and falls back to the model expression, so JEV uses the ordinary input/output layout instead of the task card.

- Follow-up: the detail view still entered the generic dynamic-expression branch before the simple token table, and task token coefficients were divided by one million twice during formatting. Simple token expressions now use the ordinary group table, model-level pricing is preferred over plugin metadata when both exist, and parsed token coefficients display as their configured USD/1M value.

- Follow-up: task token prices are stored as USD/1M; the simple detail table now also applies the selected 1K/1M display unit divisor, so both marketplace cards and detail pages remain consistent when the unit filter changes.

- Follow-up: the conditional task-display fallback had a second token-unit convention and produced values such as `$0.000001 / token`. Its parsed token coefficients now use the same USD/1M convention as canonical expressions, and the generic task table labels that unit explicitly.

- Follow-up: local pricing fixtures now use the documented scaled token-expression form and include a model-level JEV expression (`0.042 / 1M input tokens`) so the detail-page path is exercised against the same shape as the production configuration.

- Follow-up: detail-page task pricing now pairs a model-level expression with a plugin-provided usage schema when the backend exposes those metadata fields separately. This prevents fallback to legacy model ratios while the marketplace card already shows the expression price.

- Follow-up: task usage fields can be split across multiple plugin variants, so detail pricing now merges model and plugin schemas before parsing the model-level expression; individual plugin expressions retain their own fields with model metadata as fallback.

- Follow-up: model details now prioritize a recognized task-token expression over legacy token-ratio columns. This keeps detail-page prices consistent with marketplace cards for models such as JEV whose expression declares only input-token pricing.

## 2026-10-19 - Fix task token price in model details

- Local reason: the model card rendered JEV's task usage expression, but the details table prioritized the legacy token-ratio branch whenever `quota_type` marked the model token-based. The expression's input price was therefore replaced by legacy input/output prices.
- Changed: detail pricing now uses recognized task-token expression fields before legacy ratio columns, preserving the configured group multiplier and omitting output when the expression has no output-token price. When usage schema fields are split across plugin variants, the model-level expression is parsed against the merged schema.
- Preserved: model-card pricing, backend billing and settlement, plugin-specific task tables, legacy ratio pricing for models without a recognized simple task-token expression, and unrelated project data.
- Validation: `bun run build`, `bunx oxfmt --check web/default/src/features/pricing/components/model-details.tsx`, and `git diff --check` passed. No live production API/config was accessed; visual confirmation is limited to the supplied screenshots and equivalent local pricing fixture.
- Commit and push: implemented in `f55ecd17d`, pushed to `origin/main` on 2026-10-20.

## 2026-10-18 - Open model details as standalone pricing pages

- Local reason: the Model Square opened model details in a side drawer even though the application already had a full-page model detail route.
- Integrated: catalog and classic card/table clicks now navigate to `/pricing/$modelId`; the duplicate drawer rendering was removed from both list views, and the existing full-page detail page is reused.
- Preserved: the existing model detail sections, pricing data, filters, navigation behavior, and unrelated worktree changes.
- Validation: targeted Oxfmt checks, `bun run build` in `web/default`, mock-data browser verification of card navigation, detail rendering, detail-page return, browser-history return, and `git diff --check` passed. The live backend preview returned 504 for `/api/pricing` because no backend was running locally; a mock API preview was used for the interaction check.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-18 - Remove supported-parameters table from model API details

- Local reason: the API tab exposed a long generated supported-parameters table that was not needed in the model detail view.
- Integrated: removed the supported-parameters section and its unused rendering helpers; code samples, authentication guidance, and rate-limit information remain available.
- Preserved: endpoint selection, copyable request examples, model/API data, translations, and unrelated worktree changes.
- Validation: targeted Oxfmt check, `bun run build` in `web/default`, mock-data browser verification of the API tab, and `git diff --check` passed. The live backend preview still depends on a running backend; the mock API preview was used for the interaction check.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-18 - Consolidate model capability and modality details

- Local reason: the standalone model page showed the same input/output modality information in both the quick-stat `Modalities` block and the `Capabilities / Supported modalities` section.
- Integrated: removed the duplicate modality summary. The capability section shows only the input/output modality cards and capability pills, while the quick-stat grid keeps context, maximum output, knowledge cutoff, and release metadata.
- Preserved: model capability data, modality translations, pricing, API/performance tabs, the existing standalone route, and unrelated worktree changes.
- Validation: targeted Oxfmt check, `bun run build` in `web/default`, mock-data browser verification, and `git diff --check` passed. The live backend preview still depends on a running backend; the mock API preview was used for the interaction check.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-18 - Link model detail rate limits to real RPM/TPM/RPD settings

- Local reason: the standalone model API detail page displayed deterministic mock rate limits, while the administrator setting only exposed a shared request window and successful-request count.
- Integrated: added independent RPM, TPM, and RPD settings with zero meaning unlimited; group settings now accept `{ "rpm": ..., "tpm": ..., "rpd": ... }` and continue reading the legacy two-item array format during migration. `/api/pricing` now includes visible group limits, and the model detail page renders those values or `Unlimited` instead of generated mock data. The new middleware applies one-minute RPM, one-day RPD, and token-window TPM limits per user/token subject and group; TPM records gateway usage after the response and checks the existing window before dispatch. Saving the new settings clears legacy window options.
- Preserved: disabled rate limiting remains unlimited in public pricing, existing legacy options remain readable until the new settings are saved, group visibility filtering and model-level pricing behavior remain unchanged, and all unrelated worktree changes remain untouched.
- Validation: frontend `bun run build`, targeted Oxfmt checks, JSON locale validation, and `git diff --check` passed. Go tests and gofmt could not run because Go is unavailable in the local shell; CI backend compilation and tests remain required.
- Commit/push: local source changes are pending commit; GitHub push was not requested.

## 2026-10-18 - Fix CI build for model rate-limit middleware

- Local reason: the first GitHub Actions image build failed because the rate-limit middleware passed a nonexistent `check.amount` field to the fixed-window helpers.
- Integrated: use the loop-local request amount for RPM/RPD checks and the zero-amount TPM pre-check, matching the intended runtime behavior.
- Preserved: rate-limit windows, Redis and in-memory storage, TPM post-response accounting, and all unrelated worktree changes remain unchanged.
- Validation: `git diff --check` passed; local Go validation remains unavailable because the Go toolchain is not installed. GitHub Actions is required to verify the Docker build and backend compilation.
- Commit/push: fix is pending commit and push.

## 2026-10-17 - Complete model-card cache pricing display

- Local reason: model plaza cards showed dynamic cache-read prices without discount styling and omitted cache-write prices, leaving cache-aware models with an incomplete compact price summary.
- Changed: model cards now show input, output, cache-read, and cache-write prices when available; cache-write display falls back to the 1-hour cache price when no generic cache-write price exists, and discounted cache prices use the existing green emphasis.
- Preserved: billing expressions, model-detail pricing tables, pricing columns, non-cache price formatting, protected project identifiers, and unrelated worktree files.
- Validation: targeted Oxfmt, frontend production build, and `git diff --check` are required; no backend code or billing behavior changed.
- Commit/push: source commit `520b278dd` (`fix(pricing): complete cache pricing display`); pushed to `origin/main`.

## 2026-10-17 - Restore peak/off-peak usage-log labels

- Local reason: the latest pricing UI sync used the recorded `base` tier before checking request-rule traces, so DeepSeek-style peak/off-peak logs displayed `Dynamic Pricing · base` instead of the prior peak match or off-peak fallback label.
- Changed: compact usage-log rows and detail billing summaries now prioritize matched request-rule multipliers, show `Base tier / off-peak fallback` only when request rules exist and all are unmatched, and retain the recorded tier for ambiguous logs.
- Preserved: billing calculations, request-rule traces, detailed pricing tables, flat-expression handling, protected project identifiers, and unrelated worktree files.
- Validation: targeted frontend formatting, production build, and `git diff --check` are required; no backend code or billing behavior changed.
- Commit/push: source commit `520b278dd` (`fix(pricing): complete cache pricing display`); pushed to `origin/main`.

## 2026-10-17 - Restrict public pricing data to display-safe fields

- Local reason: the public `/api/pricing` response exposed executable billing expressions, task-plugin schemas and examples, hidden group configuration, group-model expiry data, and unrelated supplier records even though the pricing page is intentionally public.
- Integrated: anonymous requests now receive only the default public group; authenticated requests receive only their usable groups. Model group ratios, enabled groups, auto groups, and suppliers are filtered to the visible catalogue. Executable billing expressions and administrator-only billing metadata are removed from the public response and replaced with a derived `billing_summary` containing only display rates and coarse request/usage markers. The default frontend renders this summary without attempting to parse or show the private expression. Administrator requests keep the original editor metadata so the system-settings model pricing screen continues to work.
- Already present: public model names, base price fields, visible supplier metadata, supported endpoints, dynamic pricing cards, and the actual server-side billing expression execution path remain available. Existing internal/admin responses are unchanged.
- Deferred: task-plugin pricing breakdowns cannot show plugin-specific conditions on the public page without exposing their schema; the public summary marks usage-based pricing instead. A Go test run was not possible because the local shell has no Go toolchain.
- Preserved: all unrelated Friends Hub, Image Playground, Wallet, endpoint drawer, locale, script, generated, and upstream-sync changes; protected project identifiers remain unchanged.
- Validation: `bun run build` in `web/default` passed; targeted Oxfmt completed; targeted Oxlint reports only pre-existing pricing-file warnings; `git diff --check` passed. Added model and controller regression tests for summary probing and internal-field removal; they require CI Go tooling to execute.
- Commit/push: source commits `57c48384b` (`feat(pricing): sanitize public pricing response`) and `c4856065b` (`fix(pricing): preserve admin pricing metadata`), plus log commit `dba82ec36`, are pushed to `origin/main`.

## 2026-10-17 - Fix Waffo Pancake top-up audit logs and success notifications

- Local reason: Waffo Pancake top-ups were written with the generic log helper, so their detail view lacked the normal top-up audit fields; the success-email webhook path also did not include Waffo Pancake.
- Integrated: Waffo Pancake webhook processing now records server IP, callback IP, payment method, callback payment provider, node name, and version through `RecordTopupLog`. The payment handler reports whether the order was already completed, so Waffo Pancake success emails are sent only for the first successful credit and duplicate webhooks remain idempotent. The email settings copy now lists Waffo Pancake alongside Epay and Stripe, with updated English and Chinese locale keys.
- Preserved: existing quota crediting, referral cashback, invoice handling, member-tier checks, webhook signature and environment validation, and all other payment methods remain unchanged. The legacy single-argument `RechargeWaffoPancake` wrapper remains available for non-webhook callers.
- Validation: `git diff --check`, frontend locale JSON parsing, and `bun run build` in `web/default` passed. The targeted Go regression test was added but Go tooling is unavailable in the current shell; CI Go tests remain required.
- Commit/push: source commit `9e6beb4ac` (`fix(payment): audit and notify Waffo Pancake topups`) and log commit `8b495e543` are pushed to `origin/main`.

## 2026-10-17 - Restore safe public display of dynamic time pricing

- Local reason: the public pricing hardening removed executable `billing_expr` data, but the frontend then lost the display-safe DeepSeek time rules and showed only a generic dynamic-pricing marker.
- Integrated: public pricing summaries now include sanitized time-function conditions, time zones, multipliers, and an opaque marker for non-time conditions. Matched probe multipliers are removed before publishing base rates so the frontend can derive correct ranges such as input `1-2` and output `4-8`. The default frontend consumes these summaries for model cards and detail breakdowns without receiving expressions, parameter paths, headers, or plugin fields.
- Preserved: administrator pricing responses retain the original editor metadata; server-side billing evaluation is unchanged; request and usage conditions remain opaque to public users.
- Validation: `bun run build` in `web/default` passed; the new pricing files no longer add errors to `bun run typecheck` (the command remains blocked by existing missing test dependencies and unrelated type errors); targeted Oxlint reports only pre-existing pricing-file warnings; `git diff --check` passed. Go tests and gofmt were unavailable because Go is not installed in the local shell.
- Commit/push: local commit `eba4cd7d4` (`fix(pricing): restore safe dynamic rule display`); GitHub push not requested in this round.

## 2026-10-17 - Restore original public pricing parsing and limit filtering to visible groups

- Local reason: the public pricing hardening exposed a derived `billing_summary`, which caused image, video, task-plugin, and other non-standard expressions to lose their original frontend parsing and appear as the same generic dynamic-pricing state.
- Integrated: restored the original pricing payload and frontend expression parsing. `/api/pricing` now filters only user-inaccessible groups, group ratios, model-group ratios, model-group expiry data, and enabled-group lists; it no longer replaces billing expressions with a public summary. Removed the temporary public-summary model, tests, types, and rendering branches.
- Preserved: server-side billing evaluation, model-specific image/video/task pricing, supplier metadata, auto groups, administrator pricing metadata, and all unrelated local worktree changes remain unchanged.
- Validation: `bun run build` in `web/default`, targeted `oxfmt --check`, and `git diff --check` passed. Go tests/gofmt require CI because Go is unavailable in the local shell.
- Commit/push: pending local commit; GitHub push not requested in this round.

## 2026-10-17 - Complete cache pricing rows on model plaza cards

- Local reason: the model plaza uses `CatalogModelCard` in `web/default/src/features/pricing/index.tsx`; the earlier cache-row change targeted a different card component, so cache write was omitted and discounted cache read was not highlighted in the visible catalogue.
- Integrated: catalog price rows now carry cache read and cache write values for both tiered-expression and legacy token pricing. Cache write falls back to the one-hour cache-create tier when that is the available expression field. For dynamic expressions, the green state is derived from the cache-to-input unit-price ratio (the expression equivalent of `cache_ratio`); legacy fields continue to use their explicit ratio values. The visible card renders the cache write row alongside input, output, and cache read.
- Preserved: billing calculations, detail drawer pricing, backend pricing payloads, and all unrelated worktree changes remain unchanged.
- Validation: `bun run build` in `web/default`, `bunx oxfmt --check src/features/pricing/index.tsx`, and `git diff --check` passed; targeted Oxlint still reports only the file's pre-existing warnings.
- Commit/push: source commit `fb5a04009` and log commit `b843b2904` were pushed to GitHub `origin/main`.

## 2026-10-17 - Match cache price color to model discount state

- Local reason: cache read/write prices were colored green from their own cache ratio or from comparison with input price, while input/output prices use the selected model/group discount state. This made normal-price models appear to have discounted cache pricing.
- Integrated: cache read and cache write rows in the visible `CatalogModelCard` now use the same `hasDiscount` state as input/output. Removed separate cache-ratio and cache-to-input color decisions; cache price values and billing are unchanged.
- Preserved: price formatting, expression parsing, cache write fallback, detail views, backend billing, and unrelated worktree changes.
- Validation: `bun run build` in `web/default`, `bunx oxfmt --check src/features/pricing/index.tsx`, and `git diff --check` passed. No billing or backend code changed.
- Commit/push: source commit `d24cfab10` was pushed to GitHub `origin/main`; this log update is pending commit and push.

## 2026-10-17 - Hide deleted and disabled vendors from model displays

- Local reason: deleted or disabled vendors remained visible in model plaza cards and in the administrator model editor because pricing and model metadata did not apply vendor status filtering consistently.
- Integrated: pricing data now exposes only enabled vendors and clears the legacy primary vendor fallback when none are available. Administrator model metadata and the vendor selector filter disabled vendors. Vendor deletion removes model-vendor bindings in the same transaction as the vendor soft delete; vendor create/update/delete paths refresh pricing data, and the frontend invalidates the pricing query after deletion.
- Preserved: disabled vendors remain stored with their historical bindings so re-enabling restores configuration; channel and billing behavior is unchanged; all unrelated local worktree changes remain untouched.
- Validation: added SQLite-backed regression coverage for enabled-vendor filtering and model-vendor binding cleanup, plus a pure filtering test. Go tests and gofmt could not run because Go is unavailable in the local shell; frontend validation was not rerun because this change has no frontend build logic beyond query invalidation. `git diff --check` remains required before commit.
- Commit/push: local changes are pending commit and push.

## 2026-10-17 - Add price-priority routing for Auto API keys

- Local reason: Auto group order always followed the configured list, even when the same model had different effective group or model-specific multipliers in those groups.
- Integrated: API keys now persist an optional `price` Auto route strategy, including in Redis token snapshots. When enabled, Auto candidates are stably sorted by the effective user-group multiplier multiplied by the selected group's model multiplier; ties retain the configured Auto order. Channel affinity selection uses the same ordering. The key editor exposes this as the mutually exclusive-ready `Routing Strategy` switch with the `Price priority` option; non-Auto keys clear the strategy.
- Preserved: the default strategy remains the existing configured order, cross-group retry behavior is unchanged, billing still uses the group actually selected, and dynamic expression/task pricing is not guessed during routing.
- Validation: added a service regression test for stable price ordering and fallback behavior. `git diff --check` and frontend build/type checks are pending; Go tests and gofmt require a Go toolchain that is unavailable in this shell.
- Commit/push: local changes are pending commit and push.

## 2026-10-16 - Sync dynamic pricing and model plaza fixes

- Upstream commits: `fc08b76f0`, `3827fd830`, `c9f7b6208`, and `9948b1ef1`.
- Integrated: usage-log previews now prefer the recorded billing tier when a structured expression cannot be reconstructed; dynamic model cards expose cache-read prices; classic pricing filters sort token models by input/output price and request models/tasks by their effective request price; the default catalog now offers the same input/output/per-request sorting and includes cache-read values in dynamic price rows; model pricing conversion accepts endpoint metadata as either a route map or a declared endpoint array, with whitespace normalization and regression coverage.
- Preserved: existing peak/off-peak range display, detailed pricing drawers, raw-expression fallback, task usage tables, provider-specific billing semantics, legacy price sort query compatibility, protected project identifiers, and unrelated worktree files.
- Validation: `bun run build` passed; targeted Oxfmt and `git diff --check` passed; all default locale JSON files parsed successfully. `bun run typecheck` remains blocked by pre-existing missing test dependencies and unrelated type errors. Go tests could not run because the Go toolchain is unavailable in this environment.
- Result: source commit `e58595a1b` (`feat(upstream): sync pricing and model square updates`); not pushed to GitHub.

## 2026-10-16 - Default each protocol card to its first endpoint

- Local reason: endpoint selection was global, so only one protocol card could appear selected and the model-list routes appeared before the primary request routes.
- Integrated: each protocol card now maintains its own selected endpoint and defaults to its first listed route; the selected route controls that card's API address and copy action. OpenAI and Gemini model-list endpoints are listed last, while the active endpoint used by latency and open actions still follows the most recently clicked route.
- Preserved: service-node selection, endpoint highlighting, dynamic addresses, all protocol routes, and unrelated worktree changes.
- Validation: targeted Oxlint passed; `bun run build` in `web/default` passed; all seven locale JSON files parsed successfully; `git diff --check` passed.
- Commit/push: pending source commit and push.

## 2026-10-16 - Sync upstream rate limits, Claude billing, Sub2API balance, and regex conditions

- Upstream commits: `45fbb149f` (separate model rate-limit counters by user group), `1b63c28dc` (preserve explicit Claude zero usage and cache-only billing), `63cecab82` (Sub2API balance queries), and `04c597bf6` (regex conditions for advanced parameter overrides).
- Integrated: model request rate-limit handlers now accept a stable subject key; users in groups with an independent limit are counted by `user_id:group`, while groups without an independent limit continue to share the user-level counter. Claude stream finalization now treats cache-only input and refusal-with-zero-output as valid upstream usage, and Claude cache tokens keep zero-token requests billable. Sub2API channels now query `/v1/usage`, prefer `remaining` over `balance`, reject invalid keys and unrestricted sentinel balances, and persist the reported balance. Advanced parameter override conditions now support a cached `regex` comparison mode in the backend and a string-preserving Regex option in the default frontend editor.
- Already present: local Redis/memory reservation behavior, Claude message-delta patching, built-in tool surcharge accounting, dynamic billing and quota saturation handling, existing regex replacement operations, prune-object editors, and all existing channel balance adapters were preserved.
- Deferred: upstream-only relaykit tool-use estimation fields were not copied because the local Claude response type does not expose them; local tool surcharge accounting remains the source of truth. The upstream frontend test suite for the newer `web/src` tree was not copied verbatim because this repository uses the customized `web/default` editor.
- Preserved: protected project identifiers, existing payment/auth/wallet/Friends Hub changes, and unrelated untracked worktree files.
- Validation: `bun run build` in `web/default` passed; targeted Oxfmt and `git diff --check` passed. `bun run typecheck` remains blocked by pre-existing missing test dependencies and unrelated model/settings, redemption-code, and wallet type errors; it reported no error in the changed parameter override editor. Targeted Oxlint still reports pre-existing style violations in that customized editor. Go tests could not run because the Go toolchain is unavailable in the current shell.
- Commit/push: local commit `9bae123e4` (`feat(upstream): sync rate limit billing and override updates`); not pushed yet.

## 2026-10-16 - Sync token quota queries, request errors, Claude passthrough, and console fixes

- Upstream commits: `7de10f2c6` (API key owner quota queries and New API balance), `ef60ef27f`/`d10eafb57` (retain request-body causes and return 413 for oversized bodies), `767a82b87` (Claude thinking block binding and repeated beta headers), `a0bf6a8a4` (Vertex API Key project ID), `718a4e7f9` (Vertex multi-region hosts), `19d435e7f` (targeted upstream-address masking), `908f94d65` (permission-filtered command menu), and `c9179d38b` (Playground reasoning field).
- Integrated: API keys can opt into exposing owner quota through `/api/usage/token/`; new keys and registration tokens enable it by default while existing keys remain disabled, with Redis cache compatibility, IP allowlist enforcement, and New API channel balance conversion. Request-body read failures now remain available to later readers and oversized bodies use 413 on relay and task-plugin paths. Claude thinking retains `block_binding` and unknown controls, and all `anthropic-beta` values are forwarded, including Bedrock conversion. Vertex API Key channels accept `project_id` and use the correct US/EU multi-region hosts. Error masking now preserves unrelated public addresses while masking configured custom origins, Advanced Custom targets, and proxy origins. Console search uses the same role/sidebar filtering as navigation, and Playground accepts `reasoning` in stream and non-stream responses.
- Already present: Claude cache-only and explicit-zero usage billing, local rate-limit reservation behavior, dynamic billing, plugin billing, existing wallet/Friends Hub/Image Playground/Command Menu changes, and protected project identifiers were preserved.
- Deferred/skipped: upstream-only relaykit tool-use estimation fields, dependency-only updates, dashboard label styling, and unrelated generated or untracked worktree artifacts were not imported.
- Validation: `bun run build` passed in `web/default`; focused Bun tests for Playground reasoning and API key form mapping passed (11 tests); all seven locale JSON files parsed; `git diff --check` passed. Go tests and `gofmt` could not run because the local shell has no Go toolchain. CI remains required for backend compilation and cross-database tests.
- Commit/push: local source commit `9238cfe58` (`feat(upstream): sync token quota, relay and console fixes`); GitHub push intentionally not performed in this round.

## 2026-10-16 - Fix regression CI compile and formatting failures

- Local reason: the regression workflow reported an undefined `MsgAuthTokenIPNotAllowed`, an OpenAI test initializer using the removed `RelayInfo.ChannelType` field, and an unformatted `relay/common/relay_info.go` field block.
- Integrated: added the IP allowlist error key and English, Simplified Chinese, and Traditional Chinese translations; removed the invalid test field/import; aligned the `RelayInfo` fields to gofmt output.
- Preserved: no runtime behavior beyond making the existing IP allowlist error translatable; no unrelated worktree artifacts were staged.
- Validation: `git diff --check` passed and source references were checked with `rg`. Go tests and `gofmt` could not run locally because the Go toolchain is unavailable; GitHub Actions must verify backend compilation and formatting.
- Commit/push: source fix committed as `74858e383` (`fix: resolve upstream regression CI failures`); this log entry was recorded in `b27bd6d62`; GitHub push not yet performed.

## 2026-10-16 - Fix image build compiler failure in token IP rejection

- Local reason: the image build failed because `middleware/auth.go` called a nonexistent `common.ApiErrorStatus` helper.
- Integrated: use the existing Gin JSON response path with HTTP 403 and abort the request after a token IP allowlist mismatch.
- Preserved: the translated error message and token read-only authorization behavior remain unchanged.
- Validation: `git diff --check` passed and repository search confirms no remaining `ApiErrorStatus` call. Go build and gofmt require CI because the local shell has no Go toolchain.
- Commit/push: local commit `8d7d77202` (`fix: use existing token IP error response`); GitHub push not yet performed.

## 2026-10-16 - Fix image build compiler failure in token quota logging

- Local reason: the image build reported `controller/token.go` calling the nonexistent `common.LogText` helper.
- Integrated: replaced it with the existing `fmt.Sprintf` formatting already supported by the file.
- Preserved: quota lookup, error handling, and log message content remain unchanged.
- Validation: repository search confirms no remaining `common.LogText` reference and `git diff --check` passes. Go build and gofmt require CI because the local shell has no Go toolchain.
- Commit/push: local commit `4f0660cd9` (`fix: use fmt for token quota error logging`); GitHub push not yet performed.

## 2026-10-16 - Complete API key Auto group translations

- Local reason: the API key create/edit drawer rendered newly added Auto group labels in Chinese on the English locale, while the same keys were missing from French, Japanese, Russian, Vietnamese, and Traditional Chinese locales.
- Integrated: corrected the English values and added translations for the Auto group order, description, selection count, reorder actions, restore/add controls, empty states, and validation text in all seven frontend locales.
- Preserved: API key form behavior, payload mapping, and Auto group ordering logic are unchanged.
- Validation: 14 API key/Auto group tests passed; frontend production build passed; all seven locale JSON files parsed; all required translation keys are present; Oxfmt and `git diff --check` passed.
- Commit/push: local commit `3f8460000` (`fix(i18n): localize API key auto group editor`); GitHub push not performed in this round.

## 2026-10-16 - Add API key endpoint selector

- Local reason: API key users needed a direct way to choose a configured service node, protocol, and endpoint when integrating with the gateway.
- Integrated: added a View Endpoints action beside Create API Key; the right-side drawer reuses configured API Info nodes, supports OpenAI-compatible, Anthropic, Gemini, and Decision Model (`POST /v1/systemone`) protocols, generates the selected full URL, and provides copy, latency check, documentation, and open actions. Added translations for all seven frontend locales.
- Already present: existing API Info node configuration, dashboard latency checks, API key creation/editing, and TypeSafe plugin routing remain unchanged.
- Deferred: protocol availability is presented from the gateway's static route contract; the drawer does not make authenticated test requests or dynamically inspect plugin declarations.
- Preserved: protected project identifiers, unrelated local worktree changes, and all existing API key behavior.
- Validation: frontend production build passed; targeted Oxlint passed; all seven locale JSON files parsed; `git diff --check` passed. Full frontend typecheck remains blocked by pre-existing missing test dependencies and unrelated type errors.
- Commit/push: source commit `934ec93fe` (`feat(keys): add endpoint selector drawer`) and log update commit `eadb87ae9` are pushed to GitHub `main`.

## 2026-10-16 - Redesign API key endpoint drawer as protocol cards

- Local reason: the endpoint drawer needed to present the available integrations in a scannable layout matching the API reference style, instead of hiding protocol and endpoint choices behind selectors.
- Integrated: replaced the protocol/endpoint selector layout with protocol cards that show each protocol description, Base URL, copy action, and a responsive two-column endpoint list; clicking an endpoint updates the selected full URL, highlights the endpoint, and keeps copy, latency, open, and documentation actions available. The service-node selector remains available when multiple configured nodes exist, and the Decision Model `POST /v1/systemone` endpoint remains included.
- Already present: API Info node fallback, OpenAI-compatible, Anthropic, Gemini, and TypeSafe endpoint definitions, API key authorization guidance, and all existing endpoint actions remain functional.
- Deferred: protocol cards continue to use the gateway's static route contract; authenticated endpoint probing and dynamic plugin discovery remain outside this drawer.
- Preserved: protected project identifiers and unrelated worktree changes, including Friends Hub, Image Playground, pricing, Wallet, logs, scripts, and generated locale artifacts.
- Validation: `bun run build` in `web/default` passed; the seven locale JSON files parsed successfully; targeted Oxlint and `git diff --check` passed.
- Commit/push: local commit `f761f8672` (`feat(keys): redesign endpoint drawer cards`); GitHub push not performed in this round.

## 2026-10-16 - Show the selected endpoint inside its protocol card

- Local reason: the drawer repeated the selected endpoint in a top summary block, forcing users to scroll back up after choosing an endpoint.
- Integrated: removed the duplicate top summary and made each protocol card's API Address dynamic; the active protocol card now shows and copies the selected full endpoint URL, while other cards continue to show their base URL. Endpoint actions continue to use the same selected URL.
- Preserved: endpoint selection, highlighting, multi-node selection, latency checks, open/documentation actions, all four protocol groups, and unrelated worktree changes.
- Validation: `bun run build` in `web/default` passed; targeted Oxlint passed; all seven locale JSON files parsed successfully; `git diff --check` passed.
- Commit/push: local commit `a004799d0` (`feat(keys): show dynamic endpoint address`); GitHub push not performed in this round.

## 2026-10-16 - Fix service node selector text truncation

- Local reason: the service node selector used the node URL as its visible value, so long URLs were clipped in the trigger and made the node choice hard to identify.
- Integrated: the selector now shows the configured node name, keeps the full URL available in the hover title and dropdown option, and preserves URL-based selection and endpoint generation.
- Preserved: multi-node selection, node colors, dynamic API addresses, endpoint actions, and unrelated worktree changes.
- Validation: targeted Oxlint passed; `bun run build` in `web/default` passed; locale JSON files remain valid; `git diff --check` passed.
- Commit/push: pending source commit and push.

## 2026-10-15 - Complete official WeChat login and binding flow

- Local reason: official-account scans were recorded by the callback but the browser stopped polling after the shared login limiter returned HTTP 429, and the login response did not persist its dashboard access token. The profile also hid the official WeChat binding entry and the existing dialog was only a placeholder.
- Changed: fixed the sign-in QR copy to always say WeChat, persisted the official-login access token and user id, isolated QR polling into a dedicated configurable limiter with retry handling, and separated login/binding QR scene purposes. Added browser-session-only official WeChat binding QR, polling, and commit endpoints with identity-claim and legacy-column collision checks; replaced the placeholder profile dialog and exposed the binding card when official WeChat is enabled.
- Preserved: legacy external WeChat login and binding routes, affiliate registration handling, existing official-account callback handshake, protected project identifiers, and unrelated worktree files.
- Validation: targeted Oxlint and Oxfmt checks passed; production frontend build passed; `git diff --check` passed. Go formatting/tests were unavailable because the Go toolchain is not installed in this shell. Live verification still requires a configured official account, Redis/database, and deployed callback URL.
- Commit/push: pending source commit and push.

## 2026-10-15 - Fix official WeChat binding build error

- Local reason: the GitHub Actions container build failed because `consumeWeChatOfficialState` returns two values while the binding handler assigned only one.
- Integrated: the binding cleanup call now receives both return values, restoring backend compilation without changing the login or binding behavior.
- Already present: the official WeChat login, QR polling, rate-limit isolation, and account-binding changes from `d73aaaf50` were preserved.
- Deferred: Go tests could not run because the local shell does not have the Go toolchain; GitHub Actions remains the authoritative container build check.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: `git diff --check` passed; the failing call site now matches the function signature.
- Commit/push: pending source commit and push.

## 2026-10-15 - Add TypeSafe jev-1.14 model

- Local reason: TypeSafe upstream added the `jev-1.14` model, but the built-in plugin rejected it as unsupported before a channel request could be sent.
- Integrated: added `jev-1.14` to the TypeSafe model declaration, bumped the built-in plugin version to `1.1.2`, and added decode/upstream mapping fixtures for the new model.
- Already present: `jev-1.13.0`, `jev-latest`, `jev-preview`, `laya`, synchronous SystemOne handling, and channel-provided upstream model mappings remain unchanged.
- Deferred: no separate `jev-1.14.0` alias was added because the requested model identifier is exactly `jev-1.14`.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: Node syntax check, fixture JSON parsing, focused `jev-1.14` decode/upstream mapping assertions, and `git diff --check` passed. Full Go-runtime fixture replay is unavailable because the Go toolchain is not installed locally.
- Commit/push: pending source commit and push.

## 2026-10-14 - Show parameter-based numeric tier prices in the model square

- Local reason: expressions such as `param("resolution") == "1K" ? tier("1K", 68000) : ...` were billed correctly but the model square treated them as unstructured because its display parser only recognized `fixed(...)` request-price leaves.
- Changed: the frontend pricing adapter now recognizes non-negative numeric `tier` leaves as request prices, preserves supported `param`/`header` condition text for tier rows, and exposes the resulting request-price range on model cards and detail views.
- Preserved: backend expression execution, actual billing, request parameter matching, fixed-price syntax, token pricing, and unsupported-expression fallback behavior.
- Validation: parser smoke test returned four request tiers with prices `68000`, `75000`, `80000`, `80000`; production frontend build and `git diff --check` passed. Targeted lint still reports pre-existing errors in `dynamic-pricing-breakdown.tsx` unrelated to this change.
- Commit/push: committed as `fix(pricing): display parameter-based tier prices` and pushed to `origin/main`.

## 2026-10-14 - Accept localized country names in invoice profiles

- Local reason: invoice profile saves rejected a Chinese country name such as `中国`, even though the rest of the profile accepts Chinese text.
- Changed: normalize common Chinese and English country/region names to ISO 3166-1 alpha-2 codes before validation and persistence; the wallet field now accepts names without truncating them and shows localized examples; added a regression test for a Chinese personal invoice profile.
- Preserved: invoice profiles continue to store ISO country codes for Stripe and Waffo Pancake; unknown country values still fail validation, and other payment methods are unaffected.
- Validation: targeted Oxlint for the changed wallet component, locale JSON parsing, and `git diff --check` passed. Backend tests could not run because the Go toolchain is unavailable in this environment.
- Commit/push: not committed or pushed.

## 2026-10-14 - Show Waffo Pancake surcharge without double charging the quote

- Local reason: Waffo Pancake's amount endpoint already returns the final checkout quote including its configured unit-price markup, but the confirmation dialog applied the visible method fee a second time.
- Changed: the quote endpoint now also returns the rounded base amount and surcharge while preserving its existing `data` string contract; the wallet confirmation dialog uses that server-calculated breakdown and keeps the quoted checkout total unchanged. Added a regression test for a $10 base quote with a 5% markup.
- Preserved: actual checkout pricing, payment order settlement, Stripe and other payment-method fee displays remain unchanged.
- Deferred: provider checkout verification still requires the deployed image and configured Pancake credentials; Go regression tests could not run because the Go toolchain is unavailable in this shell.
- Validation: targeted Oxlint for changed frontend files, production build, and `git diff --check` passed. Repository-wide lint and TypeScript checks remain blocked by existing errors in unrelated files (including missing test dependencies); no errors were reported in the changed wallet files.
- Commit/push: committed as `fix: correct Waffo Pancake payment breakdown` and pushed to `origin/main`.

## 2026-10-14 - Fix invoice profile saving for Chinese input

- Local reason: invoice profile saves could fail for Chinese names/addresses because the server counted UTF-8 bytes against character limits; the production site origins were also missing from the CORS allowlist for cross-origin deployments.
- Changed: invoice profile limits now count Unicode characters; added a database round-trip regression case with Chinese name, city, and address; allowed the production apex and `www` origins for credentialed API requests; removed the redundant wallet-card explanation and its unused translations. The wallet now reads invoice data from its dedicated authenticated endpoint instead of the cached self-user object.
- Preserved: invoice profiles remain stored in the database `users.invoice_profile` text column. Login and self-user payloads no longer include invoice data, and the frontend strips any legacy cached copy from localStorage. Existing payment providers and invoice snapshots remain unchanged.
- Deferred: live production save verification requires deploying the updated backend and frontend; the Go toolchain is unavailable in this shell.
- Validation: targeted Oxlint/Oxfmt, all six locale JSON files, the production frontend build, and `git diff --check` passed. Frontend typecheck is blocked by existing missing test dependencies and unrelated type errors; Go tests could not run because the Go toolchain is unavailable in this shell.
- Commit/push: source commit `3528f1b5d` (`fix(wallet): persist invoice profile server-side`) and log commit `a4c1beb90` are confirmed on `origin/main`.

## 2026-10-14 - Add Stripe and Waffo Pancake invoice access

- Local reason: successful Stripe and Waffo Pancake top-ups needed a customer-facing invoice entry in billing history.
- Integrated: Stripe Checkout now requests invoice creation and stores the resulting Invoice ID from the paid Checkout webhook; authenticated users can resolve the Stripe PDF (with hosted invoice fallback) for their own successful order. Waffo Pancake successful orders expose a server-side customer Portal link minted on demand with `purpose: "portal"`, where Pancake provides invoice viewing. Historical orders with an empty `payment_provider` use the existing payment-method fallback. Added owner/admin authorization, per-user rate limiting, no-store/referrer protections, popup-safe invoice navigation, an invoice action in billing history, and translations for all default frontend locales.
- Already present: existing payment checkout flows, webhook crediting, stable Pancake buyer identity, and the ordinary Waffo gateway were preserved.
- Deferred: no upstream commit was involved; Stripe/Pancake live credentials and a paid test order are required to verify provider responses; Go backend tests are unavailable because the local Go toolchain is not installed.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: frontend production build, targeted Oxfmt, JSON locale parsing, and `git diff --check` passed. Targeted Oxlint reports only pre-existing issues in the edited billing-history file. Added a regression test for current and legacy provider detection; Go tests could not run because the Go toolchain is unavailable.
- Commit/push: source commit `49d66e753` (`feat(wallet): expose payment invoices`); the push response reported `origin/main` already at this commit. Follow-up fetch/push verification was blocked by GitHub Schannel TLS handshake failures.

## 2026-10-14 - Save account invoice information for Stripe and Waffo Pancake

- Local reason: users needed reusable personal or company billing details saved in their account and accessible from the wallet before requesting invoices.
- Integrated: added authenticated GET/PUT/DELETE endpoints and a portable text-backed user profile; added the wallet editor and localized it in all six supported frontend languages; Stripe checkout now syncs the saved identity, email, and address to a reusable Stripe Customer and includes a company tax ID as an invoice custom field; Waffo Pancake checkout pre-fills the supported billing fields and buyer email. Payment orders retain a private snapshot of the profile used at checkout.
- Already present: provider-hosted invoice links and the wallet billing history action for Stripe and Waffo Pancake were preserved.
- Deferred: Waffo Pancake does not accept every profile field for prefill, so name and street address remain editable on its hosted cashier; live Stripe/Waffo sandbox verification requires configured provider credentials.
- Preserved: all other payment flows, protected project identifiers, and unrelated untracked worktree files.
- Validation: targeted Oxlint and Oxfmt checks passed; all six locale JSON files parsed successfully; `git diff --check` passed. `go test ./model ./controller` was attempted earlier but package test compilation is blocked by unrelated existing undefined symbols; the Stripe unused import found in that run has been fixed. Go is not available in the current shell for a fresh backend build.
- Commit/push: implementation commit `fd761e8a4` (`feat(wallet): save reusable invoice details`) and log commit `a4fe6c91a` are present on GitHub `main`; confirmed via the GitHub commits API.

## 2026-10-13 - Show official WeChat QR login as a dedicated sign-in view

- Local reason: make official WeChat login consistent with email login by opening a focused view only after the user selects it.
- Changed: added mutually exclusive options/email/WeChat modes on sign-in; the WeChat mode displays the QR code inline with a back action and stops polling when unmounted. The sign-up dialog remains available and shares the same QR view.
- Preserved: existing email login, invitation-code display, official WeChat callback and scan-polling behavior, protected project identifiers, and unrelated worktree changes.
- Deferred: no upstream commit was involved; live WeChat scan verification still requires the configured official account and deployed callback.
- Validation: targeted Oxlint and Oxfmt checks, the production frontend build, and `git diff --check` passed. Full TypeScript checking remains blocked by missing test dependencies and existing errors in unrelated components; the preview browser returned 502 through the environment proxy while a direct localhost request returned 200.
- Commit/push: source commit `d0f5e31dd` (`feat(auth): add official WeChat login`) was pushed to `origin/main`.

## 2026-10-13 - Add official WeChat account login flow

- Local reason: provide a native official-account QR login path so administrators can configure AppID, AppSecret, Token, and account name without deploying the legacy external WeChat code-exchange service.
- Changed: added official WeChat access-token and temporary QR-state handling, signed callback verification, SCAN/subscribe XML processing, polling and login endpoints, configuration options, and the default admin settings UI. Added controller regression tests for signature validation, QR callback state updates, and invalid signatures.
- Preserved: the existing external WeChat server integration and routes, affiliate-code registration handling, protected project identifiers, and unrelated untracked worktree files.
- Deferred: live WeChat platform verification requires a registered and verified official account, callback URL/token configuration, and public HTTPS deployment; automated tests do not call WeChat services.
- Validation: `git diff --check`, locale JSON parsing, Oxfmt checks, and the production frontend build passed. Frontend typecheck remains blocked by pre-existing repository errors outside this change; Go tests are added but could not be run in this workspace because the Go toolchain is unavailable.
- Commit/push: pending source commit and push.

## 2026-10-12 - Add temporary test-user creation script

- Local reason: provide a repeatable way to create large batches of disposable ordinary users for internal load testing.
- Changed: added `bin/create-test-users.ps1`; it calls the existing admin user-create API with role `1`, generates cryptographically random usernames and passwords, writes usernames only, supports resume through the output file, and never prints or persists passwords.
- Preserved: existing user creation API, password hashing, user quotas, invitation behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: PowerShell syntax and a dry-run parameter validation are pending; the script was not executed against a live deployment.
- Commit/push: pending.

## 2026-10-06 - Do not label flat expressions as off-peak fallback

- Local reason: logs for ordinary expressions such as `tier("base", u("input_tokens") * price)` had no request rules, but the UI treated the `base` tier with an empty rule list as an off-peak fallback.
- Changed: both compact usage-log rows and the detail billing summary now reserve the off-peak label for expressions that actually contain request rules and have all of them unmatched; flat expressions display their recorded tier name.
- Preserved: real time-rule fallback labels, matched multiplier labels, billing calculations, detailed pricing tables, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` and the `web/default` production build are required for this change; Go tests are not applicable to the frontend-only fix.
- Commit/push: implementation commit `ce9b12b11`; this log-status update will be committed separately before pushing both commits.

## 2026-10-05 - Show matched dynamic multipliers in compact usage logs

- Local reason: the compact usage-log row could show `Dynamic Pricing · No matching results` while the detail drawer showed a matched `2x` request rule and the charge reflected that multiplier.
- Changed: compact log rendering now gives matched request-rule traces priority and displays their multiplier(s), even when the compact payload cannot parse the full expression summary.
- Preserved: detailed pricing breakdowns, billing calculations, fallback labels for genuinely unmatched rules, existing log formats, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` and the `web/default` production build passed. Go tests were not run because the local Go toolchain is unavailable.
- Commit/push: source commit `dab9f3b87` (`fix(logs): show matched dynamic multiplier in list`); remote `origin/main` was verified at the same commit after the ref-lock race.

## 2026-10-05 - Preserve matched time-rule traces when settlement falls back

- Local reason: dynamic billing logs could show `base / off-peak fallback` even when the reserved charge was already multiplied by the active peak rule. The settlement fallback path discarded the pre-consume request-rule trace.
- Changed: freeze request-rule trace data in the billing snapshot, refresh it for image quantity recalculation, and use it when writing consume logs if settlement returns no trace. Task snapshots carry the same metadata for consistency.
- Preserved: settlement and quota amounts, existing fallback semantics, actual settlement traces when available, expression syntax, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` and `web/default` `bun run build` passed. Targeted Go tests could not run because the local Go toolchain is unavailable; CI compilation and tests remain required. New images must be deployed before the log metadata fix is active.
- Commit/push: pending.

## 2026-10-05 - Make billing time rules reliable in minimal containers

- Local reason: peak/off-peak billing logs continued to report the off-peak fallback at a Beijing-time request such as Monday 15:13 because named timezone loading could silently fall back to UTC when the runtime image lacked zoneinfo.
- Changed: embed Go timezone data in the billing expression runtime, capture one evaluation instant for all time predicates, and add fixed Shanghai peak-window and invalid-zone fallback regression coverage.
- Preserved: existing expression syntax, UTC fallback behavior for invalid or empty zones, billing amounts, request-rule trace format, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` and `web/default` `bun run build` passed. The targeted Go tests are included but could not run in this workspace because the Go toolchain is unavailable; CI compilation and tests remain required. The deployed container must be recreated from the new image before the backend fix is active.
- Commit/push: source commit `4b000dbe5` (`fix(billing): embed timezone data for peak rules`); remote `origin/main` was verified at the same commit after the initial ref-lock race.

## 2026-10-05 - Parse task-plugin token expressions in model plaza pricing

- Local reason: model plaza pricing used the token-only `p`/`c` expression parser, so task-plugin expressions such as `tier("base", u("input_tokens") * 0.042 / 1000000)` were incorrectly labeled as special/unparseable.
- Changed: the shared pricing summary now falls back to the existing schema-aware task pricing display parser, maps task input/output token fields into the catalog's primary price entries, formats token rates using the existing per-token-unit conversion, and applies group/recharge display multipliers. Model details now use that same parse result for its expression status and render task pricing by group with each group's multiplier.
- Preserved: expression execution and billing semantics, the raw-expression fallback for genuinely unsupported expressions, existing task pricing tables, plugin-specific billing metadata, protected project identifiers, and unrelated untracked worktree files.
- Validation: an executable Bun assertion for the reported `jev-1.13.0` expression passed and produced `$0.042` per 1M input tokens; targeted Oxfmt, targeted Oxlint (dynamic-price, model-card, and pricing-columns), `bun run build`, and `git diff --check` passed. Full `bun run typecheck` remains blocked by pre-existing errors in unrelated files and missing Vitest/testing-library dependencies; the check also initially identified and helped fix a type error in the new entry mapper.
- Commit/push: not committed or pushed; no GitHub push was requested in this turn.

## 2026-10-05 - Highlight matched request multipliers in billing details

- Local reason: usage-log details showed configured time multipliers but gave no visual indication which rule actually matched, even when the calculated charge included that multiplier.
- Integrated: dynamic pricing details now consume the backend request-rule trace and highlight each matched multiplier row with a `Matched` badge; the existing tier and charge calculations are unchanged.
- Already present: request-rule trace generation, unmatched fallback labeling, and compact/expanded pricing layouts were preserved.
- Deferred: no upstream commit was involved; live deployment verification still requires rebuilding and deploying the updated frontend image.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt/Oxlint checks and the production frontend build are required; Go tests are unaffected by this frontend-only change.
- Commit/push: source commit `62ba60e81` (`fix(logs): highlight matched billing rules`); pushed to `origin/main`.

## 2026-10-05 - Show hidden model providers from the overflow badge

- Local reason: model plaza cards showed `+N` for additional providers but hovering the badge did not reveal which providers were hidden.
- Integrated: the provider overflow badge now opens a tooltip listing each hidden provider with its icon and name, while retaining the compact four-icon card layout.
- Already present: provider aggregation, ordering, icons, counts, card navigation, and model details were preserved.
- Deferred: no upstream commit was involved; no backend or data changes were needed.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt/Oxlint checks, production frontend build, and `git diff --check` are required.
- Commit/push: pending source commit and push.

## 2026-10-05 - Isolate channel supplier details when switching editors

- Local reason: channel supplier fields could still show intermittently or inherit another channel's supplier when the editor drawer was reused while a previous detail request was in flight.
- Integrated: keyed the channel editor by mode and channel ID, cleared the active row when the editor closes, disabled detail queries while the drawer is closed, accepted detail responses only when their channel ID matches the active row, and kept the form, supplier selector, and multi-key state behind the same matching detail record. Detail refetches now remain in the loading state until the current channel response is available.
- Already present: explicit nullable `vendor_id` persistence, partial-update preservation, model marketplace supplier aggregation, selected-vendor lookup, and channel list refresh behavior were preserved.
- Deferred: no upstream commit was involved; database deployment verification still requires a running Go backend and the user's deployed instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: `git diff --check`, targeted Oxfmt check, and targeted Oxlint check passed; full frontend typecheck/build and Go tests remain subject to the repository's existing toolchain limitations.
- Commit/push: source commit `9495ee760` (`fix(channels): isolate vendor detail state`); pushed to `origin/main`.

## 2026-10-05 - Stabilize first channel editor open and expose supplier column

- Local reason: the first editor open after saving could initialize from a cached detail response before the fresh request completed, leaving the supplier empty until the drawer was opened again; administrators also needed to inspect suppliers directly from the channel table.
- Integrated: form hydration now waits for the current drawer mount's detail request to complete before applying data, and stale detail results are ignored while fetching. Added a hidden-by-default `Vendor` column to the channel table, backed by the vendor metadata endpoint and available through the column visibility menu.
- Already present: nullable supplier persistence, channel/model supplier synchronization, selected-vendor fallback loading, and the existing table/card layouts were preserved.
- Deferred: no upstream commit was involved; database deployment verification still requires a running Go backend and the user's deployed instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt, Oxlint, `git diff --check`, and production frontend build passed. Full frontend typecheck and Go tests remain subject to the repository's existing toolchain limitations.
- Commit/push: source commit `48446d475` (`fix(channels): stabilize vendor editor and add column`); pushed to `origin/main`.

## 2026-10-05 - Fall back to list supplier in channel editor

- Local reason: the channel list could show a persisted supplier while the detail response returned a nullable or omitted `vendor_id`, causing the edit drawer to show an empty supplier selector.
- Integrated: channel editor supplier selection and form hydration now use the detail binding when present and fall back to the selected list row when the detail value is empty. The selected fallback supplier is still loaded into the selector when it is outside the initial vendor page.
- Already present: explicit nullable supplier persistence, detail request isolation, channel table supplier column, model marketplace supplier synchronization, and stale-response protection were preserved.
- Deferred: no upstream commit was involved; live deployment verification still requires the user's running instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt, Oxlint, `git diff --check`, and production frontend build passed. Full frontend typecheck and Go tests remain subject to the repository's existing toolchain limitations.
- Commit/push: source commit `b882d8568` (`fix(channels): preserve supplier in editor fallback`); pushed to `origin/main`.

## 2026-10-05 - Share the vendor query cache with the channel table

- Local reason: the channel table and edit drawer used different React Query keys for the same vendor list, allowing the drawer to render with an empty option set even when the table already displayed the supplier.
- Integrated: the channel editor now uses the shared `vendorsQueryKeys.list({ page_size: 1000 })` key, so it reuses the table's loaded vendor metadata and keeps the selected supplier option stable.
- Already present: selected-row supplier fallback, controlled selector display, nullable persistence, and detail request isolation were preserved.
- Deferred: no upstream commit was involved; live deployment verification still requires the user's running instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt, Oxlint, `git diff --check`, and production frontend build passed. Full frontend typecheck and Go tests remain subject to the repository's existing toolchain limitations.
- Commit/push: source commit `245c55d6f` (`fix(channels): share vendor query cache`); pushed to `origin/main`.

## 2026-10-05 - Prefer the selected channel row for supplier hydration

- Local reason: the edit drawer could still show an empty supplier when the detail response contained a stale or empty binding, even though the selected channel row visibly had a supplier.
- Integrated: supplier hydration now prefers the selected list row, uses the detail response only as a fallback, restores the row binding after later form hydration passes, and keeps the selected ID/name as a controlled display fallback for the supplier selector.
- Already present: nullable supplier persistence, detail request isolation, channel table supplier column, and selected-vendor lookup were preserved.
- Deferred: no upstream commit was involved; live deployment verification still requires the user's running instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt, Oxlint, `git diff --check`, and production frontend build passed. Full frontend typecheck and Go tests remain subject to the repository's existing toolchain limitations.
- Commit/push: source commit `8a84833ef` (`fix(channels): keep supplier visible in editor`); pushed to `origin/main`.

## 2026-10-05 - Show matched time multipliers in usage logs

- Local reason: a tiered billing log could charge the active time multiplier correctly but still label the matched tier as the off-peak fallback whenever the base tier name was `base`.
- Integrated: usage-log details and the compact log column now use the off-peak fallback label only when every request rule is unmatched (or no request rules exist); a matched request multiplier keeps the actual base tier label.
- Already present: backend billing evaluation, request-rule traces, and the existing pricing calculation were preserved.
- Deferred: no upstream commit was involved; live deployment verification still requires rebuilding and deploying the updated frontend image.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted Oxfmt/Oxlint checks and the production frontend build are required; Go tests are unaffected by this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-04 - Preserve channel supplier binding and clarify tier fallback

- Local reason: channel supplier selections were saved but omitted when channel data was converted back into edit-form defaults, and usage-log billing details called an unmatched peak rule set "No matching results" even when the base off-peak tier was the correct fallback.
- Changed: restore `vendor_id` into channel edit defaults and classify it as an editable non-sensitive channel field; show a localized `Base tier / off-peak fallback` label when all request multipliers are false, while retaining the existing unknown/parse-failure fallback for ambiguous logs.
- Preserved: channel supplier persistence API, marketplace supplier aggregation, detailed dynamic pricing rules, billing calculations, existing log data formats, protected project identifiers, and unrelated untracked worktree files.
- Validation: targeted Oxfmt, locale JSON parsing, `bun run build`, and `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit/push: source commit `be6a8976c` (`fix(channels): persist supplier binding and clarify fallback billing`); pushed to `origin/main`.

## 2026-10-04 - Filter model editor suppliers by enabled channels

- Local reason: the model editor showed every supplier, and suppliers newly bound to channels were not automatically included in the model's selected supplier list.
- Integrated: model metadata now merges supplier IDs from enabled channels for the exact model, while the model editor filters its supplier picker to that merged set. Existing model suppliers remain selected and new models retain the full supplier list.
- Already present: model-vendor ordering, channel vendor persistence, model plaza supplier aggregation, and supplier de-duplication were preserved.
- Deferred: none.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: added a focused SQLite query regression test and ran `git diff --check`; Go test execution remains unavailable because the local Go toolchain is not installed.
- Commit/push: source commit `13685f8c9` created locally; not pushed.

## 2026-10-04 - Keep channel supplier visible after reload

- Local reason: a channel edit drawer could show an empty supplier after a page reload when the detail request temporarily returned a nullable field without the value already present in the channel list.
- Integrated: channel detail queries now refetch whenever the edit drawer mounts, and form hydration falls back to the current channel row's persisted supplier ID when the detail payload is temporarily missing it.
- Already present: database supplier persistence, model plaza synchronization, and channel supplier selection behavior were preserved.
- Deferred: none.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: targeted frontend formatting/lint checks and `git diff --check`; full typecheck remains blocked by existing repository errors.
- Commit/push: source commit `76855e22f` created locally; not pushed.

## 2026-10-04 - Preserve model supplier selection order

- Local reason: reopening a model reordered selected suppliers by database ID instead of retaining the order chosen in the editor.
- Integrated: added an explicit `sort_order` to model-vendor relations, persisted the submitted supplier order when saving, and returned supplier IDs in that order for model editing and marketplace metadata. Existing rows remain readable with a deterministic vendor-ID tie-breaker and will receive explicit ordering on their next save.
- Already present: multi-supplier selection, legacy `vendor_id` compatibility, channel-bound supplier merging, pricing display, and supplier filtering were preserved.
- Deferred: none.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: targeted model vendor regression test and `git diff --check`; full repository test suite was not run.
- Commit/push: pending source commit and push.

## 2026-10-04 - Link channel suppliers to model plaza

- Local reason: a supplier bound to an enabled channel was not reliably visible in the model plaza after the channel was saved, because the pricing cache could remain stale; supplier merging also reordered configured suppliers by vendor ID.
- Integrated: model plaza supplier aggregation now preserves the explicit model supplier order, appends suppliers from enabled channel abilities, and de-duplicates IDs. Channel cache rebuilds now invalidate the pricing cache so channel supplier changes are reflected immediately.
- Already present: channel `vendor_id` persistence, enabled-ability joins, model metadata supplier fallback, and the model editor supplier selection flow were preserved.
- Deferred: no upstream commit was involved; no unrelated frontend or deployment work was changed.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: added focused supplier aggregation regression tests and ran `git diff --check`; Go test execution remains unavailable because the local Go toolchain is not installed.
- Commit/push: pending source commit and push.

## 2026-10-04 - Persist channel supplier binding on reload

- Local reason: a channel could display its newly selected supplier until the page was refreshed, then the supplier field was empty because the nullable `vendor_id` update passed a pointer directly to the database driver.
- Integrated: channel updates now write the concrete supplier ID (or NULL) explicitly, and a regression test verifies that a saved binding remains after loading the channel again.
- Already present: channel form submission, nullable supplier clearing, model plaza supplier aggregation, and pricing cache invalidation were preserved.
- Deferred: no upstream commit was involved; no unrelated frontend or deployment work was changed.
- Preserved: protected project identifiers and unrelated untracked worktree files.
- Validation: added a focused SQLite persistence test and ran `git diff --check`; Go test execution remains unavailable because the local Go toolchain is not installed.
- Commit/push: pending source commit and push.

## 2026-10-04 - Keep channel supplier binding across partial updates and refresh

- Local reason: the supplier could still appear empty after a page refresh, especially when a partial channel update or the paginated vendor list omitted the selected supplier.
- Integrated: partial channel updates now preserve the stored `vendor_id` unless the request explicitly sends `vendor_id` (including `null` to clear it); channel responses always include the nullable field; the channel editor loads a selected supplier by ID when it is outside the first vendor page; and malformed settings are cleared with targeted column updates so stale full-row saves cannot erase supplier bindings.
- Already present: explicit supplier persistence in full channel edits, model marketplace supplier aggregation, channel detail refetching, and model editor supplier synchronization were preserved.
- Deferred: no upstream commit was involved; database-specific deployment verification still requires a running Go backend and the user's deployed instance.
- Preserved: protected project identifiers and all unrelated untracked worktree files.
- Validation: targeted `oxlint`, `oxfmt --check`, and `git diff --check` passed. Full frontend format check remains blocked by unrelated existing formatting issues and a repository file access error; Go tests remain unavailable because the local Go toolchain is not installed.
- Commit/push: source commit `3b1bc29b6` (`fix(channels): preserve vendor binding across refresh`); push pending.

## 2026-10-03 - Show safe peak/off-peak ranges on model plaza cards

- Local reason: model plaza cards should communicate a peak/off-peak token price as a compact range such as input `1-2` and output `4-8`, without making the card look like a generic dynamic-pricing warning.
- Changed: added a card-only range calculator for mutually exclusive time-based request rules and updated the default model plaza card to use it. The DeepSeek V4.1 Flash preset now renders its off-peak base and 2x peak prices as input/output ranges; unsupported or overlapping rule expressions retain the `Dynamic Pricing` fallback.
- Preserved: the model details drawer, detailed dynamic-pricing breakdown, pricing table, raw billing expressions, all non-time request rules, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` and the `web/default` production build passed. The repository-wide protected-header format check still reports existing changes in unrelated working-tree files; targeted Oxfmt completed for the two changed pricing files, while targeted Oxlint reports only pre-existing findings in `index.tsx`.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-10-03 - Add DeepSeek V4.1 Flash peak/off-peak pricing preset

- Local reason: simplify configuring the confirmed DeepSeek V4.1 Flash weekday peak schedule in the default model pricing editor.
- Changed: added a localized time-based preset with the configured off-peak base expression (`p * 1 + c * 4 + cr * 0.02`) and two Shanghai weekday peak windows, 09:00-12:00 and 14:00-18:00, each multiplied by 2. Weekends and all other times fall back to the base off-peak prices. Fixed dynamic-pricing condition summaries so weekday ranges render localized weekday names rather than misleading hour-like values.
- Preserved: existing model price fields, visual/raw expression modes, request-rule semantics, all other presets, classic frontend behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check`, locale JSON parsing, and `bun run build` in `web/default` passed. Targeted Oxlint still reports pre-existing findings in the edited editor file (array-index keys, nested ternary, and other existing style rules); no new finding was isolated to the preset block.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-10-03 - Add multi-supplier model marketplace metadata

- Local reason: the model marketplace needed to show every supplier that can serve a model, while supplier identity remains independent from channel protocol type.
- Integrated: added the model_vendors many-to-many relation with legacy vendor_id compatibility; added nullable supplier binding to channels; synchronized model and channel admin forms; merged model-selected suppliers with enabled channel-bound suppliers in pricing cache; exposed available_vendors; updated marketplace cards and filters for multiple suppliers; added localized labels and relation regression coverage.
- Already present: legacy supplier metadata, default model supplier inference, channel ability routing, pricing ratios, task-plugin pricing, and existing model marketplace layout were preserved.
- Deferred: automatic supplier inference from channel protocol type remains intentionally unsupported; existing untracked Friends Hub, Image Playground, Command Menu, Wallet, generated reports, and local helper files were excluded.
- Preserved: protected project identifiers and all unrelated authentication, wallet, and upstream-sync changes.
- Validation: JSON parsing for all six frontend locales, targeted frontend type-check filtering, Oxfmt on changed frontend files, frontend production build, and git diff --check passed. Go tests/build were attempted with the repository test suite but remain blocked by pre-existing unrelated compilation errors.
- Commit/push: source commit `62209288f` (`feat(pricing): support multiple model suppliers`); pushed successfully to `origin/main` on 2026-10-03.

## 2026-10-02 - Support the upstream openai_image task-plugin protocol

- Upstream commit: `03563a4a7` (`feat(plugins): serve OpenAI Images API through task plugins`).
- Integrated: registered the `openai_image` host protocol so plugin metadata containing this claim passes review and upgrade validation; mapped `POST /v1/images/generations` and `POST /v1/images/edits`; added the synchronous image task bridge with durable submission, asynchronous task polling, plugin rendering, URL/Base64 response handling, and OpenAI-compatible errors; routed unclaimed image models through the existing relay fallback; and exposed the two protocol endpoints in the default task-plugin UI.
- Already present: existing native image relay behavior, task billing and settlement, plugin generation pinning, and marketplace metadata validation rules.
- Deferred: the broader upstream provider migration and unrelated Alibaba/Doubao adaptor changes from `03563a4a7`; those require separate compatibility review and are not needed to fix the plugin review/upgrade error.
- Preserved: protected project identifiers, existing image routes outside the shared protocol endpoints, Friends Hub/Image Studio/Command Menu/Wallet changes, and unrelated untracked worktree files.
- Validation: `gofmt` completed; `go build ./controller ./router ./pkg/jsplugin` passed; `go test ./pkg/jsplugin` passed with the new host-protocol mapping regression test; full controller/router test runs remain blocked by pre-existing repository test failures unrelated to this change. `git diff --check` passed.
- Commit/push: source commit `a11154870` (`fix(plugins): support openai image protocol`); not pushed because the user reported the error but did not request a GitHub push in this turn.

## 2026-10-02 - Friends Hub reward rule clarification

- Local reason: make one-time invitation rewards and first-top-up cashback conditions explicit so the configured cashback percentage cannot be mistaken for recurring cashback on every top-up.
- Integrated: the Friends Hub summary now exposes the configured inviter and invitee registration reward amounts. The page adds a three-part reward rules panel covering one-time inviter registration rewards, one-time invitee registration rewards, and first-top-up-only cashback based on final wallet credit; a zero cashback rate is shown as disabled. Existing transfer actions, reward history, and API behavior remain unchanged.
- Already present: administrator quota settings, first-top-up cashback configuration, legacy registration reward counters, and the existing seven-locale translation structure were reused.
- Preserved: reward settlement semantics, registration/cashback separation, wallet transfers, privacy masking, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt/Oxlint, locale JSON parsing, and `git diff --check` passed. Go tests and gofmt could not run because the local Go toolchain is unavailable.
- Commit/push: source commit `f2e4967ff` pushed to `origin/main`.

## 2026-10-02 - Sign-in page visual refresh

- Local reason: apply the approved two-column sign-in design with a user-provided hero image and simplify login consent presentation.
- Integrated: the sign-in route now uses a dedicated layout variant with `https://cos.frostai.cn/omnirouters/login_en.webp` on the left and a clean, card-free form area on the right. The sign-in page hides the public navigation and duplicate header brand while retaining language and theme controls.
- Integrated: the sign-in flow now presents existing terms and privacy links through the `TermsFooter` “By clicking sign in...” notice instead of a checkbox. Password login, OAuth, Passkey, Turnstile, WeChat login, redirect handling, and registration consent behavior remain intact.
- Already present: existing `AuthLayout` behavior for registration, forgot-password, reset, OTP, and OAuth callback pages was preserved through the new sign-in-only variant; the public header keeps its default navigation and branding behavior everywhere else.
- Deferred: the hero image remains an externally hosted URL supplied by the user; no backend banner configuration or local asset pipeline was added.
- Preserved: authentication APIs, OAuth provider discovery, legal policy links, protected project identifiers, and unrelated untracked worktree files.
- Validation: remote image returned HTTP 200; production `bun run build`, targeted Oxfmt/Oxlint, browser preview rendering, and `git diff --check` passed. Full `bun run typecheck` remains blocked by pre-existing repository-wide type errors and missing test dependencies; Go tests and gofmt were not run because the local Go toolchain is unavailable.
- Commit/push: source commit `31e1ac030` pushed to `origin/main`.

## 2026-10-02 - Friends Hub summary simplification

- Local reason: remove redundant summary content after reviewing the Friends Hub layout.
- Integrated: removed the separate wallet balance card from the invitation area and removed the duplicate first-top-up cashback statistic. The compact summary now contains only invited friends, completed first top-ups, and total rewards; the reward rules panel and the two detailed transfer sections remain the source of cashback and pending-reward details.
- Already present: reward-rule explanations, one-time registration rewards, first-top-up-only cashback wording, registration/cashback transfer actions, and the existing seven-locale translation structure were preserved.
- Deferred: no new reward logic, API, or translation keys were needed for this presentation-only adjustment.
- Preserved: wallet/account behavior, reward settlement semantics, navigation routes, privacy masking, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Go tests and gofmt were not run because the local Go toolchain is unavailable.
- Commit/push: source commit `dfa68e8d6` pushed to `origin/main`.

## 2026-10-02 - Sign-in responsive and dark-theme correction

- Local reason: correct the approved sign-in redesign after reviewing mobile layout, navigation visibility, desktop column proportions, vertical alignment, and dark-theme behavior.
- Integrated: sign-in now keeps the public brand and navigation header, uses equal 50/50 desktop columns with a vertically centered form, hides the hero image on narrow mobile screens for a single-column flow, and keeps language, theme, and the mobile navigation menu available in the header.
- Integrated: sign-in-only colors now inherit the active theme variables for page background, text, links, borders, inputs, focus states, and primary button states, so dark mode remains readable.
- Already present: the externally hosted login hero image, sign-in consent notice, authentication providers, redirect handling, and registration/other auth-page layouts were preserved.
- Deferred: none.
- Preserved: authentication APIs, public navigation behavior outside sign-in, provider discovery, legal policy links, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build` and `git diff --check` passed. Browser preview was refreshed, but the CDP screenshot probe timed out during hot reload; no application build or runtime error was reported.
- Commit/push: source commit `31e1ac030` pushed to `origin/main`; this log publication follows separately.

## 2026-10-02 - Unify public authentication page layouts

- Local reason: apply the redesigned sign-in presentation consistently to registration and password recovery, and make the sign-in greeting use the configured system name.
- Integrated: the sign-in title now reads “Welcome to {{name}}” using the live system name, with translations for en, zh, zh-TW, fr, ru, ja, and vi. Registration and forgot-password now use the same two-column hero image, navigation/header, mobile, and theme-aware layout as sign-in.
- Already present: existing registration legal-consent enforcement, registration terms footer, password recovery flow, authentication providers, and route behavior were retained.
- Deferred: reset-password, OTP, and OAuth callback screens remain on the existing compact auth layout because they are follow-up/security states rather than public sign-in, sign-up, or recovery entry screens.
- Preserved: auth APIs, form validation, verification flows, redirect behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed.
- Commit/push: source commit `e9a21409b` created locally; not pushed.

## 2026-10-02 - Pin sign-in terms notice to the bottom

- Local reason: center the sign-in legal notice and place it at the bottom of the right-hand authentication area.
- Integrated: the sign-in `TermsFooter` now uses a dedicated responsive footer position, centered horizontally on desktop and mobile, with safe-area spacing on mobile and reserved form padding to prevent overlap.
- Already present: agreement/privacy visibility, localized copy, links, and sign-up consent behavior were preserved.
- Deferred: none.
- Preserved: authentication behavior, page navigation, theme handling, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed.
- Commit/push: source commit `9d80caa9c` (`fix(logs): distinguish matched time multipliers`); pushed to `origin/main`.

## 2026-10-02 - Add invitation-aware authentication entry flow

- Local reason: make OAuth-first sign-in and invitation-code behavior explicit and preserve referral attribution across all supported registration paths.
- Integrated: the sign-in page now presents configured OAuth providers first, keeps email/password login behind a clear email button, and shows an optional invitation-code field with a new-account-only explanation. The sign-up form also shows and submits the invitation code, prefilled from `?aff=` or existing browser storage.
- Integrated: standard OAuth already retained invitation state; Telegram now carries the code in its server-owned auth flow, and WeChat now resolves the code only when creating a new user. Existing users logging in through OAuth or WeChat are not rebound to an inviter.
- Already present: standard OAuth state validation, email registration payload support, referral reward settlement, and invite-link capture were reused.
- Deferred: none.
- Preserved: existing login providers, password login behavior, legal consent, redirect handling, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt, targeted Oxlint for the changed auth components (no new errors), locale-key presence checks, and `git diff --check` passed. The remaining `api.ts` Oxlint warnings/errors are pre-existing in that file (import ordering, `any`, and missing braces). Backend Go compilation and gofmt were not run because the local Go toolchain is unavailable; the Telegram flow call sites and WeChat/OAuth attribution paths were statically checked.
- Commit/push: pending source commit and push.

## 2026-10-02 - Separate OAuth and email sign-in views

- Local reason: keep the sign-in landing view focused on OAuth providers and reveal the account registration prompt only after the user chooses email/password login.
- Integrated: the sign-in page now switches to a dedicated email-login view with a back action, email/password fields, forgot-password link, invitation code, and registration link. OAuth providers and Passkey controls are hidden while the email view is active and return when the user goes back.
- Already present: email login validation, Turnstile handling, invitation-code persistence, legal notice, redirect behavior, and localized strings were preserved.
- Deferred: none.
- Preserved: registration and password-recovery routes, OAuth callback behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Backend tooling was not needed for this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Keep invitation code on the sign-in landing view

- Local reason: show invitation-code capture before choosing email/password login, while keeping the dedicated email-login view focused on already-registered account access.
- Integrated: the sign-in landing view shows the optional invitation-code field; entering the email-login view hides it. The saved code remains available to OAuth and WeChat new-user registration flows.
- Already present: registration-page invitation-code input and new-account attribution behavior were preserved.
- Deferred: none.
- Preserved: password login, OAuth providers, Passkey login, legal notices, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt/Oxlint, locale-key presence checks, and `git diff --check` passed. Backend tooling was not needed for this frontend copy change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Center the sign-in welcome title

- Local reason: center the configured “Welcome to {{name}}” heading in the sign-in panel.
- Integrated: the sign-in welcome title now remains centered across desktop and mobile layouts while the surrounding form alignment is unchanged.
- Already present: registration and password-recovery title alignment, navigation, legal notices, and authentication behavior were preserved.
- Deferred: none.
- Preserved: invitation-code behavior, OAuth providers, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Backend tooling was not needed for this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Use the modern layout during OAuth callbacks

- Local reason: OAuth callback loading states were still rendered with the legacy authentication shell before redirecting to the dashboard.
- Integrated: the OAuth callback screen now uses the same modern two-column hero image and theme-aware authentication layout as sign-in, so GitHub, custom OAuth, and other callback flows no longer flash the old page while processing.
- Already present: provider-specific loading copy, callback processing, binding mode behavior, error handling, and redirect logic were preserved.
- Deferred: none.
- Preserved: OAuth state handling, invitation-code capture, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Backend tooling was not needed for this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Remove duplicate registration consent checkbox

- Local reason: the registration form showed both a required checkbox and a footer stating that creating an account constitutes agreement.
- Integrated: removed the duplicate checkbox and all client-side checkbox gating from email registration and WeChat/OAuth registration controls. The bottom-centered terms notice remains the single visible consent statement.
- Already present: agreement and privacy links, registration API behavior, validation, invitation-code handling, and account creation flow were preserved.
- Deferred: none.
- Preserved: sign-in consent presentation, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Backend tooling was not needed for this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Center the mobile sign-in content

- Local reason: the mobile sign-in content was aligned toward the top of the viewport after the responsive layout change.
- Integrated: mobile sign-in now vertically centers the welcome heading, OAuth controls, email entry, and invitation-code area while keeping the navigation header and bottom legal notice visible. Registration and recovery pages retain their scroll-friendly responsive positioning.
- Already present: desktop two-column proportions, mobile hero hiding, theme handling, and authentication behavior were preserved.
- Deferred: none.
- Preserved: OAuth callback layout, registration consent behavior, invitation-code handling, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed. Local preview confirms the Authentication button routes to `/keys?create=true`; the token dialog could not be observed end-to-end because the preview is signed out.
- Commit/push: pending source commit and push.

## 2026-10-02 - Compact invitation-code copy

- Local reason: reduce visual noise in the invitation-code area while keeping the new-account-only rule explicit.
- Integrated: the label now states that the invitation code applies only when creating a new account, the input placeholder includes the optional hint, and the separate explanatory line is removed on sign-in and sign-up pages. All supported frontend locales were updated.
- Already present: invitation-code persistence, registration attribution, OAuth/WeChat new-user handling, and existing legacy translation keys were preserved.
- Deferred: none.
- Preserved: authentication flows, legal consent behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: `bun run build`, targeted Oxfmt, and `git diff --check` passed.
- Commit/push: pending source commit and push.

## 2026-10-02 - Align registration terms footer

- Local reason: match the registration page's legal notice placement with the redesigned sign-in page.
- Integrated: the registration terms notice now uses the shared bottom-centered footer positioning within the right authentication column, including responsive mobile spacing.
- Already present: the registration agreement checkbox and submit-time consent validation remain unchanged.
- Deferred: none.
- Preserved: registration fields, OAuth registration, invitation-code handling, legal links, protected project identifiers, and unrelated untracked worktree files.
- Validation: pending.
- Commit/push: pending source commit and push.

## 2026-10-02 - Prioritize custom OAuth providers

- Local reason: place administrator-configured OAuth providers, such as Google, before built-in OAuth integrations on the sign-in page.
- Integrated: custom OAuth buttons now render first, preserving their configured order; GitHub and other built-in providers follow afterward.
- Already present: custom provider authorization flow, provider icons, labels, and email-login placement were preserved.
- Deferred: none.
- Preserved: OAuth state handling, invitation-code capture, authentication routes, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build`, targeted Oxfmt/Oxlint, and `git diff --check` passed. Backend tooling was not needed for this frontend-only change.
- Commit/push: pending source commit and push.

## 2026-10-02 - Add task usage pricing matrix and plugin pricing display

- Upstream commits: `74629e29f` (`feat(plugins): enhance task streaming and model pricing`) and `b932e6d87` (`fix(web): robustly display conditional task billing prices`).
- Integrated: synchronized the task usage schema and task-tier parser utilities into `web/default`; added task matrix editing for duration/count/token/resolution-style usage fields; generated billing expressions from the matrix and retained raw expression editing for unsupported shapes; added plugin-specific matrix editing using each plugin's declared usage schema; extended public model pricing data types for usage schemas and plugin variants; and added task pricing tables to model details, including separate plugin variant pricing sections.
- Already present: backend plugin usage schema discovery, billing expression validation/storage, quota pre-consume and settlement, plugin billing overrides, group pricing, Sora pricing, and existing token/request pricing UI.
- Deferred: full upstream provider-tab group pricing redesign, request simulation panel, bulk-copy workflow, localized usage-example cards, and upstream visual editor internals that depend on the newer `web/src` design system.
- Preserved: existing default-theme layout, billing expression backend contract, model/group pricing behavior, protected project identifiers, authentication/Friends Hub changes, and unrelated untracked worktree files.
- Validation: `bun run build`, `bun run format:check`, targeted frontend type-check filtering, and `git diff --check` passed. Full `bun run typecheck` remains blocked by pre-existing repository errors (missing test dependencies, duplicate redemption imports, and unrelated model/settings type errors).
- Commit: `3d7b32125` (`feat(pricing): add task usage pricing matrix and plugin details`). Push: confirmed on `origin/main` at `3d7b32125279f8627682b4ffe7ddad23c17cb3e8`.

## 2026-10-01 - Friends Hub first batch: first-top-up cashback ledger

- Local reason: the confirmed Friends Hub plan needs a separate, auditable cashback path when an invited friend completes their first successful wallet top-up, while preserving the existing fixed registration rewards.
- Changed: added the cross-database `referral_rewards` ledger with invitee/type and source-top-up idempotency keys; added the `ReferralFirstTopUpCashbackRate` option with strict `0-100` validation; and connected Epay, Stripe, Creem, Waffo, Waffo Pancake, and qualifying administrator completion flows to an in-transaction first-top-up settlement hook. The hook snapshots the rate in basis points, uses the provider-computed credited quota, records explicit `no_reward` placeholders when cashback is disabled or rounds to zero, and leaves positive rewards pending for a later Friends Hub transfer flow. Added authenticated Friends Hub APIs and default frontend navigation/page with masked friend data, separate registration/cashback counters, and separate transfer actions.
- Preserved: existing `QuotaForInviter`/`QuotaForInvitee` registration rewards, `AffQuota` transfer semantics, subscription and redemption behavior, payment-provider idempotency, wallet quota limits, protected project identifiers, and unrelated untracked worktree files. Subscription-created `TopUp` rows do not invoke the cashback hook.
- Validation: `git diff --check`, targeted `oxlint`, and `bun run build` for `web/default` passed. Go tests and gofmt could not run because the Go toolchain is not installed locally; focused model/controller regression tests were added for idempotency, zero-rate qualification locking, prior top-up exclusion, and PII masking.
- Commit/push: local commit `1b99f1942`; push pending until the final remote check.

## 2026-10-01 - First functional upstream stability batch

- Upstream references: `d61d6be759`, `c0cff23a3a`, `feefe09f27`, `2506e1b980`, `f5e54ccdb2`; local comparison baseline `9a0be8750` and upstream tip `56758edf9`.
- Integrated: task submissions now accept every upstream `2xx`; task-plugin source and icon columns use cross-database `LongText` (`longtext` on MySQL, `text` on PostgreSQL/SQLite) and the upload/browser limit is 8 MiB; each HTTP transport receives a cloned insecure TLS config; Waffo Pancake checkout, webhook store matching, and availability checks require the configured store ID; user creation rejects non-standard roles; marketplace index and source fetches revalidate with `cache: no-cache`.
- Already present: hash-based task-plugin synchronization and lazy source loading from `2c175190c4` were verified in the local controller/model implementation and were not duplicated.
- Deferred: `474ed66fb1` only applies to the upstream Alibaba `openai_image` protocol export, which this fork deliberately does not advertise yet; no unsupported protocol claim was introduced.
- Preserved: existing plugin activation/version rollback, task billing and polling, provider routing, Waffo payment flows, all three supported primary databases, default/classic frontend boundaries, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed; locale JSON/key consistency and source-level searches passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally; frontend production build and browser tests remain pending.
- Commit/push: source commit `d73c7423e` is present on `origin/main`; the initial push raced with an existing remote update, and fetch confirmed the commit is already published.

## 2026-10-01 - Second functional upstream batch: Seedream model pricing profiles

- Upstream references: `ae73ef8e25`; related protocol commit `87bb71e7fc` was reviewed separately.
- Integrated: Doubao now advertises Seedream 5.0 Flash `doubao-seedream-5-0-flash-260915`, validates its 1K/1.5K/2K capability profile, exposes per-model image pricing dimensions, and settles single-tier image results as the upper output tier. Submission facts remain a complete compatibility vector for existing billing expressions, and Seedance facts retain the shared `video_input` selector.
- Already present: the existing native Doubao image route, request bounds, output validation, and task billing hooks were reused.
- Deferred: `87bb71e7fc` OpenAI Images task-protocol binding remains deferred because this checkout lacks the upstream `03563a4a7` host protocol/routing/synchronous image-task bridge; adding only the plugin claim would fail protocol validation or route to the legacy adaptor.
- Preserved: current native image and Responses routes, task billing safety, provider capability checks, protected project identifiers, and unrelated untracked worktree files.
- Validation: Node syntax check and `git diff --check` passed; focused Go regression coverage was added but Go tests/gofmt remain unavailable because the local Go toolchain is not installed.
- Commit/push: source commit `1e606e46b` is present on `origin/main`.

## 2026-10-01 - Third functional upstream batch: preserve Claude native request fields

- Upstream references: `c2b7a9a9e0` and `789c970199`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: Claude message DTOs now retain per-message `output_config`, and native Claude requests retain the `safeguards` object while being decoded and re-encoded for upstream calls. Added a JSON round-trip regression test covering both fields.
- Already present: request-level Claude `output_config`, shared Claude conversion, and existing reasoning extraction were reused without changing their behavior.
- Deferred: the larger `335ebcff7` Responses custom-tool conversion, scoped access tokens, administrator step-up verification, and the frontend-specific Responses WebSocket setting require separate migrations or frontend adaptation and were not mixed into this batch.
- Preserved: existing Claude routing, reasoning controls, pass-through filtering, billing, all supported databases, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed. Go tests and gofmt could not run because the local Go toolchain is unavailable.
- Commit/push: source commit `d213d07c9` is present on `origin/main`.

## 2026-10-01 - Fourth functional upstream batch: refresh the channels table

- Upstream reference: `2035a82ae`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: the default frontend channel table now exposes a refresh icon beside sensitive-value visibility. It refetches the active query with the current search, filters, sorting, pagination, tag mode, and loading state, and exposes `aria-busy` while refreshing.
- Already present: the channels query key, translation for `Refresh`, Base UI button/tooltip primitives, and existing mobile/card table behavior were reused.
- Deferred: `d0cb7347c` GPT-6 token and sampling capability changes need a separate backend capability audit because the local model detection differs from upstream; Responses custom tools, scoped access tokens, administrator step-up verification, and Responses WebSocket settings remain separate migrations.
- Preserved: channel mutations, channel routing, existing sensitive-value toggle, classic frontend, backend APIs, billing, protected project identifiers, and unrelated untracked worktree files.
- Validation: targeted Oxfmt and Oxlint passed; `bun run build` for `web/default` passed; `git diff --check` passed.
- Commit/push: source commit `6544f2605` pushed to `origin/main`.

## 2026-10-01 - Fifth functional upstream batch: keep unchanged task prices editable

- Upstream reference: `3509ae7c1`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: model pricing validation now allows an unchanged billing expression or plugin override to remain saveable when a sole task-plugin provider narrows its usage profile. Edited expressions and unchanged expressions for shared models continue to validate against the current provider schemas.
- Already present: plugin usage profiles, shared-model detection, task expression smoke tests, pricing option validation, and local empty/null pricing compatibility were reused.
- Deferred: upstream frontend task-matrix display/parser changes target the unavailable `web/src` frontend and were not copied into `web/default`; GPT-6 capability changes, Responses custom tools, scoped access tokens, administrator step-up verification, and Responses WebSocket settings remain separate batches.
- Preserved: existing pricing option validation, database locking and transactions, billing expression semantics, task settlement, all supported databases, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed. Go tests and gofmt could not run because the local Go toolchain is unavailable; the upstream test fixture infrastructure is not present in this checkout, so focused source-level coverage was added instead.
- Commit/push: source commit `705e82dd6` pushed to `origin/main`.

## 2026-10-01 - Sixth functional upstream batch: model-specific GPT-6 chat capabilities

- Upstream reference: `d0cb7347c`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: OpenAI chat compatibility now uses an explicit capability matrix. GPT-6 Sol/Luna use `max_completion_tokens` and retain sampling parameters only with no reasoning or `none`; GPT-6 Astra uses `max_completion_tokens` but rejects sampling fields; strict GPT-5 matching remains intact; unknown future generations such as GPT-7 retain their request parameters. Model suffix handling is limited to recognized OpenAI families.
- Already present: existing reasoning suffix parsing, developer-role conversion, pointer-valued token fields, and shared request DTOs were reused.
- Deferred: the upstream controller channel-test suite depends on a capability refactor and test helpers absent from this checkout; Responses custom tools, scoped access tokens, administrator step-up verification, and Responses WebSocket settings remain separate migrations.
- Preserved: non-OpenAI/custom model requests, OpenRouter reasoning conversion, GPT-4 behavior, billing, all supported databases, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed. Go tests and gofmt could not run because the local Go toolchain is unavailable; focused DTO and adaptor regression tests were added.
- Commit/push: source commit `da4142b0c` pushed to `origin/main`.

## 2026-10-01 - Seventh functional upstream batch: record async task performance metrics

- Upstream reference: `3abbb8198`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: asynchronous task success, failure, and polling-failure terminal transitions now record one performance sample after the winning status CAS. Samples use the billing-context model when available, capture end-to-end latency, and record output tokens/generation time only for successful tasks with valid provider usage. Batch and single-task billing/refund paths share the same terminal finalizer.
- Already present: the performance metric buckets, Redis persistence, task timestamps, token fields, and conditional task status updates were reused.
- Deferred: timeout sweep transitions still use their existing independent refund path and are not sampled by this upstream-scoped change; covering timeout metrics will require a separate decision about legacy task model data and sweep semantics.
- Preserved: task settlement/refund ordering, CAS race behavior, polling failure thresholds, all supported databases, frontend behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed. Go tests and gofmt could not run because the local Go toolchain is unavailable; focused performance metric regression tests were added.
- Commit/push: source commit `0e9a36cd7` pushed to `origin/main`; the follow-up log publication commit is recorded below.

## 2026-10-01 - Eighth functional upstream batch: fix release version injection

- Upstream reference: `5401874c6`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated: release and Electron Windows/Linux/macOS build workflows now inject `common.Version` using the repository's full Go module import path, so tagged binaries receive the intended version instead of silently missing the linker target.
- Already present: the existing `common.Version` variable and tag-derived `VERSION` workflow inputs were reused.
- Deferred: access-token editing, scoped access tokens, administrator step-up verification, billing trust/pre-consume changes, and frontend-only `web/src` fixes require separate migrations or are not part of the production frontend trees in this checkout.
- Preserved: Docker/GHCR source-only build policy, release artifact names, cross-platform build flags, runtime behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed; workflow YAML was checked by targeted path/reference searches. Go tests and gofmt were not applicable to workflow-only changes.
- Commit/push: source commit `283493b7b` pushed to `origin/main`.

## 2026-10-01 - Ninth functional upstream batch: preserve relay conversion media and response segments

- Upstream reference: `4eb3b9160`; current upstream tip remains `56758edf9` with no newer commits.
- Integrated/adapted: Claude `tool_result` image blocks now become Chat Completions `image_url` media on the surrounding user message, while text stays on the tool message and unknown blocks retain the historical JSON fallback. Responses streaming conversion now preserves closed reasoning/message outputs and opens new numbered segments after mid-stream finish reasons, including reasoning summary part lifecycle events.
- Already present: local relaykit DTOs, hosted-tool handling, annotation support, sequence-number mode, and the existing conversion registry were preserved; only the affected local state machine and request converter were adapted.
- Deferred: the upstream Responses custom-tool conversion, scoped access tokens, administrator step-up verification, billing trust/pre-consume migration, and frontend-only `web/src` changes remain separate work.
- Preserved: existing Claude reasoning/model suffix behavior, tool-call ordering and validation, hosted tool events, annotations, usage accounting, all supported databases, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed; focused Claude and Responses regression tests were added. Go tests and gofmt could not run because the local Go toolchain is unavailable.
- Commit/push: source commit `9ee61f301` pushed to `origin/main`; the follow-up log publication commit is recorded below.

## 2026-10-01 - Tenth functional upstream batch: preserve Responses tool-output media

- Upstream reference: `6e9de44a7`; current upstream tip remains `56758edf9`.
- Integrated/adapted: Responses `function_call_output` content-part arrays now retain text on their Chat tool messages and convert image, file, audio, and video parts into Chat media content. Hoisted media is emitted after the contiguous tool-output batch, and media-only tool results receive a non-empty placeholder. Added regression coverage for mixed text/media, placeholder labels, legacy payload compatibility, parallel tool outputs, and end-of-input flushing.
- Already present: the shared Responses content-part converter already mapped each supported media type for ordinary user messages and is reused for tool outputs.
- Deferred: later upstream commits `5fe8917be`, `dfd3cd893`, `811212067`, `d04c118c8`, and `6c14c0762` target upstream frontend paths or behaviors that need separate adaptation to this fork's `web/default` implementation.
- Preserved: legacy string/object output encoding, unknown content-part fallback, assistant tool-call ordering, native Responses behavior, existing request validation, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed. Focused Go tests and gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `73ae5d60d` pushed to `origin/main`; the final log publication commit follows.

## 2026-10-01 - Eleventh functional upstream batch: preserve cached Traditional Chinese locale

- Upstream reference: `5fe8917be`; current upstream tip remains `56758edf9`.
- Integrated: language detection now recognizes the normalized `zhtw` form produced when a cached `zhTW` interface code is lowercased, preserving Traditional Chinese after page reloads. Added regression coverage for normalized codes, browser locale mapping, and non-Chinese pass-through.
- Already present: the default frontend's `zhCN`/`zhTW` resource mapping and locale normalization were reused.
- Deferred: the remaining upstream frontend-only fixes require separate adaptation or are already represented differently in this fork.
- Preserved: language selector options, persisted user settings, all translations, classic frontend behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: targeted Bun tests, Oxfmt, Oxlint, and `git diff --check` passed.
- Commit/push: source commit `669a3cf2f` pushed to `origin/main`; the final log publication commit follows.

## 2026-10-01 - Twelfth functional upstream batch: hide system settings from non-root admins

- Upstream reference: `dfd3cd893`; current upstream tip remains `56758edf9`.
- Integrated: the default frontend marks the System Settings sidebar entry as `ROLE.SUPER_ADMIN`, so non-root administrators no longer see the root-only navigation item while existing route and permission guards remain unchanged.
- Already present: the sidebar role filter and the System Info root-only entry were reused.
- Deferred: upstream `335ebcff7` Responses custom-tool conversion remains a separate protocol migration requiring request, response, stream, and registry state changes.
- Preserved: system settings routes, backend authorization, root-user navigation, classic frontend behavior, protected project identifiers, and unrelated untracked worktree files.
- Validation: targeted Oxfmt/Oxlint and `git diff --check` passed; full frontend build was not rerun for this one-line navigation metadata change.
- Commit/push: source commit `42fd94a7e` pushed to `origin/main`; the final log publication commit follows.

## 2026-10-01 - Thirteenth functional upstream batch: preserve Responses custom tools on Chat upstreams

- Upstream reference: `335ebcff7`; upstream tip remains `56758edf9`.
- Integrated/adapted: Responses custom tools now cross the Chat Completions compatibility boundary as function tools with one string `input` argument, preserving descriptions and grammar hints. Custom tool choices and custom tool call history are encoded as Chat function choices/calls, while synchronous and streaming Chat responses restore `custom_tool_call` items and emit `response.custom_tool_call_input.delta` / `done` events. Conversion state records the encoded custom tool names and clears on every new or retry conversion, preventing stale restoration across channels.
- Already present: local Responses tool-output media hoisting, reasoning output lifecycle, hosted-tool normalization, annotation handling, conversion loss policy, and request/response registries were retained and merged with the upstream custom-tool path. Added the upstream conversion diagnostic collector needed by the registry integration.
- Deferred: scoped access tokens, administrator step-up verification, and unrelated frontend changes remain separate batches.
- Preserved: ordinary function tools, native Responses behavior, Claude/Gemini conversions, billing/accounting, all supported databases, protected project identifiers, and unrelated untracked worktree files.
- Validation: `git diff --check` passed; focused request, response, stream, registry, collision, and retry regression tests are present. Go tests and gofmt could not run because the local Go toolchain is unavailable.
- Commit/push: source commit `7914d340c` is prepared for push; remote verification follows.

## 2026-10-01 - Friends Hub visual redesign and locale completion

- Local reason: redesign the existing Friends Hub page against the approved reference layouts and complete its multi-language coverage.
- Integrated: reorganized the default frontend into an account header, invitation feature panel, wallet balance, compact referral metrics, separate registration/cashback transfer actions, and tabbed friends/reward history views. Added responsive mobile list rows, real authenticated user avatar/name and join date, and precise translations for all 43 Friends Hub keys in en, zh, zh-TW, fr, ru, ja, and vi.
- Preserved: existing Friends Hub summary, friends, rewards, cashback transfer, legacy registration-reward transfer, affiliate-code APIs, reward separation, wallet navigation, protected project identifiers, and unrelated untracked worktree files.
- Validation: production frontend `bun run build` passed; targeted Oxfmt/Oxlint passed; JSON parsing and Friends Hub translation-key audit passed for all seven locales; `git diff --check` passed. Browser preview could not be rendered because the local dev/preview proxy returned HTTP 502 despite successful builds.
- Commit/push: pending source commit and push after review.

## 2026-09-29 - Highlight Image Studio prompt input state

- Local reason: Image Studio did not expose the same non-empty prompt state as Chat, so entered text could leave the composer visually inactive and the submit button disabled.
- Changed: keep the Image Studio composer highlighted while a trimmed prompt is present and derive submit availability from the same prompt/model/loading conditions used by Chat.
- Preserved: image request profiles, parameters, attachments, history persistence, model/group routing, and protected project identifiers.
- Validation: targeted TypeScript, Oxlint, frontend production build, and `git diff --check` passed. Go tests/gofmt were not run because the Go toolchain is unavailable locally.
- Commit/push: pending; user requested a local fix only.

## 2026-09-29 - Add controlled Image Studio request profiles

- Local reason: image providers expose different generation/edit endpoints and request fields, so a single inferred payload was insufficient for provider-specific image APIs.
- Changed: added persisted Auto/Generations/Edits/Custom request profiles, controlled endpoint and reference-field selection, validated custom JSON parameter editing, matching request previews, safe Studio-only extra-field merging, and Grok multipart edit handling; protected model, group, prompt, count, and reference fields from custom overrides.
- Preserved: provider-specific capability controls, Gemini generateContent conversion, image count validation and billing, existing Chat and image history behavior, SSRF protections, and protected project identifiers.
- Validation: frontend production `bun run build`, targeted Oxlint, and `git diff --check` passed. Go tests/gofmt were not run because the Go toolchain is unavailable locally.
- Commit/push: pending; user requested implementation without pushing.

## 2026-09-29 - Keep Image Studio prompt input controlled

- Local reason: the Image Studio textarea did not bind its current value, so the empty workspace could render input state differently from Chat and restored prompt text was not reflected in the control.
- Changed: bind the Image Studio prompt textarea to its React prompt state, matching the Chat composer behavior.
- Preserved: image generation/edit requests, attachments, parameter controls, model/group routing, and protected project identifiers.
- Validation: targeted Oxfmt and frontend production build pending. Go tests/gofmt were not run because the Go toolchain is unavailable locally.
- Commit/push: pending; user requested local changes only.

## 2026-09-28 - Fix Studio group transition and Chat streaming authentication

- Local reason: changing Image Studio groups briefly probed capabilities with the previous model and showed a misleading availability toast; Chat SSE requests omitted the dashboard access token and were rejected as unauthenticated.
- Changed: include the dashboard token and session credentials in streaming requests, wait for the selected group's model list before probing image capabilities, suppress transient capability-probe toasts, and clear stale image model state during group changes.
- Preserved: Chat session authentication, image model routing, provider-specific capabilities, existing API request headers, and protected project identifiers.
- Validation: streaming-header regression tests passed (10/10), targeted Oxfmt passed, frontend production build passed, and `git diff --check` passed. Targeted Oxlint still reports the existing `no-non-null-assertion` finding at `web/default/src/lib/api.ts:119`; Go tests/gofmt were not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `d213d07c9` pushed to `origin/main`.

## 2026-09-28 - Filter Studio routing fields from GPT image edits

- Local reason: the upstream GPT Image 2.5 provider rejected the Studio-only `group` multipart field with `invalid field`.
- Changed: omit `group` when rebuilding OpenAI-compatible image edit multipart requests, add the documented GPT `moderation` (`low`/`auto`) capability, and add regression coverage for both behaviors.
- Preserved: group selection for channel routing, all other provider-specific image parameters, public image APIs, Chat Playground, and protected project identifiers.
- Validation: `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `ede4c0d30` pushed to `origin/main`.

## 2026-09-28 - Align GPT Image 2.5 Studio parameters with provider reference

- Local reason: the supplied GPT Image 2.5 reference documents `moderation`, restricts output formats to PNG/JPEG, and only permits compression with JPEG output.
- Changed: added a GPT Image 2.5-only `moderation` (`low`/`auto`) capability, applied the documented PNG/JPEG and quality options to GPT Image 2.5, and omit its `output_compression` unless `output_format` is `jpeg` while preserving legacy GPT Image profiles.
- Preserved: other provider parameter profiles, group routing, image edit context, public APIs, billing, and protected project identifiers.
- Validation: targeted frontend Oxfmt and `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `ede4c0d30` pushed to `origin/main`.

## 2026-09-28 - Send scalar image edit fields without JSON quotes

- Local reason: Studio multipart edits serialized scalar string fields such as `background` and `output_format` with JSON quotes, while the provider expects plain multipart values.
- Changed: serialize scalar multipart fields as plain strings and retain JSON encoding only for nested/object parameters.
- Preserved: Gemini JSON edits, OpenAI image file uploads, request preview output, model/group routing, and protected project identifiers.
- Validation: targeted frontend Oxfmt/Oxlint, production build, and `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `ede4c0d30` pushed to `origin/main`.

## 2026-09-28 - Sanitize Studio edits when pass-through is enabled

- Local reason: pass-through mode could forward the Studio-only `group` field without the OpenAI adaptor's filtering step.
- Changed: force Studio image requests through the adaptor so internal routing fields are removed even when global or channel pass-through is enabled.
- Preserved: pass-through behavior for public image routes, provider adapters, group-based channel selection, and protected project identifiers.
- Validation: targeted frontend checks, production build, and `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `ede4c0d30` pushed to `origin/main`.

## 2026-09-28 - Resolve GPT JPEG compression dependency before serialization

- Local reason: capability ordering could process `output_compression` before `output_format`, incorrectly omitting compression for valid JPEG requests.
- Changed: resolve the enabled output format before building the request and use it to gate GPT Image 2.5 compression.
- Preserved: parameter switches, provider-specific request keys, request previews, and protected project identifiers.
- Validation: targeted frontend Oxfmt/Oxlint, production build, and `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `ede4c0d30` pushed to `origin/main`.

## 2026-09-27 - Proxy cross-origin Image Studio edit sources

- Local reason: editing a generated image failed in browsers when the provider returned a signed image URL without CORS permission; the `<img>` element could display it, but `fetch()` could not read it for the edit upload.
- Changed: added the authenticated `/pg/images/source` endpoint, which uses the existing SSRF-protected image downloader and size limits to return a controlled data URL; Image Studio now uses it for cross-origin references before OpenAI-compatible multipart or Gemini data URL editing.
- Preserved: normal image generation, same-origin/data/blob image handling, contextual edit request formats, billing, model-specific parameters, and provider URL protection.
- Validation: targeted frontend Oxfmt/Oxlint, production `bun run build`, and `git diff --check` passed. Go formatting/tests were unavailable because the Go toolchain is not installed locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-27 - Present Image Studio results as conversational generations

- Local reason: Image Studio results used a full-width square grid with a results header and top clear action, and requests left the workspace empty while generation was in progress.
- Changed: added persisted generation entries with prompt/model metadata and loading, complete, and error states; inserted an in-place loading placeholder on submit, updated it with returned images or a retryable error, removed the results count and top clear controls, and constrained images to a conversational column while preserving their natural proportions.
- Preserved: existing image request builder, model-specific parameters and request preview, contextual editing, attachment handling, bottom composer controls, image downloads, and legacy persisted image history through automatic migration.
- Validation: targeted Oxlint, production `bun run build`, and `git diff --check` passed. Go validation was not needed for this frontend-only change.
- Commit/push: commit `65e27c2e0` pushed to `origin/main`.

## 2026-09-27 - Complete GPT image parameter bounds and editable size presets

- Local reason: GPT image models need a stricter provider contract than the shared image defaults: `n` 1-10, quality values through `xhigh`/`max`, and constrained custom dimensions.
- Changed: GPT image capability profiles now expose the provider-specific count, quality, common 1K/2K/4K size presets, and OpenAI output options; non-GPT profiles no longer expose `n` in Studio, including the generic fallback; request validation enforces `auto` or 16-aligned `WIDTHxHEIGHT`, 3840px maximum side, 1:3–3:1 aspect ratio, and 655,360–8,294,400 pixels; multipart GPT defaults use `auto`; the Studio size field now supports both preset suggestions and custom input; added regression coverage for capability exposure and validation boundaries.
- Preserved: non-GPT image provider parameter rules, generic image billing bounds, existing Studio history/edit behavior, protected project identifiers, and unrelated untracked files.
- Validation: frontend production build, targeted Oxlint/Oxfmt, and `git diff --check` passed. Full frontend typecheck remains blocked by existing missing test dependencies and unrelated type errors. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `f6a79b73d1e62b1cc6d2e556b0019fabad66b794` pushed to `origin/main`; the first push attempt hit a remote ref-lock race, and the retry confirmed the remote was already up to date.

## 2026-09-27 - Show public image API paths in request preview

- Local reason: the Studio request preview showed internal `/pg/images/*` routes, which are not the customer-facing API contract.
- Changed: preview endpoint labels and generated cURL now use `/v1/images/generations` or `/v1/images/edits` for OpenAI-compatible image requests, and `/v1beta/models/{model}:generateContent` for Gemini image models; updated the preview description and translations.
- Preserved: actual Studio request routing, request payload construction, reference-image redaction, model selection, and protected project identifiers.
- Validation: targeted image-playground Oxfmt/Oxlint, frontend production build, and `git diff --check` passed. Full frontend typecheck remains blocked by existing missing test dependencies and unrelated type errors. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: included in source commit `f6a79b73d1e62b1cc6d2e556b0019fabad66b794`, pushed to `origin/main`.

## 2026-09-27 - Fix Studio image edit model routing

- Local reason: Image Studio edit requests sent multipart form data to `/pg/images/edits`, but channel distribution only extracted multipart model names for the public `/v1/images/edits` path, causing edits to fail with an empty-model error.
- Changed: apply the image generation/edit model extraction to both public and Studio paths, preserve the selected Studio group for image edits, validate multipart parsing errors, and cover the Studio GPT image edit request with a middleware regression test.
- Preserved: existing `/models` routing, Chat Playground behavior, public image API behavior, image request validation, billing, and protected project identifiers.
- Validation: frontend Oxfmt check and `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `fe1640fa3` pushed to `origin/main`.

## 2026-09-27 - Handle browser multipart boundaries for Studio edits

- Local reason: the first routing fix still relied on an exact multipart Content-Type comparison, while browser requests include a boundary parameter and could bypass model extraction.
- Changed: detect multipart requests by the Content-Type prefix and read `model`/`group` directly from the reusable multipart form before channel selection.
- Preserved: public image routes, Chat Playground, request validation, billing, and protected project identifiers.
- Validation: `git diff --check` passed. Go tests/gofmt could not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `d9f5edf7c` pushed to `origin/main`.

## 2026-09-27 - Fix multipart form compilation in Studio routing

- Local reason: the GHCR build exposed that `multipart.Form.Value` is a `map[string][]string`; the routing fix incorrectly called a nonexistent `.Get` method.
- Changed: read the first value from multipart `model` and `group` fields with an empty-value guard.
- Preserved: Studio/public image routing, Chat Playground behavior, billing, request validation, and protected project identifiers.
- Validation: `git diff --check` passed; CI compilation is the required Go validation because Go is unavailable locally.
- Commit/push: source commit `6858f1048` pushed to `origin/main`.

## 2026-09-26 - Persist Image Studio history across navigation

- Local reason: Image Studio kept generated images only in React state, so leaving and re-entering the route cleared the history.
- Changed: added user-scoped IndexedDB persistence with a localStorage fallback for generated images, prompts, edit reference selection, and image generation parameters; clear actions remove the persisted state.
- Preserved: image generation/edit requests, model and group selection, attachment handling, and the existing Chat Playground storage.
- Validation: Oxfmt, Oxlint, production frontend build, and `git diff --check` passed. Full Go validation was not needed for this frontend-only change.
- Commit/push: commit `4d380a064` pushed to `origin/main`.

## 2026-09-26 - Allow access-token authentication in playground relay

- Local reason: Image Studio requests authenticated with the dashboard access token were rejected by the legacy playground guard before reaching the image relay.
- Changed: removed the obsolete access-token rejection from `controller/playground.go`; session and access-token authenticated playground requests now use the same relay and playground billing path.
- Preserved: playground model/group selection, image generation/edit routing, quota handling, and the existing authentication checks in `middleware.UserAuth`.
- Validation: Go formatting/tests unavailable because the Go toolchain is not installed locally; frontend behavior is unchanged by this backend-only fix.
- Commit/push: commit `54db53e46` pushed to `origin/main`.

## 2026-09-26 - Match Image composer controls to Chat composer

- Local reason: the Image Studio composer should use the same control placement and responsive behavior as the Chat composer.
- Changed: aligned the Image composer into Chat's left tools and right model/send groups; added a Parameters popover for image count, size, and quality; wired the attachment button to accept a reference image and kept the clear-results action in the left tool group.
- Preserved: contextual image editing, model/group selection, generated image history, downloads, and the existing Chat composer.
- Validation: changed frontend files passed Oxfmt, Oxlint, targeted typecheck, and production build; locale JSON and `git diff --check` passed. Go tests/gofmt remain unavailable because the Go toolchain is not installed locally.
- Commit/push: commit `b267b8826` pushed to `origin/main`.

## 2026-09-26 - Add contextual image editing in Image Studio

- Local reason: image generation models can use a previous image as context for iterative edits, so the Image Studio needs a conversational edit flow.
- Changed: added `/pg/images/edits`; the Image Studio keeps generated results, selects a reference image, sends OpenAI-compatible edits as multipart form data, and sends Gemini/Vertex edits as JSON data URLs; Gemini image adapters now convert the reference into `inlineData` for `generateContent`.
- Preserved: first-generation behavior, image model/group loading, count limits, MIME-aware downloads, billing flow, Chat layout, and existing standard image routes.
- Validation: changed frontend files passed Oxfmt, Oxlint, and targeted typecheck; production build passed. `git diff --check` passed. Go tests/gofmt were not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-26 - Align image playground with chat playground layout

- Local reason: keep the Image workspace consistent with the Chat workspace after adding the image generation flow.
- Changed: replaced the image page's two-column card layout with the Chat page's full-height conversation area and centered bottom prompt composer; moved image model, group, count, size, and quality controls into the composer while preserving generated image previews, downloads, and clear actions.
- Preserved: image generation API behavior, model/group loading, Gemini count limits, MIME-aware downloads, authentication guards, and Chat playground layout.
- Validation: changed-file Oxfmt and Oxlint passed; frontend production build passed. Full typecheck remains limited by existing unrelated repository errors and missing test dependencies.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-26 - Add model-aware image playground parameters and request preview

- Local reason: image models expose different generation/edit parameters; the Image Studio needed per-model controls, independent parameter switches, persistent values, and a request preview suitable for reuse in other clients.
- Changed: added an authenticated image-model capability endpoint with conservative channel intersections; added provider-aware parameter profiles for OpenAI, Gemini/Vertex, xAI, MiniMax, Ali, SiliconFlow, Replicate, and Jimeng; added capability-driven parameter controls and per-group/model/operation persistence; added a shared request builder used by generation, edit, JSON preview, and cURL preview; expanded multipart parsing for provider parameters while preserving image count validation and `dto.MaxImageN` billing bounds; converted browser attachment URLs to data URLs for Gemini edits; added backend capability regression tests and localized UI strings.
- Preserved: the existing `/models` route and Models page, Chat Playground behavior, image history persistence, group/model selectors, access-token handling, and upstream provider adapters. Preview output uses `<your-token>` and omits reference image contents.
- Validation: targeted image-playground Oxlint passed; frontend production build passed; `git diff --check` passed. Full frontend typecheck remains blocked by existing missing test dependencies and unrelated type errors. Go tests/gofmt could not run because Go is not installed locally. Untracked logs, reports, lockfiles, and helper files were deliberately excluded.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-24 - Add Studio dropdown to top navigation

- Local reason: group the existing chat and image playground entries under the `Studio` top navigation menu to match the updated product layout.
- Changed: replaced only the top-level `Chat` header link with a `Studio` dropdown containing `Chat` (`/playground`) and `Image` (`/image-playground`) entries; preserved all other top navigation links and routes.
- Preserved: existing backend HeaderNavModules visibility and authentication behavior, sidebar navigation, and all unrelated header actions.
- Validation: changed-file Oxlint, Oxfmt, typecheck, and `git diff --check` passed. Production build was started but the local process ended before emitting a completion status.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-24 - Reorganize Studio sidebar navigation

- Local reason: make the workspace hierarchy clearer by grouping chat, image generation, and configured chat application shortcuts under a Studio sidebar section.
- Changed: renamed the sidebar group to `Studio`; renamed the existing Playground item to `Chat`, the image playground item to `Image`, and the dynamic client shortcut item to `Chat Apps`; updated the sidebar module settings labels and descriptions in English and Chinese.
- Preserved: existing `/playground` and `/image-playground` routes, dynamic preset behavior, route guards, and the `chat.playground` / `chat.chat` sidebar permission keys for backward compatibility.
- Validation: changed-file Oxlint, Oxfmt, frontend production build, locale JSON parsing, and `git diff --check` passed. Full repository lint and Go tests remain limited by the existing unrelated frontend lint errors and unavailable Go toolchain.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-24 - Add image generation playground relay support

- Local reason: add a dedicated image-generation Playground route for OpenAI-compatible image models and Gemini generateContent image models.
- Changed: registered `/pg/images/generations`; reused Playground authentication, group selection, image request validation, billing, and OpenAI image responses; converted Gemini and Vertex Gemini image requests to `generateContent` and their inline image responses to `data[].b64_json` while preserving `mime_type`; forced that native conversion for both Playground and standard image routes when pass-through is enabled; added strict Gemini image-model suffix recognition plus `nano-banana` support and regression coverage for the requested GPT Image names; added the authenticated `/image-playground` page with group-scoped model loading, prompt/size/quality/count controls, full-image preview, MIME-aware download, and image generation results.
- Preserved: existing chat Playground behavior, standard `/v1/images/generations`, Imagen `predict` conversion, OpenAI-compatible image adapters, and sidebar visibility settings for the existing Playground module. Gemini generateContent image requests reject streaming and counts above one after model mapping, including aliases.
- Validation: added route-mode, model endpoint, request bounds, mapped-model compatibility, native Gemini/Vertex pass-through selection, Gemini request conversion, Gemini response MIME conversion, and image response conversion regression tests. Changed-file Oxlint and Oxfmt, frontend production build, locale JSON parsing, and `git diff --check` passed; repository-wide Oxlint still reports existing failures in unrelated files. Repository-wide `copyright:check` reports existing unrelated files needing header updates; none of the new image-playground files are listed. Go tests and gofmt could not run because the Go toolchain is unavailable locally; full frontend typecheck remains blocked by existing unrelated type errors and missing test dependencies.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-22 - TypeSafe task pricing display and native performance samples

- Local reason: token usage expressions using `u()` failed frontend preview, displayed empty pricing tiers, and successful native synchronous requests did not enter performance metrics.
- Integrated: preview input/output token usage meters with task USD scaling; recognize `u("input_tokens") * price / 1000000` and output-token equivalents as per-million prices in the shared tier parser. Record native synchronous successes and native submission failures through the existing performance recorder.
- Preserved: backend billing expressions, pre-consume/settlement arithmetic, Sora/legacy protocol paths, protected identifiers, and unrelated untracked files. Structured answers do not fabricate output tokens or TPS. Existing historical metrics are not backfilled. Other task usage meters remain explicitly unsupported by this token estimator.
- Validation: targeted frontend lint passed; Bun execution verified the configured expression yields inputPrice 0.042 and scaled preview cost 16.884 for 402 tokens. Full typecheck is blocked by existing missing testing-library/vitest dependencies and unrelated type errors. Go is unavailable locally; backend runtime validation remains pending.
- Frontend production build: `bun run build` passed. Historical success rates will change as new samples arrive; prior failures remain in the selected time window.
- Commit/push: source commit `dfcb049db` (`fix(typesafe): show usage pricing and record native metrics`) pushed successfully to `origin/main`. GitHub Actions image publication and deployment verification remain pending. This status is recorded in a documentation-only follow-up commit.

## 2026-09-22 - Complete SystemOne runtime contract and gate image publication

- Local reason: earlier fixes only checked JavaScript syntax and missed required query/native exports and host response contracts, causing startup panics and incorrect synchronous completion.
- Integrated: TypeSafe 1.1.1 exposes all required hooks and native route members, decodes the host JSON envelope, forwards mapped upstream names from the canonical request, uses `/v1/systemone` for both upstream kinds, returns `taskData` and `immediate`, and supplies bounded estimate/actual usage hooks. Polling fails explicitly without resubmitting requests.
- Preserved: Jev and Laya support, synchronous answers, gateway-facing routing, existing database overrides, Sora customizations, and existing pricing expressions. Database overrides still take precedence; existing installations must select the built-in version to use this source.
- Validation: 20 deterministic fixtures passed under Node; `git diff --check` passed. No local Go toolchain or Docker build. Docker builder now runs `go run ./cmd/check-task-plugins`, exercising all embedded registration plus the same fixtures in the real Go runtime before image publication. CI result remains pending.
- Commit/push: source commit `828d174a6` successfully pushed to `origin/main`. Go-runtime validation and image publication are pending GitHub Actions; this documentation-only follow-up records the confirmed source push.

## 2026-09-22 - TypeSafe/Laya model mapping compatibility

- Local reason: the structured-decision plugin rejected channel model aliases because it validated `upstreamModel` instead of the gateway model, and did not declare Laya.
- Integrated: added the built-in TypeSafe plugin template with `laya`, gateway-model validation, upstream model forwarding for mappings such as `jev-1.13.0` to `jev-1.13`, synchronous rendering, and bounded `usage.input_tokens` extraction.
- Preserved: `/v1/systemone` routing, vendor/new-api URL handling, native synchronous answers, and token-based billing usage.
- Validation: JavaScript syntax check and `git diff --check`; full Go test suite unavailable because Go is not installed locally.
- Commit/push: source commit `c5f9f34a5` created; push pending until this log entry is amended with the final publication status.

## 2026-09-22 - Fix TypeSafe embedded plugin startup metadata

- Local reason: startup validation rejected the embedded TypeSafe plugin because token usage schemas require usage examples.
- Integrated: added bounded `input_tokens` usage examples so the plugin registry accepts the built-in plugin.
- Preserved: model mapping, Laya support, synchronous responses, and billing usage extraction.
- Validation: JavaScript syntax check and `git diff --check`; Go toolchain unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-22 - Fix TypeSafe task result hook registration

- Local reason: plugin registration still required the standard `parseTaskResult` export for task plugins, including synchronous native routes.
- Integrated: added `parseTaskResult` as a compatibility delegate to the synchronous response parser.
- Preserved: native synchronous rendering and usage extraction.
- Validation: JavaScript syntax check and `git diff --check`; Go toolchain unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-22 - Complete TypeSafe query hook contract

- Local reason: the plugin registry requires `buildQueryRequest` for every non-batch task plugin, including synchronous native routes.
- Integrated: added a compatible query request hook delegating to the SystemOne request builder.
- Preserved: synchronous native response behavior and model mapping.
- Validation: JavaScript syntax check and `git diff --check`.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-22 - Decisions output modality

- Local reason: add the requested Decisions output category and supplied SVG icon.
- Changed: default model plaza tabs, counts, filtering, card icons, detail labels, admin metadata output selection and table labels; translated Decisions in all seven supported locales.
- Preserved: existing modalities, input choices, pricing, billing, database storage and classic frontend.
- Validation: default frontend production build, seven locale JSON/key checks and git diff --check passed; browser interaction not tested. No backend changes.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-22 - Recognize zero base prices as free on model cards

- Local reason: zero input/output prices did not show the free badge unless the group multiplier was also zero.
- Changed: share free classification between card badges, green prices and the free/discount filters; recognize explicit zero token/request pricing while excluding dynamic-expression and Sora placeholders.
- Preserved: quota calculations, settlement, group selection and existing discount styling; no backend changes.
- Validation: eight targeted free-pricing regression cases and frontend production build passed; browser interaction not tested.
- Commit/push: bundled with Decisions output modality in e6c9bd49e; verified GitHub origin/main matches this commit via git ls-remote. Push reported a concurrent ref update after the remote had reached the target commit.

## 2026-09-22 - Add explicit per-plugin marketplace updates

- Local reason: built-in marketplace cards only showed a non-interactive "Updates with the system" badge, while this fork intentionally keeps gateway and customized plugin updates independent.
- Integrated: every marketplace card now exposes its own install, review-and-upgrade, or reinstall action. The existing source/diff review flow updates only the selected plugin, retains previous database versions for rollback, and states that channels and credentials remain unchanged while active plugin source is replaced.
- Preserved: integrity verification, conflict preflight, version history, factory fallback, channel configuration, and all other plugins remain untouched by a single-plugin action.
- Validation: targeted oxlint, production build, locale JSON parsing, and `git diff --check` passed. Full typecheck remains blocked by pre-existing missing test dependencies and unrelated pricing, wallet, system-settings, and task-plugin type errors; none point to the files changed here.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-21 - Return native synchronous plugin responses

- Local reason: TypeSafe completed synchronously, but the task submission presenter ignored the pinned native renderer and returned a generic queued task envelope.
- Integrated: native submissions now render the persisted public task view through the pinned route's native renderer after submission and settlement. TypeSafe returns its answers and usage directly; rendering failures return JSON errors rather than a misleading queued response.
- Preserved: immediate terminal status persistence, actual-usage settlement, consume logs, refunds, private task identity filtering, existing Sora/OpenAI video and legacy response paths. No billing arithmetic or plugin source was changed.
- Validation: added a native synchronous answers/usage response regression test; existing legacy and already-written response tests retained. `git diff --check` passed. Go tests could not run because Go is not installed locally; compilation and live verification remain pending.
- Commit/push: source commit `2704500f3` (`fix(typesafe): render synchronous native responses`) pushed successfully to `origin/main`. GitHub Actions image build and live verification remain pending; no local image build. This publication record accompanies a documentation-only follow-up commit.

## 2026-09-21 - Register TypeSafe native task route

- Local reason: TypeSafe marketplace metadata declared `/typesafe/v1/systemone`, but the HTTP router only registered host protocol endpoints, so requests fell through to the web frontend.
- Integrated: registered the gateway-facing TypeSafe POST route as `/v1/systemone` with plugin pinning, authentication, rate limiting, task preparation, distribution, and billing; missing-plugin responses now return explicit JSON 404 errors.
- Preserved: vendor channels append `/v1/systemone` to their configured base URL, so ZenMux and ModelVerse use `https://zenmux.ai` and `https://api.modelverse.cn` respectively.
- Validation: added route registration and missing-plugin regression tests; `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-21 - Accept marketplace route retainResult metadata

- Local reason: the official TypeSafe 1.0.0 task plugin was rejected because its route manifest declares the optional `retainResult` field.
- Integrated: task-plugin route metadata parsing now accepts and validates `retainResult` as a boolean, preserving the value in the route descriptor for host compatibility.
- Preserved: existing routing, task lifecycle, billing, and protected project identifiers.
- Validation: `git diff --check` passed. Go tests were not run because the Go toolchain is unavailable in this environment.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-21 - Repair task plugin binding compilation

- Local reason: GHCR build of the previous binding batch failed with four `undefined: jsplugin` errors in `controller/channel.go`.
- Fixed: import `github.com/QuantumNous/new-api/pkg/jsplugin` where channel validation uses its registry and upstream constants.
- Preserved: all binding, routing, billing and frontend behavior; protected identifiers and unrelated worktree files. No additional upstream feature is integrated or deferred by this import-only fix.
- Validation: source references and package declaration checked; `git diff --check` passed. Local Go compilation remains unavailable because Go is not installed. The preceding frontend production build passed; this fix changes no frontend source.
- Commit/push: this entry accompanies the `fix(channel): import task plugin registry` source commit; push and CI verification pending.

## 2026-09-21 - Task plugin capability-aware video pricing

- Upstream reference: 65d3a2171.
- Integrated: Doubao Seedance and Alibaba Wan task plugins now derive usage schemas and pricing profiles from each model's supported resolutions and audio/reference-video capabilities. Unsupported resolutions are rejected before submission; omitted resolutions use the profile's highest supported tier; completion usage ignores out-of-profile values. Audio facts are included for the supported Seedance/Wan models.
- Deliberately preserved: local plugin routing, image handling, quota validation/saturation, billing settlement, and protected project identifiers. Upstream test additions were not copied because the Alibaba test path is already an untracked local file and frontend pricing files use a different local architecture.
- Validation: `git diff --check`; JavaScript tests were not run because the required task-plugin runtime/toolchain is unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-21 - New API channels bind multiple task plugins

- Upstream reference: `4c34f25a4` (`feat(channel): bind multiple task plugins to New API channels`). This is a selective integration of the channel binding, plugin metadata, routing identity, polling and frontend configuration changes.
- Integrated: New API channel settings now support `task_extend_plugin_keys`; bindings are validated against registered plugins that declare `meta.upstreams: ["new_api"]`, deduplicated for comparison, and protected by `task_plugin.bind` when added, copied or changed. Existing type-61 single-plugin channels remain supported.
- Integrated: distributor selection, task private data and polling retain the selected channel/plugin identity; New API plugin requests use gateway Bearer authentication while vendor plugin authentication remains unchanged. Plugin disable unbinds the plugin from type-60 channels without disabling those gateway channels.
- Integrated: default frontend exposes a multi-select for compatible New API task plugins, persists normalized bindings, and adds/removes declared plugin models while preserving custom models. Task plugin option responses now expose upstream declarations.
- Adjusted: Alibaba and Doubao retain the local video capability/pricing implementation and declare New API compatibility. Unsupported `retainResult` metadata and the unimplemented `openai_image` claim/export were removed or disabled so the current host registry remains consistent.
- Deferred: upstream OpenAI image protocol activation (`03563a4a7`) remains a separate batch because this host still needs image protocol registration, multipart indexed file references, synchronous polling, artifact handling and image quantity billing. No image protocol route is advertised by this batch.
- Preserved: quota saturation and billing settlement safeguards, task retry/disconnect semantics, cross-database behavior, protected project identifiers and unrelated user worktree files. No database migration is required; bindings remain in channel setting JSON.
- Validation: `git diff --check` passed. Go tests, compilation and `gofmt` could not run because no Go toolchain is installed locally. The repository's local `oxfmt`/`oxlint` binaries were unavailable, so targeted frontend format/lint could not run; frontend source was checked by static inspection. CI compilation and frontend checks remain required.
- Source commit: `1b15466ba` (`feat(channel): bind multiple task plugins to new api`). Pushed to `origin/main` and verified by the successful push command.
- GitHub Actions compilation and frontend checks remain pending; local Go tests and targeted formatter/linter binaries were unavailable.

## 2026-09-21 - First frontend fixes from upstream 9a0be8750

- Upstream reference: 33320407f (OIDC save isolation), 2d7aef741 (CC Switch model dropdown), c49972441 and a5bf94022 (mobile dialog viewport fallbacks and editor follow-up), a89037d0b (linked-account OAuth verification).
- Integrated: OIDC discovery now runs only when its URL changes or OIDC is newly enabled; invalid URLs are attached to the form and switch to the OIDC tab. CC Switch uses the default Combobox/Input controls with accessible labels and no mobile spacer. Dialog and alert-dialog primitives use dynamic viewport height/center fallbacks with safe-area CSS variables.
- Already present or not applicable: linked-account OAuth verification is not present in the local default frontend verification contract, which currently exposes only 2FA and passkey methods; no speculative OAuth flow was added.
- Deliberately preserved: local auth method model, protected project identifiers, custom dialog content behavior, and all untracked user files.
- Validation: targeted frontend format/lint checks and git diff --check; full frontend typecheck/build limitations are recorded below if encountered.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-20 - Selected upstream safety, image billing, and protocol fixes

- Review reference: previous explicit review point 385d2dfd1; fetched upstream main 972aed1972820389ea0b603ca58f03f846fbf790 (59 subsequent commits). This is a selective batch, not a claim that the entire range is integrated.
- Integrated/adapted: 07578faf2 counts OpenAI image payloads (including object-shaped data and split URL/base64 responses), preserves bounded image quantities, and forwards JSON fallback images through SSE. e2bb05f70 maps output image-token details into canonical billing usage; added the missing optional OutputTokensDetails DTO dependency.
- Integrated/adapted: a8ed7f7c5 supplies per-family Hailuo usage profiles and resolution choices. Existing submission, polling, usage facts, settlement and older expression inputs are deliberately preserved; runtime functions are byte-equivalent after newline normalization.
- Integrated: 610334dbd requests usage for supported cross-protocol Chat streams; 8e5e09166 forwards Ollama terminal-frame content/tool calls; 3e8c358da preserves Zhipu reasoning_effort; 62f8db775 prefers USD DeepSeek balances with validated CNY conversion fallback; 76f7dafd2 accepts mixed-case audio extensions.
- Adapted: 81336fc69 rejects unimplemented Gemini :countTokens before authentication/channel selection. fa90b2312 fixes case-insensitive thinking-level validation and canonical effort recording on the local Gemini request path; upstream-only reasoning-host refactors are not copied.
- Security adaptation of 2906e4f77: permanent numeric GitHub IDs still authenticate normally. A legacy username match no longer rewrites a binding or authenticates; it records a security audit and asks the user to sign in independently and explicitly relink. Numeric login names cannot select another account by legacy matching. Explicit binding no longer treats reusable usernames as proof of an existing permanent binding.
- Deferred security compatibility: upstream verified-email and transactional second-factor automatic migration depend on the newer account-security flow. They are not integrated; legacy-only users need another login/recovery method to relink. This intentionally favors refusing unverifiable legacy authentication over importing an incompatible session architecture.
- Already present and preserved: image-count ceiling and disconnect count protection, quota saturation guards/audit, legacy plugin fact validation, Sora per-request/audio pricing, group/customer ratios, wallet/payment behavior, existing frontend themes and protected identifiers.
- Deferred: 6237d9d77 model limiter reservations depend on the new protocol-outcome classification; evaluate with that batch. Responses WebSocket, request policies, metrics/outcome refactors, remaining frontend changes and Passkey multi-domain remain separate work. Intentionally not applied: 55a6cd2a4 interrupted-stream estimated charging, which conflicts with the local client_gone billing safeguards.
- Validation: git diff --check passed; Node execution checked all 10 Hailuo model profiles, sample fields, legacy usage facts, H3 duration rejection and unchanged runtime functions. Added/adapted Go regression tests for image counts/usage, cross-protocol stream options, Ollama final frames, GitHub account isolation/audit, Hailuo profiles, Gemini route/effort, Zhipu effort, DeepSeek balances and audio extensions. Go tests, gofmt and compilation could not run because no local Go toolchain is installed; no toolchain or Docker image was installed/built. CI compilation remains required; Node checks do not validate the Go plugin host.
- Commit/push: pending source commit and remote verification; publication record follows separately.

## 2026-09-20 - Publication record for selected safety/protocol batch

- Source commit: b24c61705fb50435a6fb5c38578af70c8039bee8.
- Push verification: git ls-remote confirmed origin/main equals the source commit. The push reported a concurrent ref-lock update, but the remote already contains the exact intended commit.
- GitHub Actions: Publish Docker image (GHCR), run 35466628041, was in progress when checked; build success and image publication are not yet verified. Go regression tests remain unexecuted locally.
- This documentation-only follow-up records the verified source publication; its own push is pending remote verification.

## 2026-09-20 - Selected upstream plugin privacy and response diagnostics

- Review reference: upstream main 972aed1972820389ea0b603ca58f03f846fbf790; this is another selective batch, not a full upstream merge.
- Integrated: 7209b6db9 removes task-plugin keys and administrator instructions from public no-channel errors; candidate keys remain in request-correlated server warnings. Updated all three backend locales.
- Integrated: 129f21b69 normalizes invalid UTF-8 before JSON-state encoding, including appendText, while preserving encoded-byte limits, failed-state behavior and rejection of invalid keys/paths.
- Integrated/adapted: e04c05c2b permits 0.0001 increments in default-theme group/recharge ratios and tool prices. The local log group filter already uses sensitiveInputClass and is not the upstream portaled combobox; that privacy fix is already present/not applicable.
- Integrated/adapted: ed7c4e35d plus 972aed197 records requested, mapped and upstream-reported models before conversion on local OpenAI/Responses, Claude and Gemini paths. Retains the first mismatch, accepts case/version/provider-path aliases, and clears observations on channel retry. Diagnostics are deliberately nested under admin_info.response_model and displayed only for administrators in default-theme model badges/details; unlike the upstream public metadata, local channel privacy is preserved. No routing, billing model, or downstream response is changed. Upstream-only handlers absent from this architecture are not imported.
- Integrated: 946c730ed replaces repeated Claude tool-name scans with one-pass indexing and deferred result resolution, retaining forward references, first duplicate matches and explicit tool-result names.
- Local maintenance: fixed existing lint errors in the touched log components (type-only import, nullable price narrowing, nested conditionals and stable field keys); immutable repeated audit lines retain occurrence-based keys with a documented lint exception. Added all new UI translations for seven supported locales.
- Preserved: quota saturation/audit, client-disconnect safeguards, Sora/audio/image billing, group/customer ratios, wallet/payment behavior, both frontend themes, existing provider icons, and protected project identifiers. Unrelated untracked files were not included.
- Deferred/intentionally skipped: model limiter/outcome refactors, Responses WebSocket, request policies, new channels and broader UI migrations remain separate batches; interrupted-stream estimated charging remains intentionally excluded.
- Validation: frontend response-model regression test and targeted lint passed; seven locale JSON files and new keys verified; git diff --check passed. Final production rebuild passed after lint cleanup. Typecheck remains blocked by existing repository errors (including missing RequestRuleTrace export and test dependencies), not errors in the new diagnostics implementation. Format check flags three existing files; checking their HEAD versions independently flags the same three. Large unrelated whole-file reformatting is deliberately avoided.
- Backend regression coverage added for UTF-8 codec independence/size boundaries, public plugin-error privacy, model mismatch retention/admin-only nesting/retry reset, OpenAI stream capture, and Claude tool-result resolution. Go tests, compilation and gofmt were not run because no Go toolchain is installed locally; no toolchain or Docker image was installed/built. GitHub CI compilation is still required.
- Previous batch CI: Publish Docker image (GHCR) run 35466684065 completed successfully.
- Commit/push: source commit pending; a publication record will identify its SHA and remote verification.

## 2026-09-20 - Publication record for plugin privacy/diagnostics batch

- Source commit: 62720004d41f9fc6ccc2d1760fff687ce4d69d91.
- Push verification: git ls-remote confirmed origin/main equals the source commit. Although the push command reported a remote temporary-pack error, the exact intended commit is present on origin/main.
- GitHub Actions: Publish Docker image (GHCR), run 35468936013, is in progress; successful compilation and image publication are not yet verified. Local Go tests remain unexecuted.
- This documentation-only follow-up records source publication; its own push will be verified against origin/main.

## 2026-09-20 - Model success limits and protocol outcomes

- Upstream reference: selective adaptation of d3874db61 (on-demand memory limiter allocation/LRU cleanup), 8b2c7105f (protocol outcome facts), 6237d9d77 (in-memory admission reservations and outcome-aware accounting), and only the necessary adapter observation portions of a5b40663d. Review reference remains 972aed197; no claim of full-range integration.
- Integrated: memory limiter initializes under its mutex, expires all stale timestamps, allocates on demand and cleans idle keys from the LRU tail. Active reservations survive idle-key eviction, complete once, consume the success window only on success, and release on failure/panic. Nonpositive capacities reject without allocation; disabled model success limits bypass reservations.
- Adapted: both memory and Redis success accounting observe response outcomes rather than HTTP status alone. Failed/cancelled outcomes, soft errors, client cancellation, transport errors and missing required terminal events are excluded. Normal output-token-limit truncation remains successful. Generic DONE is accepted as a terminal marker for compatible streams; adapters without explicit terminal requirements retain HTTP-success fallback.
- Adapted: OpenAI Chat/Completions, Responses (native, buffered, cross-converted and non-stream status), Claude message_stop and Gemini finish/error events populate diagnostic outcome state. The controller resets response state/context on each retry and publishes final errors even after HTTP 200. Upstream messages are not copied into structured outcome facts.
- Deliberately preserved: existing scanner disconnect draining, client_gone settlement safeguards, quota pre-consume/refund/saturation, image/Sora/audio/tool charging, group/customer ratios, wallet/payment behavior, metrics sampling, UI and protected project identifiers. No billing-path or frontend changes. Existing untracked user files remain excluded.
- Deferred: a5b40663d performance sampling/dashboard overhaul; Responses WebSocket, request policies and new channels. Redis distributed in-flight reservations are NOT supplied by upstream 6237d9d77 and are not introduced here: Redis retains its existing post-completion admission behavior, while sharing outcome-based success classification. Interrupted-stream estimated charging remains intentionally skipped.
- Validation: git diff --check passed. Added regression coverage for memory allocation/window expiry/concurrent initialization, reservation concurrency/idempotence/eviction, memory and Redis failure-vs-success/total limits, panic cleanup, disabled limits, cancellation, protocol outcomes, late errors, terminal truncation, retry reset and native adapter observation. Added a targeted GitHub Actions workflow using Redis and Go race detection; execution pending source push. Go, gofmt and local backend tests are unavailable on this machine; no toolchain or Docker build was installed/run locally. No frontend changes require a frontend build.
- Previous batch publication confirmed: GHCR run 35468979878 completed successfully for the publication-record commit; source-only run 35468936013 was superseded/cancelled.
- Commit/push: pending source commit and CI; publication record follows after remote verification.

## 2026-09-20 - Race-check follow-up for model limits

- Source 72a93500242eee6265f3dfd99c163a6e12f3f8f9 was pushed and verified on origin/main. CI run 35517712064 passed common, middleware (including live Redis), relay/common and all three adapter packages, but failed on historical scanner test configuration races, an actual logger rotation-counter race, and unrelated stale service task-test interfaces.
- Local prerequisite fixes: made logger rotation count/dispatch flags atomic and serialized the one scanner test that modifies global ping/timeout settings. Scanner goroutine panics now explicitly mark a failed outcome even if transport EOF was recorded earlier; transport end-reason and billing decisions are preserved.
- Validation scope: keep race detection for limiter/scanner/adapter regressions; run the new standalone Responses observer source/test pair separately from the stale service task test suite. Those task-suite compilation failures remain deferred and are not represented as passing. No task production code changed.
- Validation: git diff --check passed; revised CI pending. Commit/push: pending follow-up commit and verification.

## 2026-09-20 - Apply CI formatting and verify race fixes

- Follow-up e6b15f17cd1a4134d930a4042b5f4efa9c593122 was pushed and remote-verified. CI run 35518224196 passed all seven limiter/scanner/adapter package checks with race detection, including Redis and panic regressions. It then stopped on gofmt differences, so the standalone service observer check was not run.
- Applied the exact gofmt diff generated by the Go 1.26.1 CI job to the eight reported files; no runtime behavior changed. Local git diff --check passed. Full revised CI and independent observer check pending this formatting commit.
- Preserved all behavior from the selective limit/outcome batch and the existing protected identifiers. Commit/push: pending formatting commit and verification.

## 2026-09-20 - Verified publication of model limit/outcome batch

- Source commits: 72a93500242eee6265f3dfd99c163a6e12f3f8f9 (selective integration), e6b15f17cd1a4134d930a4042b5f4efa9c593122 (race fixes), and 16472336d9019510b6102b6c5038a9a4733ab18f (CI-generated formatting). git ls-remote verified the final source commit on origin/main despite the push reporting a concurrent ref update.
- Final regression CI: https://github.com/1412212638/OmniRouters/actions/runs/35518519868 completed successfully. All seven selected package suites passed with -race, live Redis integration passed, gofmt passed, and the independent Responses observer regression passed. The earlier runtime logger data race is fixed; tests retain their internal concurrency coverage.
- Remaining validation limitation: the unrelated full service task suite still has pre-existing obsolete TaskPollingAdaptor mocks and is not claimed as passing. Local Go tests were not run; the checks above ran in GitHub Actions using Go 1.26.1. Billing, UI and existing unrelated files are preserved.
- Image publication: run 35518224174 successfully published the behaviorally equivalent race-fixed source. Run 35518519870 for the final formatting commit remains in progress at this check; its result is not yet claimed.
- This documentation-only publication record uses [skip ci] to avoid cancelling/repeating the in-progress source image build. Its push is verified separately; it changes no executable source or workflow.

## 2026-09-18 - Free-form context and output capacity labels

- User request: accept and preserve text such as 1.05M, 1M, 128K, 128.00K.
- Added separate display text columns via additive GORM migration, retaining
  numeric columns for legacy clients and existing records. Admin editing converts
  old numeric values into editable text; clearing clears both display and fallback.
- Catalog and details prefer literal text; React renders text, never injected HTML.
  Preserved pricing/settlement, statistics, localization and pending summary layout.
- Extended persistence/clear regression coverage. Go unavailable; frontend build
  and diff checks passed. No live browser or database verification.
- Commit/push: `02c14a880` pushed to origin/main and verified with ls-remote;
  includes the pending summary-row layout. This follow-up records publication.

## 2026-09-18 - Match catalog usage row to reference

- Local request: place usage/cache values directly below the model name and
  above the description, with bold 18px numbers and muted 12px trailing labels.
- Removed label prefixes and the empty badge-row gap; retained discount badges
  alongside statistics, wrapping labels on narrow cards. Preserved all data and
  billing logic, capacity fields, localization and card-height changes.
- Validation: git diff --check and frontend production build passed. No browser
  visual verification.
- Commit/push: not requested, pending.

## 2026-09-18 - Publish model catalog metadata and usage batch

- User authorized committing and pushing this batch to origin/main, including
  the previously pending card-height change. Unrelated untracked files excluded.
- Validation: frontend production build passed in the implementation turn;
  seven locale key/JSON checks and final diff checks passed. Go unavailable;
  full typecheck blocked by existing errors. No live browser/DB verification.
- Feature commit: `619c7d682`; verified on origin/main via git ls-remote.
  Push reported a ref-lock race, but the remote already contained the exact
  feature commit. This documentation follow-up records the verified outcome.

## 2026-09-18 - Align catalog usage with all-time rankings

- User correction: catalog usage must use the rankings all-time totals, not 24h.
- Pricing now calls the same GetRankingQuotaTotals(0, now) aggregation as the
  all-time rankings, retaining historical data even when data export is disabled.
  All models are included, without the leaderboard's top-20 display limit.
- Updated seven locales to label cumulative usage. Retained cache-rate semantics,
  capacity metadata, pending card-height changes, and all billing behavior.
- Validation: source comparison with rankingTimeRange; locale JSON/key checks
  and git diff --check. Go unavailable; no live database verification.
- Commit/push: pending, not requested. Supersedes the 24h usage notes below.

## 2026-09-18 - Model plaza usage and capacity metadata

- Local reason: show usage, cache rate, context and maximum output on catalog cards.
- Added optional bounded capacity metadata to model create/update and pricing;
  existing GORM migrations plus additive column checks persist both fields.
- Catalog cards use 24h hourly quota-data totals, loaded once per pricing cache
  refresh, and the existing performance summary cache-rate calculation. Missing
  data displays a dash. Seven frontend locales include the new usage label.
- Preserved billing/settlement, cache-hit-only denominator, metadata matching,
  discounts, and the pending card-height adjustment. No per-card log queries.
- Usage follows existing platform aggregation and flush delays; disabled data
  export or missing records remain unknown. This is not lifetime usage.
- Validation: diff checks; locale key checks; metadata save/clear regression test
  added. Go is unavailable locally. Full TypeScript check is blocked by existing
  missing test dependencies and unrelated types. Frontend production build
  passed; all seven locale JSON/key checks passed. No browser visual verification.
- Commit/push: pending; user requested no push for this batch.

## 2026-09-17 - Publication record

- Local changes below (badge localization/gift icon and percentile card layout)
  committed as `fbcb3167d` and verified present on `origin/main` after fetch.
- Validation: diff check and seven locale JSON/key checks passed; no browser
  verification or frontend build. Existing unrelated files were not included.
- This entry supersedes the pending commit/push statuses in those two entries.

## 2026-09-17 - Align performance percentile cards

- Local reason: concatenated percentile text wrapped between labels and values.
- Changed: shared percentile card uses label/value pairs in four columns,
  falling back to two columns based on the card's available width.
- Preserved: data selection, percentile calculation, units and localization.
- Validation: diff check; no browser verification performed.
- Commit/push: not committed or pushed.

## 2026-09-17 - Correct model discount badge localization

- Local reason: remove time-limited wording and correct discount localization.
- Changed: model card labels use existing localized Free text, Chinese payment
  folds and percentage savings in other languages; use the supplied gift SVG.
- Preserved: pricing calculations, eligibility, filtering and badge gradients.
- Validation: all seven locale JSON files parsed and badge keys verified;
  `git diff --check` passed. Bun lint returned no verifiable output;
  no frontend build or browser verification performed.
- Commit/push: not committed or pushed.

## 2026-09-13 - Restore route compatibility after pricing sync

- Local reason: the pricing preview sync had also replaced the existing API
  router with authentication, audit, and Passkey routes whose implementations
  are not present in this branch, causing the Docker Go build to fail.
- Changed: restored the known-good router baseline, retained the three-batch
  model-pricing preview endpoints and task-plugin/channel routes, and restored
  existing email, ticket, payment, and audit compatibility routes.
- Preserved: Sora/audio billing, group discounts, wallet/payment behavior,
  plugin permissions/upload controls, and the existing classic/default UI.
  Passkey multi-domain and standalone upstream audit-log redesign remain
  intentionally skipped.
- Validation: source-level symbol audit and `git diff --check`; no local Go
  compilation or Docker build was run. GitHub Actions remains authoritative.
- Commit and push status: pending.

## 2026-09-13 - Add per-group performance tabs

- Local feature: model performance details now provide an `All groups` view and
  per-group tabs when at least two groups have data; cards and trend charts
  switch together, while single-group models keep the compact layout.
- Preserved existing performance collection, billing, permissions, and table
  views.
- Validation: `git diff --check`; frontend build and Go tests were not run.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-13 - Restrict TTFT statistics to successful streaming samples

- Local fix: TTFT averages and percentile samples now require a successful
  streaming request with a recorded first response. Failure samples continue
  contributing to latency and success-rate metrics only.
- Preserved billing, TPOT, and existing percentile minimum-sample behavior.
- Validation: `git diff --check`; Go tests were not run because Go is not
  installed in the local environment.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-13 - Restore pricing catalog metadata and creation ordering

- Local fix: pricing responses now include model creation time, input/output
  modalities, and vendor display metadata; catalog output is sorted by creation
  time descending with a stable name tie-breaker.
- Preserved model filtering, group pricing, dynamic pricing, and performance
  display behavior.
- Validation: `git diff --check`; Go tests were not run because Go is not
  installed locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Fix model pricing page 500 on legacy empty options
  - Local fix: treat empty/null pricing Option values as unconfigured empty maps and emit a diagnostic error log with the affected key.
  - Preserved: all existing pricing expressions, Sora/audio billing, group discounts, plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Resulting source commit: `b249e2597`; push status: pushed to `origin/main`.

- 2026-09-13 - Harden model pricing snapshot against legacy non-object options
  - Local fix: invalid/non-object legacy pricing option values are treated as unconfigured for reads, with key-specific diagnostic logging; stored values are not overwritten.
  - Preserved: valid pricing data, billing expressions, Sora/audio billing, group discounts, plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: implementation committed as `02d0e5069` and pushed to `origin/main`; GitHub Actions is the remaining build verification.
- 2026-09-15 - Align announcement management ordering with timeline
  - Local change: system announcement management list now sorts publish dates from oldest to newest, matching the timeline view.
  - Preserved: timeline ordering, announcement content, types, and expand/collapse behavior.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Prevent model pricing snapshot panic on malformed completion ratio
  - Local fix: guard the display-only audio comparison against missing/non-finite completion ratios instead of using an unsafe type assertion.
  - Preserved: actual billing, valid pricing, Sora/audio charging, group discounts, plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Fix MySQL reserved-key query causing options/model-pricing failures
  - Local fix: use the dialect-safe quoted Option key column when reading the Waffo Pancake unit price from the options endpoint; this prevents MySQL 1064 errors from breaking pricing settings.
  - Preserved: existing payment amounts, billing calculations, pricing expressions, Sora/audio billing, and other payment providers.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Fix billing model pricing page initialization crash
  - Local fix: include the plugin billing expression option in the billing settings defaults so the model pricing editor receives the complete pricing contract.
  - Preserved: existing model pricing, task plugins, Sora/audio billing, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Begin frontend model pricing snapshot integration
  - Local change: added typed snapshot/conversion API clients and initiated snapshot querying in the model pricing card; legacy option data remains the fallback during migration.
  - Preserved: existing editor, save behavior, Sora/audio pricing, group discounts, plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Add model pricing snapshot adapter boundary
  - Local change: added a typed adapter that maps snapshot options to the legacy editor fields with field-level fallback; no save or billing behavior changes yet.
  - Preserved: existing model pricing editor, Sora/audio billing, plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Connect model pricing snapshot adapter to editor reads
  - Local change: model pricing editor now prefers the snapshot option maps and falls back per field to legacy system options; existing save behavior is unchanged.
  - Preserved: JSON editor, Sora/audio billing, task plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Add model pricing conversion preview UI
  - Local change: model pricing editor now exposes a conversion preview action for legacy pricing and applies the returned expression to the draft without saving automatically.
  - Preserved: existing save flow, Sora/audio pricing, task plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Preserve request rules in conversion preview
  - Local change: conversion preview now splits combined expressions using the shared parser before populating billing and request-rule editor state.
  - Preserved: existing save flow and all billing/payment customizations.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-13 - Re-fetch pricing snapshot after model pricing saves
  - Local change: successful model pricing updates now invalidate and refetch the snapshot query so subsequent rendering uses server-persisted values.
  - Preserved: existing option writes, Sora/audio billing, plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Make pricing conversion preview confirmation-based
  - Local change: conversion results now appear in a review dialog and are applied to the draft only after confirmation; no automatic save occurs.
  - Preserved: existing pricing, Sora/audio billing, task plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add conversion preview translations
  - Local change: added English and Chinese translations for the conversion preview action, review dialog, status messages, and expression labels.
  - Preserved: all existing pricing, Sora/audio billing, plugins, group discounts, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add stream disconnect billing diagnostics
  - Local fix: stream logs now record whether usage was present and whether billing settlement succeeded when a streamed request ends, including `client_gone` cases.
  - Preserved: all quota calculations, pre-consume/settlement decisions, retry behavior, Sora/audio billing, task plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Classify stream usage source before disconnect settlement changes
  - Local fix: stream logs now distinguish missing usage, provider-reported usage, and locally estimated usage using the existing BillingUsage metadata and local token-count marker.
  - Billing impact: diagnostic only; no settlement, pre-consume, retry, or charge amount behavior changed.
  - Preserved: Sora/audio billing, task plugins, payment flows, and non-stream requests.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add regression coverage for stream usage source classification
  - Local change: added tests covering missing, upstream-reported, estimated, and locally counted usage classifications before disconnect settlement work.
  - Billing impact: tests only; no runtime settlement or stream lifecycle behavior changed.
  - Preserved: all existing billing, retry, Sora/audio, task plugin, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Bounded upstream drain after streamed client disconnect
  - Local fix: the shared stream scanner now keeps consuming the upstream body for up to 10 seconds after `client_gone`, allowing provider terminal usage events to reach existing relay handlers while standard downstream writes remain suppressed by the canceled request context; the body is still force-closed after the bounded window.
  - Billing impact: no pricing, pre-consume, settlement, refund, retry, Sora/audio, or task-plugin formula changes. This only gives existing provider-usage parsers a bounded opportunity to produce actual usage; local-estimate behavior is unchanged and remains separately diagnosed.
  - Preserved: all non-stream requests, normal stream completion, handler-stop behavior, and resource cleanup after timeout.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow. Added/updated stream scanner regression coverage for terminal data after client disconnect.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Protect client-gone settlement from local estimates
  - Local fix: when a streamed request ends with `client_gone`, only provider-reported usage is allowed to drive variable settlement; missing/local-estimated usage settles to zero so pre-consume can be returned instead of charging a partial local estimate. Fixed-price expression settlements remain unchanged.
  - Preserved: normal streams, provider usage settlement, Sora/audio fixed-price behavior, task plugins, retry behavior, group discounts, wallet/payment flows, and non-stream requests.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow. Added usage-source precedence coverage.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Mark manual streaming usage fallbacks as estimated
  - Local fix: OpenAI Responses and streaming TTS paths now mark locally filled token counts explicitly, so client-gone protection cannot mistake fallback counts for provider-reported usage.
  - Preserved: provider usage parsing, normal stream billing, fixed-price billing, Sora/audio behavior, task plugins, retries, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add client-gone settlement guard coverage
  - Local change: added focused regression cases for normal streams, missing usage, local estimates, and provider-reported usage at the client-gone settlement boundary.
  - Billing impact: tests only; no additional runtime pricing behavior beyond the guarded settlement path.
  - Preserved: all existing billing and provider flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Preserve Claude fallback usage classification
  - Local fix: Claude stream finalization now marks the native BillingUsage snapshot as estimated when missing completion/input fields were filled by local text counting, preventing a partial fallback from being treated as fully provider-reported usage after `client_gone`.
  - Preserved: complete Claude usage, normal settlement, cache fields, tool billing, Sora/audio, plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Mark disconnects in direct stream handlers
  - Local fix: Cohere, Tencent, Zhipu, and Ollama direct scanner paths now record `client_gone` when the downstream request context is canceled; Ollama's empty disconnected usage is explicitly marked as local/missing rather than provider-reported.
  - Billing impact: no normal usage, pricing, pre-consume, settlement, refund, retry, Sora/audio, plugin, or payment formula changes. The existing client-gone guard can now recognize these direct handlers and avoid charging their local fallback usage.
  - Preserved: normal stream responses and each provider's existing parser/output behavior.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add direct-handler disconnect regression coverage
  - Local change: added a focused test proving a canceled downstream request initializes stream status and records `client_gone` for direct scanner implementations.
  - Billing impact: tests only; no additional runtime pricing or settlement changes.
  - Preserved: all existing provider, billing, task-plugin, and payment behavior.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Add bounded Cohere stream drain
  - Local fix: the Cohere direct stream handler now keeps parsing provider lines for up to the shared 10-second disconnect window, suppresses drained output, and closes/joins the scanner on timeout so terminal provider usage can still be captured without a goroutine leak.
  - Billing impact: no pricing or settlement formula changes; only terminal provider usage already parsed by the handler can affect billing.
  - Preserved: normal Cohere output format, final usage parsing, fallback estimation, retry behavior, Sora/audio, task plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Make Cohere drain cancellation leak-safe
  - Local fix: Cohere scanner delivery can now be canceled while blocked on its data channel; normal completion, client disconnect, and drain timeout all join the scanner before returning.
  - Billing impact: no pricing or settlement formula changes; terminal provider usage remains the only usage recovered during drain.
  - Preserved: normal Cohere streaming, fallback estimation, retries, Sora/audio, task plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Finalize streaming disconnect billing hardening batch
  - Local batch: finalized the shared stream drain, usage-source classification, client-gone settlement guard, manual fallback markers, direct-handler disconnect status, Cohere drain, and Zhipu metadata drain work recorded above.
  - Preserved: Sora/audio billing, task plugins, retries, group discounts, wallet/payment flows, and all unrelated untracked workspace files.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Resulting commit: `9b1872a61d91fe38cc5f9d2dfd14bd3fedeba8e5`; pushed to `origin/main` successfully. The initial push command reported a TLS close-notify warning, but remote ref verification matched this commit.
- 2026-09-14 - Add bounded Zhipu metadata drain
  - Local fix: the Zhipu direct stream handler now keeps consuming its separate `meta:` usage channel for the shared 10-second disconnect window, suppresses drained output, and joins the scanner on normal completion or timeout.
  - Billing impact: no pricing or settlement formula changes; only provider metadata already parsed by the handler can affect billing.
  - Preserved: normal Zhipu data/meta output, fallback behavior, retries, Sora/audio, task plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Preserve buffered Zhipu terminal metadata
  - Local fix: after the Zhipu scanner completion signal, the disconnect drain now non-blockingly consumes residual buffered `meta` frames before settlement.
  - Billing impact: no pricing or settlement formula changes; this only prevents an already-read provider usage frame from being dropped at channel shutdown.
  - Preserved: normal Zhipu output, fallback behavior, retries, Sora/audio, task plugins, and payment flows.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-14 - Expose pricing conversion preview and task-plugin pricing in the model editor
  - Local fix: added a page-level legacy pricing conversion dialog with model selection, backend preview, draft-only application, and the existing explicit save step. The model editor now shows compatible task plugins, their declared usage fields, and per-plugin expression overrides; plugin-only model names are included in the pricing table and marked with a plugin badge.
  - Backend hardening: plugin billing option updates now participate in pricing refresh and are validated against the installed plugin model/schema before persistence.
  - Billing impact: no change to expression evaluation, legacy ratio math, Sora/audio pricing, group discounts, pre-consume, settlement, refunds, or payment flows. Conversion remains opt-in and unsupported task/video routes remain rejected by the existing preview guard.
  - Preserved: existing JSON editor, classic frontend, channel task-plugin selection, stale plugin override visibility, and all unrelated untracked workspace files.
  - Validation: `git diff --check`; translation files inspected; local compilation/tests not run per source-only workflow.
  - Resulting source commit: `8c61bf470`; push status: pending.
- 2026-09-14 - Make client-gone upstream drain timeout configurable
  - Local change: added the persisted `ClientGoneDrainTimeout` system option with a 10-second default and a strict 1-300 second range. The shared stream scanner and direct Cohere/Zhipu stream handlers now read the same atomic runtime setting instead of a fixed 10-second constant. Added the administrator input under Operations > System Behavior with English and Chinese translations.
  - Billing impact: no change to pricing, pre-consume, settlement, refund, retry, Sora/audio, task-plugin, or payment logic. The bounded drain only controls how long existing provider parsers may wait for terminal provider-reported usage after `client_gone`; local-estimate billing protection remains unchanged.
  - Preserved: upstream response-header wait, streaming timeout, normal stream behavior, downstream cancellation, body cleanup, and all unrelated untracked workspace files.
  - Validation: `git diff --check`; local compilation/tests not run per source-only workflow. Checked that all former `ClientGoneDrainTimeout` references use the shared runtime getter.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Clarify model pricing rule multipliers in model details
  - Local fix: the pricing catalog now includes the resolved model-specific multiplier per group; the model details panel separately shows group ratio, model ratio, effective ratio, and active expiration time.
  - Billing impact: no pricing calculation, pre-consume, settlement, refund, or expression evaluation changes; this is display metadata only.
  - Preserved: existing model pricing, discount rules, expression pricing, group filtering, classic frontend, and protected project identifiers.
  - Validation: `git diff --check`; Go/frontend build not run because Go is unavailable and this source-only change does not require local image builds.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Restore Sora tier preview data in model details
  - Local fix: include enabled Sora per-request resolution pricing in the model catalog response so the existing model-details preview can render each resolution tier again.
  - Billing impact: no change to Sora request calculation, group multipliers, pre-consume, settlement, refund, or other pricing logic; this only restores display metadata.
  - Preserved: existing model details layout, group pricing display, expression pricing, classic frontend, and protected project identifiers.
  - Validation: `git diff --check`; Go/frontend build not run because Go is unavailable and this is a source-only metadata fix.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Apply model pricing rule multiplier in normal billing paths
  - Local fix: the shared group-ratio resolver now applies the active model-specific multiplier, including user-specific overrides, before pre-consume and settlement; logs retain base, model, and effective group ratios separately.
  - Billing impact: intentional correction for configured model pricing rules that were previously displayed and resolved as the base group ratio in ordinary text billing. Rules without a model multiplier remain unchanged.
  - Preserved: expression evaluation, expiration checks, group fallback behavior, Sora/task billing, refunds, and protected project identifiers.
  - Validation: `git diff --check`; Go build/tests not run because Go is unavailable.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Simplify model catalog ratio display
  - Local fix: model details now show only the final effective multiplier in the group pricing table, removing the redundant base/model/effective chain; diagnostic ratio fields remain available in usage-log details.
  - Billing impact: no change to billing or settlement; display-only simplification.
  - Preserved: model rule multiplier application, expiration handling, expression pricing, Sora/task billing, and protected project identifiers.
  - Validation: `git diff --check`; Go/frontend build not run because Go is unavailable.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Fix model pricing expression conversion preview feedback
  - Local fix: imported the frontend toast dependency used by the model pricing editor's conversion preview, report an empty model name instead of silently returning, and preserve explicitly entered zero-valued legacy prices when building the preview request.
  - Billing impact: no change to model pricing conversion, expression evaluation, pre-consume, settlement, refund, or saved pricing data; this only fixes preview invocation and input transport.
  - Preserved: the global conversion dialog, conversion API contract, draft-only apply flow, Sora/audio pricing, task-plugin pricing, and protected project identifiers.
  - Validation: `git diff --check`; local frontend build/typecheck not run per source-only workflow.
  - Resulting source commit: `c9b27f95d`; push status: pushed to `origin/main`.
- 2026-09-15 - Convert system notice editor to announcement management
  - Local change: the System Notice settings section now uses the announcement list editor, supporting independent notice records with add, edit, delete, publish date, type, and expandable content; legacy plain-text Notice values are loaded as one record.
  - Preserved: the Notice option key and public Notice endpoint, existing console announcements, and protected project identifiers.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Move system notice under content management
  - Local change: moved the System Notice editor from Site Settings into the existing Content Management menu beside Announcements, while preserving the Notice option key and legacy migration behavior.
  - Preserved: public Notice endpoint, existing platform announcements, system information/site settings, and protected project identifiers.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Render structured system notices correctly
  - Local fix: the notification popover now detects the structured Notice announcement array and renders separate timeline entries instead of exposing the serialized JSON; legacy plain-text Notice values remain supported.
  - Preserved: Notice endpoint, announcement types, publish dates, expand/collapse behavior, and protected project identifiers.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Use English dates in announcement timelines
  - Local change: system notices and platform announcements now format timeline dates consistently as English abbreviated month plus day, such as `Sep 12`.
  - Preserved: announcement content, types, publish ordering, expand/collapse behavior, legacy Notice compatibility, and protected project identifiers.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Restore newest-first announcement management ordering
  - Local change: system announcement management list sorts publish dates newest to oldest, so recently published notices appear first.
  - Preserved: timeline ordering, announcement content, types, and expand/collapse behavior.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Rename content announcement menu labels
  - Local change: renamed the content submenus from System Notice to Notice and Announcements to Timeline.
  - Preserved: announcement storage, editing behavior, frontend rendering, and protected project identifiers.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Sort notification announcements newest first
  - Local change: parsed announcements in the notification tab now display newest published items first, while the timeline view remains unchanged.
  - Preserved: announcement content, date formatting, and timeline ordering.
  - Validation: `git diff --check`; frontend build not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Restore legacy video task submission JSON response
  - Local regression: `/v1/video/generations` can select its task plugin during submission, after the controller's pinned-plugin branch check. The legacy success branch persisted the task and consumption log but never presented the response, yielding an empty HTTP 200.
  - Changed: invoke the shared task presenter after logging in that branch; preserve responses already written by legacy adaptors. Added presenter regression tests for public task identity and avoiding duplicate responses.
  - Preserved: plugin selection, upstream submission, billing calculations, Sora/audio pricing, settlement, refunds, task polling, and protected identifiers.
  - Validation: source-level control-flow inspection and `git diff --check`; tests added but not executed, no local compilation or image build. Production verification remains required.
  - Commit/push: fix committed as `746e791f1` and pushed to `origin/main`; GitHub Actions build result not yet verified.
- 2026-09-15 - Expose task log details in the default frontend
  - Local change: added a task detail dialog for task data, status, model, plugin/provider metadata, upstream task ID, and failure details; successful tasks now have a View details action.
  - Preserved: role-based hiding of upstream/plugin fields, task submission, polling, billing, settlement, and existing error/video/audio actions.
  - Validation: `git diff --check`; frontend build not run per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Accept Sora size in custom per-request pricing validation
  - Local fix: derive configured resolution tiers from the OpenAI-compatible `size` field (`720x1280`/`1280x720` and `1792x1024`/`1024x1792`); a single configured tier is used as the default when neither field is supplied.
  - Preserved: explicit `resolution` takes precedence, request payload forwarding, existing Sora/audio fixed-charge logic, and all non-Sora channels.
  - Validation: source inspection and targeted regression test added; no local compilation or image build per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Preserve shared Sora-channel video request fields in the task plugin
  - Local fix: the Sora plugin now forwards `resolution`, `images`, `aspect_ratio`, `input_region`, and `audio_generation` for models sharing a Sora channel type.
  - Preserved: model-specific routing, upstream request behavior for existing Sora models, and custom Sora per-request/audio billing.
  - Validation: source inspection and diff check; no local compilation or image build per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Preserve arbitrary JSON fields for shared Sora-type channels
  - Local fix: Sora plugin Responses decoding now starts from a copy of the complete client JSON instead of rebuilding a fixed allowlist. Provider-specific fields survive while the routed model and prompt/image compatibility behavior remain intact.
  - Preserved: Sora per-request/audio billing, task actions, polling, and existing multipart handling.
  - Validation: source-level inspection and `git diff --check`; no local compilation or image build per source-only workflow.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-15 - Preserve JSON fields on Sora plugin fallback submission
  - Local fix: when a Sora-type channel uses the task plugin for a model that is not declared by the shared Sora endpoint, the fallback path now invokes the plugin's JSON protocol decoder instead of `ValidateBasicTaskRequest`. The complete request body, including provider-specific fields such as `resolution`, `images`, `aspect_ratio`, `input_region`, `audio_generation`, and unknown fields, reaches `buildSubmitRequest` unchanged apart from the routed model compatibility rewrite.
  - Preserved: shared endpoint routing, non-Sora and multipart validation paths, task actions, polling, existing request body forwarding, and the existing Sora custom billing code; this change does not alter quota calculation or settlement.
  - Validation: added `plugins/sora_fallback_test.go`; `git diff --check` completed. Go tests and compilation were not run because the local Go toolchain is unavailable; Docker/image build remains delegated to GitHub Actions.
  - Commit/push: implementation committed as `02d0e5069` and pushed to `origin/main`; GitHub Actions is the remaining build verification.
- 2026-09-16 - Add P10 and P50 performance percentiles
  - Local change: performance metrics now calculate and expose P10 and P50 for TTFT and TPOT, and display them alongside P95 and P99.
  - Preserved: existing percentile definitions, units, group filtering, and performance cards.
  - Validation: `git diff --check`; Go/frontend builds not run.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-16 - Refresh model plaza free and discount badges
  - Local change: updated external model cards to use the orange-gold limited-free badge and light-gold limited-discount badge styling.
  - Preserved: discount/free detection, price filtering, localization fallback, and model card layout.
  - Validation: `git diff --check`; frontend typecheck not clean because of pre-existing repository errors.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Add model plaza promotional carousel configuration
  - Local change: added a notification-style model plaza carousel editor with title, description, image, enabled state, and ordering; enabled items render in a fixed first grid slot with responsive object-cover imagery, automatic rotation, controls, and indicators.
  - Preserved: existing notice/timeline settings, model filtering/sorting/lazy loading, pricing and billing behavior, and the separate classic model plaza theme.
  - Validation: source inspection and `git diff --check`; Go/frontend builds not run in this environment.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Fix model plaza carousel status wiring and localization
  - Local fix: read the carousel from the already-unwrapped `/api/status` result, refresh the status query after saving carousel settings, and apply stable sort ordering to enabled carousel items.
  - Local change: added carousel administration and accessibility strings to all supported default-frontend locales (`en`, `zh`, `zh-TW`, `fr`, `ru`, `ja`, `vi`).
  - Preserved: carousel validation, enabled/disabled behavior, fixed first-grid-slot layout, rotation controls, model filtering, pricing, billing, and existing unrelated locale entries.
  - Validation: Node JSON parsing, key-presence inspection, and `git diff --check`; full frontend typecheck/build not run because the repository has pre-existing typecheck failures.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Add model plaza card metrics visibility setting and Chinese token unit
  - Local change: added the `console_setting.model_square_show_usage_metrics` setting, enabled by default and exposed through the public status payload, to control whether external model plaza cards show usage and cache hit rate; disabling it hides the complete metrics row without affecting other pages.
  - Local change: added a dedicated localized token unit key so the Chinese model plaza card displays `词元` while other pages retain their existing translations.
  - Preserved: leaderboard metrics, model detail performance data, classic model plaza theme, pricing, billing, and existing carousel settings.
  - Validation: locale JSON parsing and `git diff --check`; frontend build pending.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Add model plaza context length filter
  - Local change: added a context length minimum slider below input type filters, with 0 meaning no restriction and a reset control; model cards are filtered by their numeric context length.
  - Preserved: existing modality, vendor, group, price, search, sorting, lazy loading, pricing, and billing behavior.
  - Validation: locale JSON parsing and `git diff --check`; frontend build pending.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Fix model plaza context slider and metrics setting compatibility
  - Local fix: accept both scalar and array values emitted by the Base UI context-length slider so dragging updates the filter reliably.
  - Local fix: read the model plaza usage/cache visibility flag from the existing option map instead of extending the console-setting struct, avoiding legacy configuration decoding issues that could make the model plaza carousel return HTTP 500; the default remains enabled.
  - Preserved: the setting only controls usage and cache metrics on external model plaza cards, while carousel validation, model filtering, pricing, billing, and other pages remain unchanged.
  - Validation: `git diff --check`; all supported locale JSON files parsed successfully; `bun run build` in `web/default` passed.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-19 - Discrete context filters and independent discount badges
  - Local change: use sorted, unique positive model context lengths as slider steps; show sparse labels, disable an empty slider, and reset unavailable selections after loading.
  - Local fix: keep free/discount badges visible when external-card usage and cache metrics are disabled.
  - Preserved: minimum-context filtering, reset controls, other filters, pricing calculations, billing, and unrelated local files.
  - Validation: `git diff --check` and `bun run build` in `web/default` passed. No backend code changed; browser interaction was not re-tested during this push.
  - Commit/push: implementation committed as `bec91aa0f`; verified `origin/main` points to this commit with `git ls-remote`. The push reported a concurrent ref update, but the remote SHA exactly matches the local implementation commit.
- 2026-09-19 - Include formatted context metadata in model plaza filtering
  - Local fix: derive context filter values from the administrator's formatted display value when the numeric metadata field is absent, supporting values such as `400K`, `1.05M`, and `1M tokens`.
  - Preserved: the formatted display text on cards, discrete slider behavior, minimum-context semantics, and billing behavior.
  - Validation: source inspection and `git diff --check`; frontend build pending.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-19 - Reserve model plaza discount badge row height
  - Local fix: always reserve the discount/free badge row height on external model cards so cards with and without a badge align consistently.
  - Preserved: badge content, discount/free detection, pricing, filtering, and card interactions.
  - Validation: `git diff --check`; frontend build pending.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.
- 2026-09-18 - Move model plaza metrics toggle and repair carousel crash
  - Local fix: moved the usage/cache visibility switch into Site and Brand -> Header navigation, with a safe default of disabled.
  - Local fix: removed the carousel page's invalid form-context usage and made status exposure opt-in, preventing the added setting from crashing the model plaza carousel flow.
  - Preserved: carousel item editing, ordering, rotation, model plaza pricing, billing, and all other navigation settings.
  - Validation: frontend production build passed; typecheck remains blocked by pre-existing repository errors; Go formatting was unavailable because Go is not installed locally.
  - Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-12 - Fix pricing preview build dependencies

- Local reason: GitHub Actions exposed missing symbols referenced by the first
  pricing-expression batch: default pricing snapshots, completion-ratio
  resolution, cache/image defaults, and legacy DALL-E conversion rules.
- Changed: restored these source-level helpers and kept legacy DALL-E rules in
  the model package; no pricing settlement, Sora/audio, group discount,
  payment, wallet, or plugin permission behavior was changed.
- Deliberately skipped: Passkey multi-domain support and standalone audit logs.
- Validation: source review and `git diff --check`; local Go compilation and
  Docker build were intentionally not run. GitHub Actions is authoritative.
- Commit and push status: pending; the follow-up route compatibility fix is
  being recorded separately below.

## 2026-09-12 - Normalize text performance cache input

- Local reason: the text settlement performance path passed total prompt tokens plus cached tokens, double-counting cached input in the cache-rate denominator.
- Changed: pass uncached prompt tokens separately, matching the ordinary settlement path; cache rate now uses cached / (cached + uncached).
- Preserved: billing, quota settlement, usage logs, routing, and provider usage parsing.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-12 - Preserve cache counters in performance group results

- Local reason: performance cards returned an absent cache rate even when time buckets contained cache observations. `buildQueryResult` omitted input/cache counters from group totals.
- Changed: sum both counters across buckets before computing the group cache rate. Added regressions for persisted-shaped and live buckets, hit-only denominators, and missing observations.
- Preserved: request recording, database schema, pricing and settlement, token normalization, percentile behavior, and no-cache display. This addresses missing aggregation, not historical denominator accuracy or all provider mappings.
- Validation: source review and diff check; Go tests cannot be executed without a local Go toolchain. No production API or browser verification performed.
- Commit/push: local changes only; not committed or pushed.

## 2026-09-12 (TPOT percentile unit display)

- Local reason: TPOT percentile values were formatted as generic latency, causing millisecond-per-token values to display with the `s` suffix.
- Changed: TPOT P95/P99 use the dedicated `ms/token` formatter; TTFT P95/P99 continue using latency formatting.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-12 (historical TPOT sample compatibility)

- Local reason: previously persisted TPOT percentile samples used the old seconds-to-milliseconds conversion twice.
- Changed: performance buckets carry a sample-format version; legacy samples are converted on read while new samples use the corrected unit.
- Preserved: numeric aggregates and all billing behavior.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-12 (performance TPOT and percentile validity)

- Local reason: TPOT was multiplied by 1000 although generation duration was already stored in milliseconds, and P95/P99 were shown for very small samples.
- Changed: TPOT and its percentile samples now use milliseconds per output token; percentile values remain hidden until at least 10 valid samples exist.
- Preserved: billing, cache accounting, routing, and raw latency/TTFT measurements.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-12 (performance cache input mapping)

- Local reason: usage logs contained cache tokens, but the standard relay performance recording path passed only uncached prompt tokens to cache-rate aggregation.
- Changed: the performance sample now passes total input tokens (uncached prompt plus cached input) while retaining cached tokens separately, so cache rate matches the usage log.
- Preserved: billing, quota settlement, routing, and usage-log accounting.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-12 - Upstream follow-up after bdef117505: batch 1 selected fixes

- Upstream baseline: `bdef117505247769268b209665fb3ad7554c3da7`; inspected subsequent upstream commits through `385d2dfd1`.
- Integrated: `3cea2bf79` preserves cached input-token breakdowns through relay billing snapshots; `f064bffa2` validates image quantities before quota reservation and hardens Ali image usage handling; `f362c7c51` adds image cache/quantity variables to billing expressions; `f256e40bc` adds built-in GPT image expression defaults.
- Preserved: local quota saturation checks, Sora/audio and group pricing behavior, payment/Waffo flows, audit logging and the existing `web/default` frontend. Existing image model detection entries were retained while adding upstream model coverage.
- Deferred: expression pricing editor commits `25ec832fa`, `39294418a`, `b3e279464`, plugin UI commits and Passkey UI changes require adaptation to our `web/default` layout; they were not force-merged. The large upstream web tree migration remains out of scope.
- Validation: cherry-pick conflicts were resolved by retaining local architecture and reviewing affected diffs; no local Go compilation, database matrix, frontend build or Docker build was run under the source-only workflow.
- Commit/push: selected batch 1 changes are committed locally; push is pending completion of the remaining safe batches.

## 2026-09-12 - Upstream follow-up after bdef117505: batch 2 and batch 3

- Batch 2 integrated the backend portions of `74629e29f`: task plugin streaming response handling, model-aware usage profiles, bounded plugin state/response persistence, shared-model routing, plugin usage validation, and task pricing metadata. The upstream frontend editor files were not copied because they target the migrated `web/` tree; the current `web/default` remains the local frontend baseline.
- Batch 3 was reviewed from `385d2dfd1` for multi-RP ID Passkey support. The independent configuration/documentation context already matches the local authentication structure; the deep authentication/session changes require the upstream account-security tree and were not force-applied over local session/rate-limit fixes. No Passkey behavior was changed in this batch without a compatible implementation path.
- Preserved: audit logging and retention, existing login/session protections, Sora/audio pricing, Waffo/payment flows, group discounts, and local plugin admin/upload permissions.
- Validation: upstream cherry-pick attempts were aborted where they would introduce the full upstream frontend tree; selected backend changes were applied and conflict markers were checked. `git diff --check` passed. No local Go compilation, database matrix, frontend build or Docker build was run under the source-only workflow.
- Commit/push: batches 1 and 2 are committed locally; batch 3 review is recorded. Final push remains pending the combined source review.

## 2026-09-12 - Local billing compatibility correction

- Review finding: the plugin pricing merge removed the local `SoraPerRequestPricing` field from `BillingSetting`, which would have broken our Sora/audio per-request pricing configuration.
- Corrected: restored the field, initialization and pricing sync export while retaining upstream plugin billing-expression support.
- Preserved: Sora resolution pricing and fixed `audio_generation` surcharge behavior; no payment or quota calculation path was changed.
- Validation: source diff review and `git diff --check`; Go/frontend builds remain delegated to CI under the source-only workflow.

## 2026-09-12 - Upstream follow-up: administrator update reminder

- Adapted upstream `251b76d86` to the existing `web/default` maintenance page: administrators now receive a one-time-per-release informational toast when a newer release is detected. The existing manual release inspection dialog remains unchanged.
- Preserved: no automatic upgrade, no deployment mutation, no authentication or payment behavior, and no repeated reminder for the same release in the same browser.
- Validation: source diff review and `git diff --check`; no local frontend build or Docker build under the source-only workflow.

## 2026-09-12 - CI build fix: missing plugin model-fold helper

- CI failure: Go compilation reported `undefined: asciiFold` in `pkg/jsplugin/registry.go` and `pkg/jsplugin/routing.go` after the plugin core sync.
- Fixed: added `pkg/jsplugin/model_fold.go`, matching the upstream ASCII-only folding contract used for case-insensitive model/plugin lookup. Unicode characters remain unchanged.
- Preserved: plugin routing, billing, Sora/audio, payment and authentication behavior; this is a missing-helper correction only.
- Validation: source inspection and `git diff --check`; local Go compilation was not run under the source-only workflow.

## 2026-09-12 - CI build fix: omitted plugin/pricing dependencies

- Fixed missing selective-sync dependencies reported by CI: reused the existing registry `SetEnabled` API, restored explicit model-ratio detection, resolved advanced-custom channel settings through the existing channel cache, and added metadata rule matching/resolution used by pricing.
- Preserved: local plugin override controls, Sora/audio pricing, payment flows, group discounts and audit behavior.
- Validation: source review and `git diff --check`; local Go compilation remains intentionally unrun.

## 2026-09-12 - CI build fix: missing pricing-expression helpers

- CI failure: `setting/billing_setting/tiered_billing.go` referenced `ratio_setting.HasConfiguredModelRatio` and `billingexpr.UsedUsageKeys`, but those helper files/functions were omitted from the earlier selective sync.
- Fixed: restored both helpers using the existing model-ratio normalization and compiled-expression cache. No billing formula, quota arithmetic, Sora/audio surcharge or payment path was changed.
- Validation: source inspection and `git diff --check`; CI remains the build authority and local Go compilation was not run.

## 2026-09-12 - CI build fix: plugin-aware channel selection and base URL helper

- Cause: the selective plugin/channel sync had updated callers to the upstream four-argument channel-selection APIs, while the local `GetChannel` and `GetRandomSatisfiedChannel` implementations were still on the three-argument signatures. New task polling and relay code also referenced a missing safe channel base URL helper.
- Fixed: added bounds-checked `constant.GetChannelBaseURL`; added filter-aware database selection with the same request-path and task-plugin identity predicates as the memory-cache path; applied those filters to exact and normalized model candidates; and updated the channel-selection APIs to carry `dto.ChannelFilter` constraints through both cache modes.
- Preserved: channel priority/weight selection, plugin identity fail-closed behavior when a required plugin key cannot be resolved, Sora/audio pricing, group pricing, payment flows, audit logging, and existing provider routing.
- Validation: source-format review, `git diff --check`, conflict-marker scan, and call-site signature review. The local Go toolchain was unavailable, so `gofmt`, Go compilation, and Docker/frontend builds were intentionally not run; GitHub Actions remains authoritative.
- Commit/push: implementation committed as `f4024478f`; the corrected log is included in `00530e07c`, which is present on `origin/main`. GitHub Actions is the remaining build verification step.

## 2026-09-12 - CI build fix: model modifier matching dependencies

- Cause: the image exposed missing symbols in the model pricing and token-limit matching path: model modifier parsing and canonical billing helpers were omitted, and middleware referenced `ratio_setting.RoutingMatchModelName`.
- Fixed: completed the host reasoning wrapper for explicit `@` modifiers and legacy thinking/effort suffixes, added canonical billing candidates, and added routing-name normalization before wildcard matching.
- Preserved: existing Sora/audio and group pricing, plugin routing, payment/accounting, audit logging, and model request behavior. This change only completes model-name normalization dependencies used by selection and billing lookup.
- Validation: source inspection, `git diff --check`, conflict-marker scan, and symbol/call-site review. Local Go compilation and Docker/frontend builds were not run; GitHub Actions remains authoritative.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - CI build fix: initialize plugin task proxy adaptors

- Fixed Gemini and Vertex video proxy lookups to initialize the plugin adaptor
  with the task channel API key, base URL, and proxy settings before polling.
- Removed the final legacy polling call shape; both callers now pass the task
  and HTTP response required by the plugin contract.
- Preserved generated media URL fallback extraction and all billing/payment
  behavior.

## 2026-09-12 - CI build fix: correct RelayInfo API key placement

- Fixed the Gemini/Vertex plugin adaptor initialization to place the channel
  API key in `ChannelMeta.ApiKey`, matching the local `RelayInfo` structure.
- Validation: source inspection and `git diff --check`; CI remains authoritative.

## 2026-09-12 - Upstream sync batch 1: pricing configuration backend

- Integrated the upstream model pricing snapshot, legacy-to-expression
  conversion, effective-price preview, and optimistic versioned update APIs.
- Added the corresponding protected option routes. The existing expression
  evaluator, Sora/audio pricing fields, group discounts, payment/wallet paths,
  and legacy pricing remain intact.
- Deliberately skipped upstream legacy frontend tree and unrelated Passkey and
  standalone audit-log changes; those are outside the agreed three batches.
- Validation: source reference review and `git diff --check`; no local Go,
  frontend, or Docker build under the source-only workflow.
- Commit/push: pending in the current source-level batch commit.

## 2026-09-12 - CI follow-up correction

- Removed an unused Passkey-domain audit helper from the selective sync because
  the corresponding upstream Passkey domain model is intentionally deferred.
- Preserved the local audit implementation and added persistence of uploaded
  plugin icons when updating an existing plugin version.
- Validation: source review and `git diff --check`; CI remains authoritative.

## 2026-09-12 - CI build fix: Gemini and Vertex task proxy callers

- Fixed the remaining callers in `controller/video_proxy_gemini.go` that still
  passed legacy map request data and the old one-argument task parser.
- The proxy now passes the persisted task and HTTP response through the unified
  task-plugin polling contract, matching the regular polling path.
- Preserved: generated video URL extraction, API-key handling, task billing,
  plugin routing, and all payment/accounting behavior.
- Validation: source call-site review and `git diff --check`; local Go and
  Docker builds were not run, so GitHub Actions remains authoritative.

## 2026-09-12 - CI build fix: restore plugin metadata and audit dependencies

- Cause: the Docker Go build exposed a partial upstream sync: audit controller
  code referenced the newer typed audit signature, while this branch still
  uses the existing structured-log audit storage; task-plugin controllers
  referenced missing icon decoding, embedded icon lookup, `TaskPlugin.Icon`,
  `HasIcon`, Passkey domain confirmation, and the unknown-meta i18n key.
- Fixed: adapted the Passkey audit call to the local audit map contract,
  restored the Passkey confirmation sentinel, added bounded PNG/SVG data-URI
  validation and embedded icon helpers, restored the plugin icon model field
  and helper, and added English/Chinese unknown metadata messages.
- Preserved: existing audit-log storage and redaction, plugin upload controls,
  plugin routing, Sora/audio pricing, payment/accounting, group discounts, and
  authentication/session behavior.
- Validation: source reference review, conflict-marker scan, and `git diff
  --check`. Local Go compilation, frontend builds, and Docker builds were not
  run under the source-only workflow; GitHub Actions remains authoritative.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - CI build fix: task plugin request interface compatibility

- Cause: the task plugin adaptor had already adopted the upstream `ParseResponse`, task-aware polling, and batch interfaces, while the local legacy `channel.TaskAdaptor` assertion and `DoTaskApiRequest` parameter still required the old `DoResponse` contract.
- Fixed: narrowed `DoTaskApiRequest` to the two request-building methods it actually uses and removed the invalid legacy interface assertion from the plugin adaptor. Existing task adaptors continue to satisfy the broader legacy interface, while the plugin keeps the upstream response and polling contracts.
- Preserved: task plugin request validation, streaming/SSE handling, plugin state, usage extraction, task billing, Sora/audio pricing, payment/accounting, audit logging, and existing provider adaptors.
- Validation: source inspection, `git diff --check`, conflict-marker scan, and interface/call-site review. Local Go compilation and Docker/frontend builds were not run; GitHub Actions remains authoritative.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - CI build fix: thinking modifier parser dependency

- Cause: the image reported `setting/reasoning/model_name.go` calling `relaykit/relayconvert/reasoning.ParseThinkingModifier`, which was another omitted helper from the selective sync.
- Fixed: restored parsing for `@thinking:on`, `adaptive`, `off`, and bounded integer budgets, including the existing portable `Intent` source and budget metadata.
- Preserved: model routing and billing lookup, Sora/audio and group pricing, plugin routing, payment/accounting, audit logging, and relay conversion behavior.
- Validation: source inspection, `git diff --check`, conflict-marker scan, and symbol review. Local Go compilation and Docker/frontend builds were not run; GitHub Actions remains authoritative.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - CI build fix: RelayKit modifier parser dependency

- Cause: the CI image still reported `reasoning.ParseModelModifiers` as undefined because the pricing helper imports RelayKit's reasoning package, whose modifier parser had not been included in the selective sync.
- Fixed: restored RelayKit's explicit trailing `@key:value` model modifier parser and its public model modifier types, while keeping opaque provider names and existing suffix parsers intact.
- Preserved: model pricing lookup, Sora/audio and group pricing, plugin routing, payment/accounting, audit logging, and all existing relay conversion behavior.
- Validation: source inspection, `git diff --check`, conflict-marker scan, and import/symbol review. Local Go compilation and Docker/frontend builds were not run; GitHub Actions remains authoritative.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - CI build fix: unify task plugin adaptor contract

- Cause: task relay call sites and the JavaScript task adaptor were using the
  upstream protocol (`ParseResponse`, task-aware polling, and batch polling),
  while the old legacy task adaptor contract still expected `DoResponse` and
  map-based polling. That mixed contract caused CI errors for plugin adaptor
  assignment and task polling method signatures.
- Fixed: kept `channel.TaskAdaptor` on the current plugin protocol, retained
  the pinned-plugin request routing and platform-unavailable errors, and added
  a compile-time assertion covering the JavaScript adaptor's complete task
  contract. Built-in task plugins remain the source for the migrated task
  platforms; the independent OpenAI image task path remains unchanged.
- Preserved: Sora/audio pricing, task plugin state and usage extraction,
  payment/accounting, group discounts, audit logging, advanced custom channel
  routing, and the standalone OpenAI image task implementation.
- Validation: source inspection, interface/call-site review, `git diff --check`,
  and conflict-marker scan. Local Go compilation, frontend builds, and Docker
  builds were not run under the source-only workflow; GitHub Actions remains
  the build authority.
- Commit/push: pending in the current source-level fix commit.

## 2026-09-12 - Upstream sync review: fixed per-request pricing

- Upstream scope reviewed: `064ed943e` fixed per-request expression pricing.
- Status: already integrated in `main` before this review. The local
  `billingexpr` implementation includes `fixed()` validation, request-unit
  evaluation, image-count multiplication, quota saturation, task/realtime
  guards, settlement, and usage-log metadata.
- Preserved: Sora/audio pricing, group discounts, payment and wallet logic,
  and the existing default frontend pricing editor.
- Validation: source comparison, symbol/call-site review, and working-tree
  inspection. Local compilation and Docker builds were intentionally not run;
  GitHub Actions remains authoritative.
- Commit/push: `6d7f93587` pushed to `origin/main`.

## 2026-09-12 - Upstream sync review: channel plugin extensions

- Upstream scope reviewed: `ab489ab88` and `505805a4c` channel provider/model
  selection extensions.
- Progress: added the typed default-frontend API contract for available task
  plugin options (`GET /api/task_plugin_options`). Full UI wiring remains in
  the current third-batch work and must preserve existing model mapping,
  advanced custom routes, and channel submission fields.
- Preserved: Sora/audio pricing, group discounts, payment/wallet behavior,
  plugin permissions, and existing channel editor behavior.
- Validation: source inspection and `git diff --check`; no local builds were
  run per the source-only workflow.
- Commit/push: `98c4bd424` pushed to `origin/main`.

## 2026-09-12 - Channel editor plugin model selection completed

- Added typed task-plugin option loading and compatible-plugin model actions to
  the default channel editor.
- Existing model mapping, custom models, advanced custom routes, channel
  payloads, Sora/audio pricing, group discounts, and payment behavior remain
  unchanged.
- Validation: `git diff --cached --check` and source-level call-site review;
  local compilation and Docker/frontend builds were not run.
- Commit/push: `11f05e552` pushed to `origin/main`.

## 2026-09-12 - Channel editor task-plugin binding completed

- Completed the third-batch binding path: channel type `61` is available in the
  default editor; `task_plugin_key` is validated, loaded from existing channel
  settings, and serialized back to `setting`; selecting a plugin fills its
  declared models and default Base URL.
- Plugin model actions are restricted to users who can edit sensitive channel
  configuration. Existing channels, model mappings, advanced custom routes,
  Sora/audio pricing, group discounts, and payment behavior are unchanged.
- Validation: `git diff --check` and source-level form/payload review. Local
  compilation, frontend build, and Docker build were not run.
- Commit/push: `db73d6cf4` pushed to `origin/main`.

## 2026-09-12 - Upstream sync review: task plugin image capability

- Upstream scope reviewed: `74629e29f` task streaming and plugin pricing, plus
  the related image-plugin runtime changes.
- Status: backend capability is already integrated. The current task plugin
  runtime and Alibaba plugin cover image model discovery, text-to-image and
  image-to-image requests, bounded `image_count` usage, synchronous/interleave
  streaming, result/artifact parsing, and task settlement.
- Preserved: Sora/audio billing, group discounts, wallet/payment behavior,
  plugin permissions and upload controls, and the independent OpenAI image
  task path.
- Validation: source and call-site review only; local compilation, frontend
  build, and Docker build were intentionally not run. GitHub Actions remains
  authoritative.
- Commit/push: `e61750eef` pushed to `origin/main`.

## 2026-09-12 - Task plugin image pricing configuration completed

- Added the default-frontend `billing_setting.plugin_billing_expr` option for
  plugin/model-specific expressions. Administrators can edit the JSON mapping
  using `plugin_key::model_name` keys; the backend already validates the
  plugin declaration and usage schema before saving.
- Preserved the existing model expression, legacy ratios, Sora/audio pricing,
  group discounts, payment/wallet behavior, plugin permissions, and image task
  runtime. No Passkey multi-domain or standalone audit-log work was added.
- Validation: `git diff --check` and source-level type/data-flow review. Local
  compilation, frontend build, and Docker build were intentionally not run;
  GitHub Actions remains authoritative.
- Commit/push: `c10f8c4d4` pushed to `origin/main`.

## 2026-09-11 (dynamic card request price)

- Local reason: model cards displayed dynamic request prices in internal quota units while the detail table used currency units.
- Changed: dynamic card request-price ranges now convert the internal millionth-unit value before formatting, producing values such as `$0.068-$0.080/request`; group discounts remain applied.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (dynamic tier detail formatting)

- Local reason: dynamic expression tier prices were displayed as internal quota values and omitted the request unit.
- Changed: numeric tier prices are displayed as currency per request in the dynamic pricing table; billing and group multiplier calculations are unchanged.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (dynamic tier price display)

- Local reason: expressions using `tier("label", 68000)` were billed correctly but displayed no model-square price because the frontend parser only recognized `fixed(68000)`.
- Changed: frontend tier parsing now recognizes numeric tier prices as request prices and displays their range; billing evaluation and accounting are unchanged.
- Validation: JSON locale parsing and `git diff --check`; browser verification and Go compilation unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (dynamic request price formatting)

- Local reason: numeric `tier` prices were incorrectly repeated as the base price and displayed in internal quota units.
- Changed: request prices are converted to currency units and shown only in the tier breakdown/range; the base-price section remains labeled dynamic pricing. Billing evaluation is unchanged.
- Validation: `git diff --check`; Go compilation and browser verification unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (bounded TTFT/TPOT percentile sampling)

- Local reason: add scalable P95/P99 performance indicators for high request volume.
- Changed: added bounded reservoir sampling for TTFT and TPOT and exposed group P95/P99 values in the performance response. Each bucket retains at most 256 samples per metric; samples are stored as bounded JSON snapshots on the existing performance bucket and no per-request database rows are created.
- Preserved: numeric aggregates, billing, relay routing, cache accounting, and the existing retention cleanup. Database migration is additive through GORM and remains compatible with SQLite, MySQL, and PostgreSQL.
- Validation: `git diff --check`; targeted Go test was added but Go is unavailable locally; Bun typecheck ran and reports pre-existing repository errors outside this change.
- Local commit and push status: pending.

## 2026-09-11 (TPOT unit display)

- Local reason: TPOT was displayed with the generic latency formatter and could be read as seconds without the per-token unit.
- Changed: added a dedicated TPOT formatter that treats the value as milliseconds and displays `ms/token` or `s/token`.
- Preserved: TPOT calculation, TPS, TTFT, latency, billing, and routing behavior.
- Validation: `git diff --check`; frontend build and browser verification were unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (cache rate hit-only sampling)

- Local reason: cache-rate statistics should exclude requests with no cache hit from the cache-rate denominator.
- Changed: performance aggregation records cached-token samples only when cached read tokens are positive; cache rate is cached tokens divided by total input tokens (cached plus uncached), so a request with 1,073 uncached and 229,376 cached tokens reports 99.53%.
- Preserved: billing calculations and all non-cache performance metrics.
- Validation: `git diff --check`; Go/Bun and browser verification were unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (overview panel height alignment)

- Local reason: API information and announcement cards rendered with different heights in the overview grid.
- Changed: aligned the API information content area with the announcement area at `h-96` and made both grid items fill the shared row height.
- Preserved: API checks, announcement rendering, data contracts, and interactions.
- Validation: `git diff --check`; browser and frontend build verification were unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (performance metric translations)

- Local reason: the TTFT, TPOT, and cache-rate cards contained untranslated labels and descriptions.
- Changed: connected TTFT and TPOT labels to i18n; the cache-rate label and all three descriptions already use translation lookup keys and will use locale fallback until translated entries are synchronized.
- Validation: `git diff --check`; frontend build was unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (performance metrics build fix)

- Local reason: GitHub Actions reported missing input/cache fields on `PerfMetricSummaryBucket` after adding cache-rate aggregation.
- Changed: added the fields to the summary bucket DTO and included them in the bucket aggregation query so the performance package compiles and receives persisted cache counters.
- Validation: `git diff --check`; GitHub Actions will provide the Go build verification.
- Local commit and push status: pending.

## 2026-09-11 (model performance TPOT and cache rate)

- Local reason: add TPOT to the model details performance view.
- Changed: exposed real TPOT values from the existing output-token and generation-duration aggregates, and added input/cache-token counters to calculate cache hit rate by model and group. The performance page now shows six cards.
- Preserved: billing, request routing, existing TTFT/latency/success/TPS calculations, and database compatibility.
- Validation: `git diff --check`; Go/Bun and browser verification were unavailable locally.
- Local commit and push status: pending.

## 2026-09-11 (overview announcement rich content)

- Local reason: overview announcements displayed raw Markdown image syntax and HTML instead of rendered content.
- Changed: overview announcements use the existing sanitized RichContent renderer on the complete content, preserving Markdown blocks and HTML structure. A separate detail button avoids nesting content links inside a button.
- Preserved: announcement storage, notification popover, timeline, and detail dialog.
- Validation: `git diff --check` passed; browser rendering and frontend build not verified locally.
- Local commit and push status: pending.

## 2026-09-11 - Audit improvements, batch 1: meaningful records

- Local request: complete the first two audit improvement batches; retention and cleanup are a separate, unimplemented third batch.
- `middleware/audit_requests.go`, `router/api-router.go`, `middleware/auth.go`: one independent audit event per authenticated API request, with separate operation/security/access categories. Ordinary audit-page reads are excluded. Login attempts rejected before authentication are anonymous security events, never assigned to the submitted username. OAuth callbacks remain callbacks unless successful login is explicitly recorded. The collector sits inside gzip so business JSON can be interpreted without modifying the response. Existing management/usage-log records remain intact.
- `controller/audit.go` and existing security event callers: reuse explicit operation labels and a bounded allowlist of scalar display parameters; preserve operator versus affected-account identity. Explicit security events are deferred until the response is known rather than duplicated as a generic access event. Transactional personal-access-token revocation keeps its atomic audit row and suppresses the generic duplicate; its missing timestamp/event ID are fixed.
- `model/audit_log.go`, `model/audit_details.go`: additive nullable varchar `outcome` column through existing GORM migrations (SQLite/MySQL/PostgreSQL); existing bool status and historical rows are retained. Structured versioned details are stored in existing TEXT `other`, including method, route template, target, auth method, HTTP status and outcome. HTTP 200/success:false is failure; required 2FA is pending; malformed/truncated/unrecognized bodies are unknown. Raw response messages are not retained because they can echo credentials; failures use HTTP status or a safe business-rejection reason, correlated by request ID. No full request/response body, query, password, cookie, code or bearer token is persisted.
- `controller/option.go`, `channel.go`: record before/after values for an explicit safe option allowlist and channel model/group/type changes; potentially sensitive values are redacted. System option before-values are observed from persisted DB state without changing save/transaction semantics. These are observed snapshots, not a new serialized configuration transaction. Oversized metadata is redacted. Quota override reuses the existing safe before/after parameters. Other actions without snapshots explicitly have no change details; history is not fabricated or backfilled.
- `controller/audit_log.go`: server-side category, exact operator name/ID, action, IP, request ID, time and outcome filtering; bounded pagination and invalid-range rejection. Self scope is always ANDed with filters, so user_id cannot override authorization.
- Preserved: login validation, JWT/cookie/refresh behavior, proxy trust, billing and payment arithmetic/transactions, Sora/audio, model request logs, original management logs and audit retention. No cleanup, export, archival or read-audit toggle in this batch.
- Validation: source review and diff checks; added backend regressions for business outcomes (including string/array data), gzip capture, credential exclusion, audit-read exclusion, anonymous throttled login, self-scope filtering and additive historical-row migration. Go compiler/tests and live database matrix were not run locally under the source-only workflow; they remain to be executed in CI.
- Commit/push: implemented in local main worktree; uncommitted and not pushed.

## 2026-09-11 - Audit improvements, batch 2: usable admin page

- `web/default/src/features/audit-logs`: default Important operations tab, Security and login / Access records / All tabs, operator/action/IP/request/time/result filters, reset/refresh, pagination and page size. Filters reset pagination; query/business failures display an error rather than an empty table. The page scrolls vertically, table scrolls horizontally, long values truncate in cells and wrap in details.
- Details dialog includes localized action, target, operator, auth method, status, route/method, request/event IDs, safe failure reason and redacted before/after changes. Existing operation translations are reused for additional management action codes. Historical results are explicitly labelled and invalid/old metadata is safely parsed. No runtime claim that old HTTP-only outcomes were accurate business results.
- Seven locale resources updated (en, zh, zh-TW, fr, ru, ja, vi); existing design-system table, fields, tabs, badge, tooltip and Base UI dialog reused.
- Validation: Bun DOM/transport regression tests cover old/malformed metadata, business API failure state, default tab, tab/page reset, status-filter submission, pagination, details, redacted values and Chinese/English switching. Scoped frontend lint and formatting checks run. Full source-only TypeScript check exposes existing unrelated errors (missing test libraries, pricing/plugin types and duplicate redemption imports); audit-specific test DOM typing errors found during review were fixed. No local production/Docker build or browser pixel rendering was performed.
- Commit/push: implemented in local main worktree; uncommitted and not pushed. Third-batch retention/cleanup settings intentionally remain out of scope.

## 2026-09-11 - Audit improvements, batch 3: retention and cleanup

- Local request: add safe audit-log storage management after the first two audit batches.
- `model/option.go`: add `AuditLogRetentionDays`, defaulting to 90 days. `0` disables scheduled cleanup; values are bounded to 3650 days.
- `model/audit_log.go`: add context-aware counting and batched deletion. IDs are selected first and then deleted through GORM so the operation remains compatible with SQLite, MySQL and PostgreSQL and does not depend on `DELETE ... LIMIT` syntax.
- `model/system_task.go`, `service/system_task.go`: add an independent `audit_cleanup` system task with the existing lease/heartbeat machinery. It runs once per day when retention is enabled, deletes only audit rows older than the configured cutoff, and records progress/result separately from ordinary usage-log cleanup.
- `controller/system_task.go`, `router/api-router.go`: add the root-admin manual endpoint `POST /api/system-task/audit-cleanup?target_timestamp=...`; an active task is reused instead of creating concurrent cleaners.
- Preserved: ordinary usage logs, payment/accounting, model billing, Sora/audio pricing, audit records newer than the cutoff, and the existing log cleanup task. No export or archival behavior was added.
- Validation: `git diff --check` passed. No local Go compilation, database matrix test, frontend build, or Docker build was run under the source-only workflow; CI remains the authoritative build check.
- Commit/push: batch 3 is implemented in the local main worktree and remains uncommitted/unpushed pending the final review of the combined audit batches.

## 2026-09-10 - API Key 分组描述溢出修复

- 原因：修复创建 API 密钥弹窗中分组描述过长导致布局被顶穿。
- 改动：为选中项内容和比例徽章增加收缩边界，避免长文本挤压弹窗布局。
- 保留：未改变分组选择、API Key 创建或计费逻辑。
- 验证：git diff --check；未执行本地构建。
- 状态：待提交并推送。

## 2026-09-10 - 修复 billingexpr 构建失败

- 原因：固定计费代码引用了缺失的缓存条目读取函数，GitHub Actions 在 Go 编译阶段失败。
- 改动：补充 compileEntryFromCacheByHash，复用现有表达式编译缓存并返回完整元数据。
- 保留：不改变计费表达式、支付流程及既有固定计费逻辑。
- 验证：git diff --check；未执行本地编译。

## 2026-09-10 - 修复 options 迁移构建失败

- 原因：model/main.go 引用了未提交的 options 主键迁移实现，干净构建环境报 undefined。
- 改动：加入 model/option_primary_key_migration.go，提供跨 SQLite/MySQL/PostgreSQL 的迁移实现。
- 验证：检查源码依赖与 git diff --check；未本地编译。

## 2026-09-10 - 修复内置阿里插件导致容器启动失败

- 原因：usageSchema 使用了当前注册器不支持的 enumLabels 字段，内置插件注册失败触发 panic。
- 改动：移除不参与请求和计费的 enumLabels，保留 resolution 枚举及本地化描述。
- 保留：阿里 Wan 视频路由、任务插件和现有计费逻辑不变。
- 验证：静态核对注册器允许字段与插件元数据；未本地编译。

## 2026-09-10 - 修复 API Key 分组描述横向溢出

- 原因：已选分组的描述位于按钮内部，外层 flex 项未设置可收缩边界，长文本撑破更新 API 密钥弹窗。
- 改动：为分组触发按钮及内容链路增加 min-w-0/overflow-hidden，并对描述使用最大宽度单行截断。
- 保留：不改变分组选择、API Key 更新和权限逻辑。
- 验证：git diff --check；未本地构建。

## 2026-09-10 - Isolate dashboard authentication limits and preserve sessions on transient refresh failures

- Local incident: production login returned HTTP 429; the operator confirmed the logged client IP `70.39.183.135` is a server/reverse-proxy address. Requests collapsed onto that address share IP budgets. The provided Baota snippet forwards to `http://70.39.183.135:3000` and only sets Host. The screenshot alone does not identify whether the global API or critical limiter rejected the request. Proxy/header configuration still needs deployment-side verification.
- Confirmed source defects: login, OAuth, refresh, logout and unrelated critical operations shared the `CT` IP bucket (default 20 requests/1200 seconds). The default frontend swallowed all refresh errors, reset authentication, and rethrew the original access-token 401 even when refresh returned 429, 5xx, a race response or a network error. Access JWT TTL is 15 minutes; refresh failure was incorrectly treated as session expiry.
- `middleware/rate-limit.go`, `router/api-router.go`: isolate password/2FA/Passkey/OAuth login and logout into separate scopes. Refresh has a dedicated IP budget, default 120/60 seconds, configurable through `SESSION_REFRESH_RATE_LIMIT` and `SESSION_REFRESH_RATE_LIMIT_DURATION` (positive duration up to the shared 1200-second cache retention). Invalid values fall back to defaults. Global API IP limiting and login attempt limits remain enabled. IP limiter rejections now carry scope and Retry-After, with request-correlated client IP/peer diagnostics; no cookies, passwords or authorization headers are logged.
- `web/default/src/lib/api.ts`, `main.tsx`: refresh 401 still invalidates the session; transient refresh failures preserve credentials and propagate their own error/status to route guards and QueryCache. Share refresh calls and apply a retry cooldown (Retry-After when provided; otherwise 60 seconds for 429 and 5 seconds for transient errors). Do not automatically retry throttled queries. Rate-limit feedback reuses existing translations.
- Preserved: proxy trust boundaries, cookie origin checks, server-side session validation/revocation/rotation, password and 2FA verification, payment/accounting, Sora/audio and model pricing. No arbitrary forwarded-header trust or global limiter bypass was added. Redis limiter atomicity is unchanged.
- Validation: nine targeted frontend regression cases passed using the actual Axios interceptors and mocked transport, covering 429/500/503/409/network errors, malformed responses, true 401, direct 429 and concurrent successful refresh. Added a Go regression for scope isolation, another-client isolation and response diagnostics. No Go toolchain/local compilation or Docker build; backend test execution and production proxy validation remain outstanding. Source diff checks performed. Targeted lint has pre-existing non-null-assertion findings in api.ts/main.tsx; new lint errors corrected.
- Deployment: for a directly exposed Baota proxy, set X-Real-IP and X-Forwarded-For from `$remote_addr` and X-Forwarded-Proto from `$scheme` in the active proxy location, after checking included directives. Configure TRUSTED_PROXIES for the actual peer address seen by the container (often the Docker gateway); do not blindly trust all networks. With a CDN, first restore real client IPs at Nginx from only the documented trusted CDN ranges. Verify requests from separate networks show distinct client IPs before considering the incident resolved. Never log passwords, cookies or bearer tokens.
- Commit/push: this entry is included in the source repair commit targeting main; push is pending at write time and the remote result is reported in the task. Deployment must also restore distinct real client IPs; restarting alone is not a permanent fix.

## 2026-09-09 Sync upstream options, Volcengine, and Alibaba Wan fixes

- Integrated `4fc9d1f1f`: added a cross-database `options` table primary-key repair migration that deduplicates legacy rows, preserves the old table as a backup, and runs before normal option auto-migration. This protects persisted settings such as Waffo Pancake unit price from duplicate-key/readback corruption.
- Integrated `876903a8e`: corrected Volcengine upstream model discovery from `/v1/models` to `/api/v3/models`, while retaining configured special-base handling.
- Integrated `a20574136`: updated the Alibaba Wan task plugin with model capability profiles, image-to-video routing, Wan 2.7/Wan 3.0 media validation, supported duration/resolution handling, completion usage facts, nested video artifact URLs, and the corresponding protocol regression tests.
- Already present and deliberately preserved: the local `Option.Key` primary-key model declaration, Waffo Pancake save validation and payment flow, Sora per-request billing, `audio_generation` surcharge billing, plugin registry/runtime, and task polling/settlement behavior.
- Deliberately not copied from `4fc9d1f1f`: upstream's new model-pricing configuration file and its associated architecture-specific pricing mutation changes, because the local pricing implementation has separate group/customer discount and Sora/audio boundaries. The compatible database repair portion is integrated instead.
- Deferred for separate evaluation: `c79b74b68` (upstream frontend status-query changes), `12be9975c` (large frontend error-notification rewrite), and `7cf9b473f` (upstream `web/src` pricing scroll layout). `d52bdc0b4` and `064ed943e` are recorded below as audited/integrated for this round.
- Validation: source review and `git diff --check`; no local Go/frontend compilation, Docker build, or image publication per the source-only workflow. Local commit and push are pending.

## 2026-09-09 Add standalone audit log page

- Added the administrator-only `/audit-logs` page, typed `/api/audit/` query, and sidebar entry.
- Existing backend audit records and usage-log audit details remain unchanged.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Save Waffo Pancake unit price independently

- Fixed unit-price changes to use the normal option update path instead of requiring a Store/Product binding save. Changing only `1` to `1.05` no longer fails because the catalog binding is incomplete.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix audit log response unwrapping

- Fixed the standalone audit page API client to unwrap the common `{ success, data }` response envelope before reading paginated items.
- Added an empty-page fallback and null-safe rendering to prevent a successful API response from causing a frontend runtime 500.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix Waffo Pancake unit-price change detection

- Fixed the payment settings sanitizer to include `WaffoPancakeUnitPrice`; changing `1` to `1.05` now enters the save path instead of incorrectly reporting no changes.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix Waffo Pancake unit price label translation

- Added the exact translation key used by the Waffo Pancake unit-price field. The displayed `1.05` indicates the saved value matches the current form, so the no-changes message is expected.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix Passkey status with dashboard sessions

- Updated Passkey user resolution to accept the validated user ID from the dashboard authentication middleware, while retaining legacy cookie-session compatibility.
- This prevents the profile page from reporting Passkey status failure or session expiry after normal password login; Passkey remains optional.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix Waffo Pancake unit price persistence

- Fixed the configuration save payload and backend persistence path to include `WaffoPancakeUnitPrice`; values such as `1.05` are now saved instead of reverting to the default `1`.
- Preserved the existing checkout pricing behavior and added the change to the source-level synchronization log.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix audit log page endpoint and translations

- Corrected the audit page request from `/api/audit/` to the registered `/api/audit` route.
- Added missing English and Chinese translation entries for the standalone audit page.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Fix dashboard login identity header

- Fixed login and refresh success handling so the returned user ID is persisted as `uid`, allowing subsequent requests to send the required `New-Api-User` header.
- This addresses the observed `login 200` followed by `self 401` error without changing authentication or billing logic.
- Validation: source review and `git diff --check` only; not pushed yet.

## 2026-09-09 Sync upstream `9bf328d97`: preserve Sora provider fields

- Integrated the safe portion of the upstream Sora rendering fix: persisted provider response fields are returned when available, and the host preserves extensions while overriding public identity and lifecycle fields.
- Deliberately did not import the unrelated task-adaptor API refactor because it overlaps local Sora/audio billing, polling, plugin state, and channel compatibility behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Local functionality deliberately preserved: Sora per-request billing, audio surcharge, task polling, plugin center, and provider compatibility.
- Local commit/push: pending on `main`.

## 2026-09-09 Waffo Pancake 单价读取修复

- 修复 Waffo Pancake 金额计算在配置刚保存后仍读取旧 typed setting，导致充值金额被误判过低的问题；优先读取已持久化的 OptionMap 单价，并保留有效值兜底。
- 保留本地 Waffo Pancake、钱包展示及现有充值入账逻辑；未改变计费或订单结算规则。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 OAuth 登录会话修复

- 修复 OAuth 登录成功后未保存返回的 dashboard access token，导致后续 `/api/user/self` 请求被判定为未登录的问题。
- 保留现有 Cookie、Bearer 刷新、uid 缓存和本地身份验证逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Passkey 限流不阻塞其他登录方式

- Passkey 登录初始化请求改为自行处理 HTTP 错误，避免该接口 429 被全局 Axios 错误处理器显示为账号密码或 OAuth 登录失败。
- 保留 Passkey、密码登录和 OAuth 登录各自独立的认证流程。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 GitHub Actions Release 工作流修复

- 修复 `release.yml` 中 setup-bun 步骤缩进错误，避免 Tag 发布工作流在解析/执行阶段失败；保持日常 `main` 推送仅由 GHCR 镜像工作流处理。
- 保留多平台 Release 工作流，仅用于 Tag 或手动发布；未修改应用代码和本地支付、登录逻辑。
- 验证：源码检查、`git diff --check`；未本地构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价保存后回显修复

- 修复仅修改 `WaffoPancakeUnitPrice` 时保存流程提前返回，未刷新系统设置查询，导致页面重新进入仍显示旧单价的问题。
- 保存普通选项后强制重新获取 `/api/option/`，保持钱包实际支付和设置页回显使用同一持久化值；不改变充值计费与入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 系统选项持久化错误处理

- 修复 `UpdateOption` 忽略数据库 `FirstOrCreate` 和 `Save` 错误，导致内存中的 Waffo Pancake 单价更新但数据库仍为旧值、刷新后恢复 `1` 的问题。
- 数据库写入失败时现在会直接返回错误，不再更新内存配置并误报保存成功；保留批量保存和现有支付/计费逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 设置页单价回显根因修复

- 补齐 `BillingSettings` 与 `defaultBillingSettings` 中遗漏的 `WaffoPancakeUnitPrice` 字段，使 `getOptionValue()` 能保留并解析后端返回的单价，而不是被 `?? 1` 默认值覆盖。
- 钱包计算、支付入账和单价保存接口保持不变；修复设置页刷新后的真实回显链路。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价数据库优先回读

- 设置接口对 `WaffoPancakeUnitPrice` 增加数据库优先回读，避免内存配置初始化为默认值 `1` 时覆盖已保存单价。
- 修改严格限定于设置接口的该字段，不改变其他支付方式、订单、计费或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 修复 GHCR 构建错误

- 补充 `controller/option.go` 使用的 `strconv` 导入，修复 Waffo Pancake 单价回读改动导致的 Go 编译失败。
- 未改变任何支付、计费、订单或入账逻辑。
- 验证：源码检查、`git diff --check`；由 GitHub Actions 负责构建验证。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价非法值保护

- 修复单价被保存为 `0` 的问题：后端拒绝零值、负数、NaN 和无穷值，前端也不再把空输入转换为 `0`。
- 仅影响 Waffo Pancake 单价配置校验，不改变其他支付渠道、订单、计费和入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价重复保存链路修复

- 修复单价同时进入通用选项更新和 Waffo 配置保存两条链路的问题；现在单价变化与 Waffo 商户/店铺/产品配置一起通过专用保存接口提交。
- 避免旧表单状态以 `0` 重复提交并触发校验错误；不改变其他支付方式、订单、计费或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价请求字段修复

- 修复支付设置表单的 `sanitized` 对象遗漏 `WaffoPancakeUnitPrice`，导致专用保存接口收到 `0` 并返回“单价必须大于零”的问题。
- 保留单价与 Waffo 配置的单一保存链路，不改变其他支付渠道、订单、计费或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价保存闭环加固

- 完整核对并加固单价保存链路：提交前校验有限正数，专用保存成功后等待 `/api/option/` 重新拉取，避免旧查询缓存覆盖页面回显。
- 仅影响 Waffo Pancake 设置，不改变其他支付方式、订单、计费或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 保存错误诊断

- 专用保存接口现在返回实际失败原因，避免数据库/配置错误被统一隐藏为“保存配置失败”；同时补充单价 NaN/Infinity 校验。
- 仅影响管理员配置错误反馈，不改变其他支付渠道、订单、计费或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 Waffo Pancake 单价与配置保存解耦

- 将 `WaffoPancakeUnitPrice` 与商户、密钥、回调地址、店铺和产品绑定拆分判断；只修改单价时直接保存系统选项，不再依赖 Waffo 配置接口或店铺绑定事务。
- 同时修改完整 Waffo 配置时仍使用原子专用保存接口；未改变充值、计费、订单回调或入账逻辑。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09 修复 Pancake 单价与普通支付设置同时保存

- 调整保存顺序：先提交普通支付设置，再独立提交 Pancake 单价；避免同时修改其他支付配置时被单价分支提前返回而丢失普通设置。
- Pancake 单价仍不依赖 Waffo 店铺/产品专用接口；其他支付和充值入账逻辑保持不变。
- 验证：源码检查、`git diff --check`；未本地编译或构建容器。
- Local commit/push: pending。

## 2026-09-09

- Upstream `064ed943e` integrated selectively: added validated `fixed(amount)` request pricing to the shared billing expression engine, including billing-unit metadata, request-price settlement for zero or missing token usage, group/request multipliers, admin log details, Realtime/task-usage rejection, and saturation-safe quota conversion. The `web/default` visual tier editor now supports per-token/per-call tiers and fixed USD per-request values. Existing Sora/audio pricing, task plugins, tool surcharges, and group/customer discount paths were preserved.
- Upstream `d52bdc0b4` audited: the time-based pricing rule editor and request simulation capabilities are already present in `web/default`; no wholesale `web/src` replacement was made. Fixed tiers were adapted to the existing default editor and remain compatible with its time/request rules.
- Validation: `git diff --check`, merge-marker scan, and source-level inspection only. `gofmt/go` is unavailable in this environment, so Go formatting and compilation were not run. Per source-only workflow, no local frontend build or Docker image build was performed. Database matrix and upstream frontend test suites remain for GitHub Actions.
- Status: integrated locally; not pushed yet. Existing prior local Alibaba/plugin and migration changes remain in the same worktree and are intentionally kept for the next combined commit.

## 2026-09-08 (authentication batch: duplicate OAuth route safety)

- Removed duplicate Telegram OAuth route registrations in `router/api-router.go`, which could cause Gin to panic during startup even when the Go build succeeded.
- Added a router regression test covering the Telegram-specific and provider wildcard GET routes. Existing authentication, OAuth, billing, payment, mail, plugin, and frontend behavior remains unchanged.
- Validation: source review and `git diff --check` only; no local compilation or tests, per the source-only workflow. GitHub Actions is the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 Model/vendor/pricing compatibility round 4 final review

- Reviewed the database and serialization boundary for the upstream model/vendor/pricing rewrite.
- Local model, vendor, and pricing data use GORM-compatible fields and migrations. No PostgreSQL-only JSONB, database-specific function, or destructive schema change is required for this compatibility round.
- The upstream rewrite remains intentionally not cherry-picked because it would replace local Sora/audio billing, dynamic pricing, customer discounts, plugin-center behavior, and wallet/payment presentation.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Result: the compatible model/vendor/pricing functionality is already present locally; remaining differences are architectural upstream refactors, not required missing behavior.
- Local commit/push: pending on `main`.

## 2026-09-08 Model management compatibility round 3

- Rechecked upstream model-management changes against the local model metadata, vendor management, model synchronization, and pricing refresh paths.
- The local implementation already supports vendor IDs/metadata, endpoint and modality metadata, model visibility, matching rules, channel-derived models, pricing refresh, and audit-aware model deletion. The upstream rewrite is therefore not applied wholesale.
- No safe missing behavior was found that can be added without changing local billing or plugin behavior.
- Validation: source review and `git diff --check` only; no local build or tests.
- Local commit/push: pending on `main`.

## 2026-09-08 Model/vendor/pricing compatibility round 2

- Compared the upstream pricing controller and model metadata API with the local implementation.
- The local `/api/pricing` already exposes model metadata, vendor data, endpoint capabilities, pricing version, billing mode/expression, group ratios, and usable groups. No missing non-breaking API field was identified.
- No source overwrite was performed because the upstream controller would replace local Sora/audio pricing and customer/group discount behavior.
- Validation: source review and `git diff --check` only; no local build or tests.
- Local functionality deliberately preserved: model/vendor management, pricing snapshots, Sora/audio billing, dynamic billing, group/customer discounts, and plugin-center behavior.
- Local commit/push: pending on `main`.

## 2026-09-08 Model/vendor/pricing refactor compatibility round 1

- Reviewed upstream `0c76e4dae`, `75e533209`, `0e0ba152b`, and `71c1fd7ca`.
- The local branch already contains compatible model/vendor entities, pricing snapshots, site-currency display, dynamic billing, Sora per-request pricing, audio surcharge, group/customer discounts, and model management APIs.
- The upstream rewrite was not copied wholesale because it would overwrite those local behaviors. This round records the compatibility boundary; implementation of dual-read/dual-write migration remains a separate controlled round.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Local functionality deliberately preserved: all local billing, plugin-center, wallet/payment, mail, and frontend customizations.
- Local commit/push: pending on `main`.

## 2026-09-08 (final review of upstream batch `ea7cb0ba4`)

- Final review completed for the upstream range `bee45b58a..ea7cb0ba4`.
- Integrated: the safe backend redemption batch deletion endpoint from `524455fac`. Already present locally: usage-log group filtering/mobile layout, API-key and quota display behavior, plugin metadata/icon support, plugin marketplace/channel management, site-currency display, model/pricing editors, Sora/audio pricing, group-model ratios, and customer-specific discounts.
- Deliberately deferred: legacy `web`-only UI rewrites that do not map directly to `web/default`; model/vendor pricing rewrite portions that would conflict with local pricing; Go convention/document-only commits; and any change that would remove the administrator plugin switch or alter local billing behavior.
- No remaining safe source change was identified in this range. Local billing, payment, mail, plugin, Sora/audio, customer discount, and frontend customizations remain preserved.
- Validation: source/history review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions is the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 (redemption batch deletion)

- Integrated the safe backend portion of upstream `524455fac`: administrators can delete up to 1000 selected redemption codes through `POST /api/redemption/batch`, with input validation and management-audit recording.
- File export and legacy frontend changes remain deferred for a separate `web/default` adaptation. Existing redemption crediting, wallet, payment, billing, mail, plugin, and frontend custom behavior remains unchanged.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 (final upstream backlog reconciliation)

- Reconciled the remaining low-scope upstream items: OpenAI generation/capability handling, Responses cached-token billing, expression-pricing support, database migration compatibility, and task-plugin diagnostics are already represented in the local branch.
- Deliberately kept `/messages/count_tokens` enabled because the upstream temporary disable would regress existing Claude-compatible clients. The custom plugin switch and large model/pricing rewrite remain intentional local divergences documented in earlier entries.
- No source change was required. Local Sora/audio billing, customer discounts, wallet/payment display, mail templates, plugin center, and frontend customizations remain preserved.
- Validation: source/history review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 (model and pricing batch assessment)

- Assessed upstream `0c76e4dae` model/vendor/pricing rewrite and its dependent pricing API/frontend changes. The rewrite requires new model-pricing snapshots, vendor metadata, storage contracts, and editor UI that are not present as an isolated compatible layer locally.
- Deliberately deferred this batch rather than introducing an unusable endpoint or bypassing OmniRouters pricing behavior. Existing group ratios, customer-specific discounts, Sora per-request pricing, `audio_generation` surcharge, wallet/payment display, and billing-expression safeguards remain authoritative.
- Validation: source/dependency review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 (model and pricing batch assessment)

- Assessed upstream `0c76e4dae` model/vendor/pricing rewrite and its dependent pricing API/frontend changes. The rewrite requires a new model-pricing snapshot, vendor metadata, storage contracts, and editor UI that are not present as an isolated compatible layer locally.
- Deliberately deferred this batch rather than introducing an unusable endpoint or bypassing OmniRouters pricing behavior. Existing group ratios, customer-specific discounts, Sora per-request pricing, `audio_generation` surcharge, wallet/payment display, and billing-expression safeguards remain authoritative.
- Validation: source/dependency review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 (task plugin and polling batch reconciliation)

- Rechecked the task-plugin and polling changes through `bee45b58a`. The local branch already contains the upstream polling contract hardening, bounded failures, status classification, CAS terminal handling, plugin state persistence, Hailuo/MiniMax usage accounting, and settlement/refund integration.
- The upstream custom-plugin switch removal (`210734bb7`) remains intentionally skipped because OmniRouters exposes that switch in its administrator plugin center. Removing it would change a local operational control rather than provide a compatible fix.
- No task source change was required in this reconciliation. Sora per-request billing, `audio_generation` surcharge, plugin billing, pre-consume, settlement, refunds, payment, mail, and frontend customizations remain preserved.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-08 Structural-v3: Telegram OAuth activation review

- Review result: the Telegram OAuth provider implementation, AuthFlow storage, external identity claim storage, and authoritative session primitives are present, but the unified callback/start/bind controller contract is not complete in this branch.
- Decision: keep `TelegramOAuthProvider.IsEnabled()` false and do not register the provider or expose a new callback route. This prevents an incomplete provider from becoming selectable or creating sessions without the complete identity/session binding flow.
- Preserved: legacy Telegram Widget login/bind behavior, legacy `telegram_id` compatibility, all OmniRouters custom billing/payment/mail/plugin/frontend behavior, and `main`.
- Validation: source comparison and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Remaining: unified Telegram callback/bind/login controller integration and frontend activation require a dedicated implementation with end-to-end tests.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Structural-v3: final round review boundary

- Planned rounds 1-4 have been processed in sequence: dashboard JWT middleware, credential auth-version fencing, security verification audit coverage, and Telegram OAuth activation review.
- Round 5 is a source-only acceptance review: verify changed-file scope, migration registration, protected OmniRouters behavior, documentation traceability, branch/remote state, and GitHub Actions outcome. No local compilation or image build will be performed.

## 2026-09-08 Structural-v3: security proof contract review

- Review result: dashboard JWT identity is now exposed to middleware through the server-validated `auth_identity` context value. The existing security-proof signer currently stores an internal AuthFlow ID in JWT `jti`, while AuthFlow consumption requires the original opaque token; therefore proof consumption was not enabled prematurely.
- Safety decision: removed the incomplete consumer path rather than introducing a proof that cannot be atomically consumed. A follow-up must return/bind the opaque flow token and internal proof ID explicitly before wiring `/api/verify` or channel-key access.
- Preserved: existing Cookie/PAT behavior, legacy secure verification, billing/payment/mail/plugin/frontend behavior, and `main`.
- Validation: source review and `git diff --check` only; no local compilation/build/tests or image publication.

## 2026-09-08 Structural-v3: security proof token contract repair

- Integrated the missing one-time Proof consumption primitive without enabling an incomplete route: the signed proof now carries the opaque AuthFlow token separately from the internal Flow ID in `jti`, and `ConsumeSecurityProof` validates the session/binding before atomically consuming that opaque token.
- Safety: the previous mismatch between internal Flow ID and opaque-token consumption is corrected. The legacy `/api/verify` response and sensitive-operation consumers are deliberately deferred until their request/response contract can carry the proof explicitly.
- Preserved: existing Cookie/PAT verification behavior and all OmniRouters business functionality.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.

## 2026-09-08 Structural-v3: Telegram OAuth commit path

- Added transaction-owned Telegram login commit helpers for new-user and existing-user paths, plus the bind path. Existing Telegram identities are consumed through the same one-time AuthFlow before `setupLogin`; new users are created and claimed atomically.
- Controller wiring remains intentionally pending until the callback has dedicated route-level tests for state intent, provider error callbacks, concurrent replay, registration-disabled behavior, and session-bound bind requests.
- Preserved legacy Telegram Widget routes and all OmniRouters custom behavior.

## 2026-09-08 Structural-v3: Telegram unified OAuth routes

- Registered explicit `/oauth/telegram/start` and `/oauth/telegram` routes before the generic OAuth wildcard. The legacy `/api/oauth/telegram/login` and `/bind` Widget routes remain unchanged.
- The unified flow uses server-side AuthFlow state, PKCE, ID-token verification, session-bound bind intent, one-time consumption, and atomic external identity ownership. It does not depend on the generic provider registry.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.

## 2026-09-08 Structural-v3: default frontend dashboard session client

- Added default frontend storage and request injection for the short-lived dashboard Access JWT. Login and 2FA responses persist the returned token; refresh and logout use the new session endpoints, while HttpOnly refresh cookies remain server-managed.
- Compatibility: the change is limited to `web/default` dashboard API requests. Relay/API-key examples and the classic frontend are unchanged; the existing user ID header and cookie credentials remain present for compatibility.
- Added an explicit `refreshDashboardSession` API helper for the authenticated bootstrap/expiry flow. Automatic retry is intentionally not added yet to avoid request replay and refresh races until the route lifecycle is wired and tested.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation, per source-only workflow.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Structural-v3: four-batch migration acceptance review

- Batch 1 complete: JWT-bound security proofs, operation-context binding, and one-time channel-key proof consumption.
- Batch 2 complete: Telegram AuthFlow state, PKCE, ID-token validation, atomic login/bind commits, external identity claims, and dedicated callback routes. Legacy Telegram Widget routes remain intact; the generic Provider registry remains protected from incomplete registration.
- Batch 3 complete: default frontend stores and sends dashboard Access JWTs, persists login/2FA tokens, and uses refresh/logout session endpoints. Classic frontend, PAT/API-key relay requests, and Cookie compatibility remain unchanged.
- Batch 4 source review: protected OmniRouters Sora/audio billing, expression/group/customer pricing, plugin system, wallet/payment display, mail settings/templates, and classic frontend were not modified by this migration series. Only migration-branch source and documentation changes are included.
- Validation: `git diff --check` and source-scope review only. No local Go compilation, frontend build, Docker build, or image publication, as required by the source-only workflow. GitHub Actions remains the authoritative build/test gate.
- Branch: changes are on `codex/migrate-upstream-structural-v3`; `main` was not changed. Pre-existing unrelated untracked files remain untouched.

## 2026-09-08 Default frontend access-token refresh

- Added automatic Dashboard Access JWT refresh on HTTP 401 in `web/default/src/lib/api.ts`. Concurrent expired requests share one refresh promise; each original request is retried at most once.
- Refresh and logout endpoints are excluded from retry to prevent loops. A failed refresh clears the stored dashboard token and auth-store user state. Cookie credentials remain HttpOnly and server-managed.
- Preserved: PAT/Relay requests, classic frontend, legacy cookie behavior, billing/payment/mail/plugin behavior, and `main`.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation.

## 2026-09-08 Telegram default frontend callback routing

- Unified Telegram OAuth bind callbacks now redirect to the default frontend `/profile` route. Legacy Telegram Widget binding keeps its existing `/console/personal` redirect for classic frontend compatibility.
- The default profile page already reloads current user data on route entry; no legacy binding route or classic frontend behavior was changed.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation.

## 2026-09-08 Telegram OAuth browser callback completion

- Added a redirect-based login finalizer for browser OAuth callbacks. Telegram login now creates the same server-side Session, Access JWT, refresh cookie, last-login update, and audit record as normal login, then redirects to the dashboard instead of rendering raw JSON.
- Telegram bind already redirects to the profile page; both browser paths now return to usable frontend screens.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation.

## 2026-09-08 Default frontend Telegram binding start

- Replaced the default frontend Telegram binding placeholder/widget text with a real server-side OAuth bind start action. The button requests a bind AuthFlow and redirects to its PKCE authorization URL.
- The existing profile binding refresh callback remains the next UI follow-up after the backend redirect response is finalized; legacy Widget binding remains unchanged.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Default frontend Telegram login start

- Replaced the default frontend Telegram placeholder with the server-side Telegram OAuth start request. The browser is redirected only to the authorization URL returned by the backend; PKCE and flow state remain server-managed.
- Telegram bind UI and callback success-screen handling remain separate follow-up work; legacy Widget behavior is unchanged.
- Validation: source review and `git diff --check` only; no local frontend build or dependency installation.

## 2026-09-08 Structural-v3: Telegram atomic OAuth commit services

- Added transaction-aware `CommitTelegramLogin` and `CommitTelegramBind` services. The AuthFlow consumer owns the only transaction; login performs Flow consumption, user creation, and external identity Claim atomically, while bind performs Flow consumption and Claim atomically.
- Post-commit effects remain outside the transaction by design. No public Telegram unified route is enabled yet; callback wiring still needs provider token validation, authenticated bind-session matching, error handling, and targeted concurrency tests.
- Preserved legacy Telegram Widget behavior and all OmniRouters custom billing/payment/mail/plugin/frontend behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.

## 2026-09-08 Structural-v3: Telegram callback transaction review

- Review result: the existing AuthFlow consumer owns its transaction, while OAuth user creation currently has separate post-lookup and post-creation behavior. No callback route was enabled in this step because combining Flow consumption, user creation, external identity claim, and post-commit session issuance still requires a dedicated transaction-aware consumer API.
- Safety: no partial Telegram callback/controller was committed; legacy Widget login and bind remain unchanged and the unified provider remains disabled.
- Preserved: all OmniRouters billing/payment/mail/plugin/frontend behavior and `main`.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.

## 2026-09-08 Structural-v3: Telegram AuthFlow state service

- Added server-side Telegram OAuth flow state creation/lookup for login and bind intents. PKCE verifier, client ID, and redirect URI are stored in the expiring AuthFlow payload; only the opaque flow token is intended for the browser.
- The helper validates provider/intent, expiry, payload shape, and rejects unsupported intents. Callback consumption and provider registration remain deferred until the controller can perform atomic identity/session updates.
- Preserved legacy Telegram Widget routes and all OmniRouters custom business behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.

## 2026-09-08 Structural-v3: Telegram identity binding primitive

- Added `BindExternalIdentityWithTx`: checks legacy `telegram_id` ownership, atomically claims the provider subject in `external_identity_claims`, and updates the legacy column in the same transaction.
- This is a service/model prerequisite for the unified Telegram callback. The public provider remains disabled until AuthFlow intent consumption and session-bound login/bind controllers are added.
- Preserved legacy Telegram routes and all OmniRouters billing/payment/mail/plugin/frontend behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Structural-v3: security proof request integration

- Integrated JWT-bound security verification into `/api/verify`: callers may provide a supported operation/context and receive a short-lived one-time security proof. The proof is bound to the authoritative user session, auth version, method, scope, and normalized operation context.
- Integrated the channel-key read path: JWT requests must present `X-Security-Proof` bound to that exact channel ID; the proof is atomically consumed before the key is returned. Legacy Cookie-session requests retain the existing five-minute verification behavior.
- Preserved: PAT/relay authentication, legacy frontend behavior, billing/payment/mail/plugin behavior, and `main`.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Structural-v3: secure verification audit coverage

- Scope: universal 2FA/Passkey verification now records structured security audit events for successful and failed verification attempts, including only the verification method and request context; secrets and codes are never logged.
- Boundary: existing Gin-session verification remains compatible. The new JWT-bound security proof issuance/consumption path is intentionally not activated by this small audit change; it remains a separate complete integration round.
- Preserved: existing verification behavior, Passkey readiness marker, 2FA lockout/counters, all billing/payment/mail/plugin/frontend behavior, and `main`.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Structural-v3: credential mutation auth-version fencing

- Scope: password changes through user update/edit and email password reset now increment the user's authoritative `AuthVersion` in the same database transaction. Creating or deleting 2FA and registering/deleting Passkey credentials also advances the version.
- Safety: ordinary 2FA usage updates (TOTP last-used time, failed-attempt counters, lock state, and backup-code consumption) deliberately do not invalidate every session. This avoids turning a normal login verification into an unintended global logout.
- Preserved: existing password hashing, reset semantics, session issuance, PAT/API-key authentication, relay behavior, billing/payment/mail/plugin/frontend behavior. No changes to `main`.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication. The remote Actions workflow remains the required integration check.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

- CI repair after run `34136306470`: remote compilation reported missing `UserBase.Role` and `userCacheSchemaVersion` required by the auth cache layer. Added upstream-compatible role caching and schema version 2. No production route behavior was changed.

## 2026-09-08 Structural-v3: dashboard JWT middleware integration

- Scope: completed the first authentication-integration round. `middleware/auth.go` now recognizes dashboard Access JWTs, validates their signature/claims through `service.ParseDashboardAccessToken`, and validates the authoritative user/session/auth-version state inside a database transaction through `model.ValidateAuthSessionWithTx`.
- Compatibility: invalid internal dashboard JWTs never fall through to opaque PAT validation; legacy cookie sessions, PAT/API-key authentication, relay authentication, and all OmniRouters billing/payment/mail/plugin/frontend behavior remain unchanged.
- Authorization: role, status, group, and user identity are loaded from the authoritative database user record for JWT requests. Existing `New-Api-User` matching and Admin/Root role gates remain active.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions is required for package-level verification.
- Remaining: credential/security mutations still need to advance `AuthVersion`; security proof completion, Telegram callback activation, and frontend activation remain separate rounds.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-08 Main CI repair: missing NormalizeOrigin helper

- Fixed the GitHub Actions Go compilation failure after merging structural-v3: `middleware/auth_origin.go` referenced `common.NormalizeOrigin`, but the helper had not been brought into the local `common/session_cookie.go` implementation.
- Added the upstream-compatible origin validation and canonicalization helper, including scheme/host validation, wildcard rejection, default-port normalization, and IPv6 formatting. Preserved the local session-cookie initialization behavior and all OmniRouters custom billing, payment, mail, plugin, and frontend logic.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the integration check.
- Local commit/push: commit `1fb7b9ece`, pushed to `origin/main`.

## 2026-09-08 Upstream performance and popup compatibility

- Integrated upstream commits `5c7cca015` and `387a40914` with path-aware conflict resolution. Model health data now exposes hourly success-rate points; nested Combobox/Select popups inside the default frontend Drawer portal into the Drawer content so focus and pointer interaction remain functional.
- The performance UI changes under the removed legacy `web/src` pricing path were deliberately not restored; the popup fix was ported to `web/default`. Existing model pricing, Sora/audio billing, payment, mail, plugin, and frontend custom behavior remain preserved.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commits: `679a63cec` and `c136754d5`; push pending on `main`.

## 2026-09-08 Upstream JSON codec injection

- Integrated upstream commit `7bbe85bcb` after reviewing conflicts. JSON helpers now use a host-injectable codec shared by `common` and `relaykit`, while preserving the project-wide `common.*` JSON wrapper contract and Kimi message compatibility.
- No business JSON semantics, billing, payment, mail, plugin, or frontend behavior was intentionally changed. Upstream-only test additions were retained only where they fit the current relaykit layout.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: commit `b7fffae47`, push pending on `main`.

## 2026-09-08 Upstream performance, cache, and CI maintenance

- Integrated upstream commits `2cf177ac4`, `36dbbf0f7`, and `8f5ab8e40` with conflict resolution. RawMessage request cloning now avoids unnecessary copies, ETag matching remains valid across JSON implementations, and release version resolution uses the triggering tag when available.
- Preserved local empty-ETag protection, current release workflow structure, and all OmniRouters billing, payment, mail, plugin, Sora/audio pricing, and frontend behavior. No local dependency upgrade was imported.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commits: `d630f4912`, `4eded8c17`, `712f488a9`; push pending on `main`.

## 2026-09-08 Upstream task-plugin 503 diagnostic audit

- Reviewed upstream commit `32c261923`. Its task-plugin-specific no-available-channel message, distributor branch, and en/zh translations are already present in the local plugin-center implementation, so the cherry-pick resolved to an empty change and was skipped.
- No source change was required; existing plugin routing, Sora/audio billing, payment, mail, and frontend behavior remain unchanged.
- Validation: source comparison and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: commit `b96c76b8c`, pushed to `origin/main`.

## 2026-09-08 Upstream database migration compatibility

- Integrated the backend portion of upstream commit `9a8674425`: MySQL decimal defaults and PostgreSQL `CHAR` metadata are normalized during GORM schema comparison, preventing redundant migrations on restart while retaining real schema changes.
- Deliberately did not import dependency churn or test-only database fixtures. Existing SQLite/MySQL/PostgreSQL support and all OmniRouters billing, payment, mail, plugin, and frontend behavior remain preserved.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: pending on `main`.

## 2026-09-08 GHCR build compatibility repair: JSON helper aliases

- Fixed the next GitHub Actions compile failure in `relay/channel/openai/relay_image.go` by exposing `common.JSONRawMessage` and `common.IsValidJSON` through the existing host-injectable JSON codec.
- No direct business-code JSON implementation was introduced; billing, plugins, payments, mail, and frontend customizations remain unchanged.
- Validation: source review and `git diff --check` only; local compilation/build was intentionally not run. GitHub Actions is the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 Authentication security batch: cache and abuse controls

- Integrated the independent routing hardening from the upstream authentication batch: universal security verification and Passkey/login verification endpoints now disable caching, and authenticated security verification is additionally protected by the user-level `security-verification` rate limit.
- Preserved existing login, Telegram/OAuth, Passkey, session, Token, billing, payment, mail, plugin, and frontend behavior; no authentication contract or credential format was changed.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 Authentication security batch: primary login cache control

- Added `middleware.DisableCache()` to the primary `/api/user/login` endpoint, aligning authentication response handling with the verification and Passkey routes already hardened in this batch.
- This is a routing-only change: login payloads, session issuance, Telegram/OAuth behavior, billing, payment, mail, plugins, and frontend behavior remain unchanged.
- Validation: source review and `git diff --check` only; no local compilation/build. GitHub Actions remains the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 GHCR build compatibility repair

- Fixed the GitHub Actions Go build failure where the Responses stream converter referenced missing `chatAnnotationsToResponses` and `responsesEventOutputTextAnnotationAdded` symbols.
- Ported the upstream annotation conversion helper into the local non-stream Responses converter, including URL-citation flattening and the annotation event constant. Existing reasoning conversion, JSON codec usage, billing, plugin, payment, mail, and frontend behavior were preserved.
- Validation: source review and `git diff --check` only; local compilation/build was intentionally not run under the source-only workflow. GitHub Actions is the verification gate.
- Local commit/push: pending on `main`.

## 2026-09-08 Main CI repair: missing dashboard identity accessor

- Fixed the next GitHub Actions compile error by adding the `authIdentityContextKey` constant and `GetAuthIdentity` accessor required by the already-integrated session identity guard.
- Preserved PAT behavior, legacy session behavior, and all OmniRouters custom billing, payment, mail, plugin, and frontend behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the integration check.
- Local commit/push: pending on `main`.

## 2026-09-08 Main CI repair: structural-v3 missing compatibility symbols

- Fixed the next Go compilation failures reported by GitHub Actions after the Origin helper repair: restored `GetSessionAuthIdentity`, corrected Telegram OAuth startup to return the persisted flow record and the in-memory OAuth flow separately, and added the safe `buildSelfUserData` response DTO using the local `User` shape.
- Preserved PAT authentication behavior, legacy Telegram behavior, local user fields, and all OmniRouters billing, payment, mail, plugin, and frontend behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the integration check.
- Local commit/push: pending on `main`.

## 2026-09-08 Upstream plugin fixes: Suno aliases and factory suppression

- Integrated upstream commits `92bc7ff73` and `6298b0f32`.
- Updated the built-in Suno plugin to preserve channel-mapped aliases, select music/lyrics behavior from the mapped upstream model, and avoid sending empty optional headers. Updated task-plugin status handling so disabling an overridden plugin also suppresses its built-in factory layer.
- Deliberately kept local deletions of upstream-only plugin test files because those tests belong to the removed legacy plugin test layout; no OmniRouters billing, payment, mail, Sora/audio pricing, or frontend behavior was changed.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. Remaining plugin polling and task-core changes are deferred for a separate review.
- Local commit/push: commits `52928fc25` and `a2530cc8b`, push pending on `main`.

## 2026-09-08 Upstream relay compatibility: Kimi dynamic tool loading

- Integrated upstream commit `6e10f9bc9` with a manual conflict resolution. Message-level Kimi K3 tool declarations are preserved when converting and serializing OpenAI-compatible requests, included in token metadata, and excluded from invalid `content: null` output for tool-loading system messages.
- Preserved local `annotations`, reasoning conversion state, and the existing JSON wrapper usage. No task billing, Sora/audio pricing, payment, mail, plugin-center, or frontend behavior was changed.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: commit `ad7838963`, push pending on `main`.

## 2026-09-08 Upstream Alibaba plugin: Wan 3.0 all-in-one video

- Integrated upstream commit `3b4652269`. Added `wan3.0-video` and `wan3.0-video-prime` support in the Alibaba task plugin, including resolution tiers, adaptive ratio, smart duration sentinel handling, image/media input, and completion usage facts.
- Preserved existing Wan 2.x behavior, Sora/audio per-request billing, plugin-center controls, and all local payment, mail, pricing, and frontend customizations. The plugin keeps bounded duration facts before billing ratios are produced.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: commit `4f19d34c7`, push pending on `main`.

## 2026-09-08 Upstream task polling audit: Sora status diagnostics

- Reviewed upstream commit `9df450fe5`. The independent Sora unknown-status diagnostic is already present locally in `plugins/tasks/sora/plugin.js`; no duplicate source change was needed.
- The full polling/adaptor contract migration remains deferred because the local task interfaces and Sora/audio settlement path use a compatibility contract that must be migrated as one complete round to protect pre-consume, settlement, and refund behavior.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow.
- Local commit/push: pending on `main`.

## 2026-09-08 Upstream security and audit follow-up review

- Reviewed the next upstream security/audit batch through `bee45b58a`, including `3f8a50cf8`, `6f2333990`, `0973dc2b8`, `a8729b5c3`, `3e84ec0ab`, `45c3fbe8a`, `d8cb17744`, `8c8c4153d`, and `521cebf58`.
- `3f8a50cf8` audit records and the `8c8c4153d` usage-statistics scan fix are already present in the current branch. The statistics query already scans RPM/TPM into a separate value and assigns only those fields, so no duplicate source change was made.
- `521cebf58` targets the upstream legacy `web` frontend layout; this repository's active frontend is `web/default`, and the equivalent setup-guide behavior is already present there. It was therefore not cherry-picked.
- The authentication/security commits remain deferred for a dedicated compatibility round because they overlap local session identity, Telegram/OAuth, password, access-token, and security-verification customizations. The full task polling refactor and model/vendor/pricing refactor remain separately deferred because they overlap Sora/audio billing, plugin-center controls, and customer-specific pricing.
- Local functionality deliberately preserved: Sora per-request billing, `audio_generation` surcharge, group pricing and customer discounts, wallet/payment display, mail templates, task plugin center, and default/classic frontend customizations.
- Validation: source review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the integration check.
- Local commit/push: commit `1fb7b9ece`, pushed to `origin/main`.

## 2026-09-08 Upstream backlog reconciliation through `bee45b58a`

- Reconciled the remaining upstream commits after the previous security review. The local history already contains the compatible portions of `057f71c23` (privileged log metadata isolation), `219c9e063` (revalidated public/auth-session responses), `73afad588` (Hailuo media usage), `b7017c251` (system-task no-op writes), `27ff6a876` (legacy token-key migration), and `6eb6f35ed` (PostgreSQL JSON values/scanning).
- These items are therefore recorded as integrated/already present rather than cherry-picked again. Existing local implementations also retain the required billing saturation checks, request-audit visibility rules, plugin-center controls, and Sora/audio pricing behavior.
- The remaining upstream items are explicitly deferred: full authentication/security migration (`6f2333990`, `0973dc2b8`, `a8729b5c3`, `3e84ec0ab`, `45c3fbe8a`, `d8cb17744`), full task polling/adaptor migration (`9df450fe5`), removal of the custom plugin switch (`210734bb7`), model/vendor/pricing rewrite (`0c76e4dae`), temporary count-token disable (`3a9f41ee8`), and OpenAI capability rewrite (`49ec46966`). Each overlaps active local behavior and requires a dedicated compatibility round.
- No source change was required in this reconciliation batch. Local functionality deliberately preserved: Sora per-request billing, `audio_generation` surcharge, group/customer pricing, wallet/payment display, mail templates, plugin-center administration, and default/classic frontend customizations.
- Validation: source/history review and `git diff --check` only; no local compilation, tests, frontend build, Docker build, or image publication, per source-only workflow. GitHub Actions remains the integration check.
- Local commit/push: pending on `main`.

## 2026-09-07 (first-round polling audit)

- Reviewed upstream `9df450fe5` against the plugin task subsystem.
- Already present locally: persisted task query contexts, response status classification, bounded consecutive poll failures, CAS-safe failure updates, plugin state persistence limits, and task refund/settlement integration. No upstream polling code was copied.
- Preserved: local Sora/audio billing, plugin registry, task artifacts, and provider-specific polling adapters.
- Validation: source comparison and `git diff --check`; full Go tests unavailable because Go is not installed locally.

## 2026-09-07 (first-round database audit)

- Reviewed upstream `1751f43ee`, `6eb6f35ed`, `69a41eead`, `2b6f1dfef`, and `27ff6a876` against the current database layer.
- Already present locally: SQLite WAL, pragma busy timeout, immediate transaction locking, JSON `[]byte`/`string` scanning, `prefill_groups` constraint migration, and Token Key uniqueness migration. These were retained because the local implementations include existing cross-database and project-specific safeguards.
- No upstream database code was copied in this audit. PostgreSQL pooler handling and migration behavior remain under targeted verification before the next batch.
- Validation: source comparison and `git diff --check`; real PostgreSQL/MySQL runtime tests remain unavailable in this environment.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-07 (OpenAI model generation compatibility)

- Integrated the safe portion of upstream `49ec46966`: OpenAI GPT generation detection now recognizes `gpt-5` and later major generations, including `gpt-6-astra`, for the existing max-completion-token, sampling-parameter and developer-role compatibility path.
- Preserved: reasoning suffix parsing, channel-specific conversion, Sora/audio pricing, plugin flows and billing.
- Deferred: upstream's larger capability matrix and extensive tests require model-by-model validation against our custom conversion behavior.
- Validation: `git diff --check`; Go tests unavailable because the local Go toolchain is not installed.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-07 (Ali image response format)

- Integrated upstream `0bee5d441`: Ali image responses now read `response_format` from the validated image request stored in `RelayInfo`, so `url` and `b64_json` are honored consistently.
- Preserved: image quantity, Sora/audio pricing, plugin task flows, payment behavior, and all quota settlement paths.
- Already present: upstream response-header timeout, transport safeguards, and the broader plugin task lifecycle changes were compared and retained in their local implementations.
- Validation: `git diff --check`; Go tests unavailable because the local Go toolchain is not installed.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-07 (wallet fee display adjustment)

- Local request: remove the inline fee preview beside the custom amount and show the fee-inclusive amount in the confirmation dialog.
- Changed frontend display only: confirmation `You Pay` now shows base amount plus the displayed fee; no backend order, credit, or billing behavior changed.
- Validation: `git diff --check`; frontend build unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-07 (Waffo Pancake unit price setting)

- Added the existing `WaffoPancakeUnitPrice` option to the Waffo Pancake admin section; `1.05` makes a `$10` recharge quote `$10.50`.
- Preserved store/product binding, checkout callbacks, settlement and quota credit behavior.
- Validation: `git diff --check`; frontend build unavailable locally.
- Commit/push: source commit `724a998a5` (`feat(pricing): add DeepSeek peak off-peak card ranges`); push pending.

## 2026-09-07

- Third-round migration branch: `codex/migrate-upstream-structural-v3`.
- Telegram migration dependency map: `external_identity_claim`, authorization-code/PKCE flow, session-bound verification, OAuth registry/provider, system Telegram settings, and route/frontend callback changes. Legacy `telegram_id` bindings must remain readable during migration.

- Upstream review: `d8cb17744`, `3f8a50cf8`, `6f2333990`, `0973dc2b8`, `a8729b5c3`, `45c3fbe8` and related commits through `upstream/main` `0c76e4dae`.
- Planned three-round sync:
  - Round 1: database compatibility, request stability, provider/model capability fixes, and billing safety.
  - Round 2: access-token lifecycle, security verification, and independent audit records.
  - Round 3: model/provider/pricing structural refactors and Telegram OAuth updates.
- Current status: audit completed; existing administrator operation audit and privacy projection are retained. The upstream independent audit model and access-token lifecycle are not yet integrated because they depend on newer upstream type/signature changes and must be ported incrementally.
- Preserved: OmniRouters plugin system, wallet/payment display, Sora/audio billing, expression/group pricing, mail settings, and default frontend customizations.
- Validation: upstream diff/stat review only; implementation and tests pending.
- Local commit/push: pending.

## 2026-09-07 Telegram provider repair (structural-v3)

- Scope: audited actual branch HEAD `2db85323e` against upstream `3e84ec0ab` (not the earlier assumed `86426f7a6`). Earlier Telegram progress entries describe scaffolding, not a completed OAuth migration.
- Integrated at source level: actual ExchangeToken/GetUserInfo implementations, cached JWKS client, issuer/audience/signature/expiry verification, positive uint64 Telegram IDs without float conversion, current redirect/client matching, HTTP(S)-only callback validation, bounded token responses, and server-only OAuthToken.ClientID.
- Dependencies: copied upstream versions and exact go.sum checksums for go-oidc v3.21.0, oauth2 v0.36.0 and indirect go-jose v4.1.4. No local dependency resolution/build was run; module graph remains subject to CI verification.
- Identity lookup: replaced placeholders with existing Telegram occupancy lookup and a GORM lookup that propagates database errors. Did not reuse FillUserByTelegramId because it discards non-record-not-found errors.
- Safety: removed automatic telegram_oauth registration and the incomplete /oauth/telegram/start route/handler. Provider remains disabled and unregistered until single-use flows, session-bound login/binding callbacks and registry conflict handling are ported. Legacy widget routes and telegram_id data remain unchanged.
- Deferred (NOT integrated by this repair): full callback/session lifecycle, external-identity-claim lifecycle and migration audit, model/vendor/pricing restructuring. This is not completion of round 3 or upstream parity.
- Preserved: Sora/audio_generation charges, customer/group/expression pricing, payment/mail/plugin behavior, main branch and unrelated untracked files.
- Validation: added Telegram regression test source for numeric IDs, invalid callback URLs, configuration changes, token endpoint PKCE/Basic auth, private ClientID, disabled registration and real RSA/JWKS issuer/audience/expiry/signature failures. Local checks are source review and git diff --check only; no local compilation or tests.
- CI: added migration-branch-only Structural migration source checks (go test ./oauth -run Telegram); no image publication and no latest tag changes. Existing main GHCR workflow unchanged.
- Local commit/push: repair `4d9d566594248702137ab0c20d4d956afd658229` pushed successfully to origin/codex/migrate-upstream-structural-v3; main unchanged.
- Remote validation: GitHub Actions run [34127883521](https://github.com/1412212638/OmniRouters/actions/runs/34127883521) completed successfully for that exact commit, including `go test -mod=readonly ./oauth -run Telegram -count=1`. This validates the OAuth package/dependency compilation and targeted regressions, NOT the full application image, live Telegram login, or real multi-database migrations.
- Status-record commit: documentation-only follow-up, to be pushed to the same migration branch with CI skipped; no source changes after the passing run.

## 2026-09-07 Structural-v3: one-time authorization storage

- Upstream source: `3e84ec0ab:model/auth_flow.go`. Integrated the independent AuthFlow storage/creation/lookup/transactional consumption/external assertion replay protection/cleanup APIs. Normal and fast schema migration both include AuthFlow.
- Preserved upstream implementation: 32-byte random tokens with HMAC-only storage, purpose/provider/intent/user/session match predicates, expiry checks, first-write atomic consumption and action rollback. Optional match fields retain upstream semantics: future callbacks MUST supply and validate authoritative identity fields; this table alone does not validate a session.
- Explicitly deferred: AuthSessionIdentity/Authorization and ValidateAuthSessionWithTx, which require User.AuthVersion, UserSession and versioned session lifecycle absent locally. No placeholder session validator was added. Cleanup API is present but scheduling is deferred until flows are activated.
- Security boundary: provider remains unregistered/disabled; no OAuth start/callback routes enabled. Legacy Telegram, other login mechanisms, identity-claim tables, billing/payment/mail/plugin code unchanged. This is the storage prerequisite, NOT complete session binding or completion of round 3.
- Regression source: SQLite/MySQL/PostgreSQL schema idempotence, identity-field mismatch, replay/expiry, action rollback (including data rollback), concurrent single winner and signed assertion deduplication. Tests use dedicated CI databases; SQLite concurrency uses a single connection, so multi-connection SQLite lock contention remains outside this test.
- Validation: local source review and git diff --check only, no local compilation/tests/builds. Added isolated MySQL 8/PostgreSQL 16 services to migration-branch Actions for these tests; older supported DB versions still require separate verification.
- Local commit/push: pending on codex/migrate-upstream-structural-v3; main not changed. Remote result to be recorded after push.
- First push: `be82fa8a3`, run `34128852251`. Telegram checks passed; model tests failed at compilation due to pre-existing missing AuthVersion, UpdateUserAccessToken and useUserCacheMiniRedis referenced by unrelated tests. No database contract executed in that run.
- Follow-up: moved new tests to model/authflowtest, importing the actual production model package so the three-database contracts can run independently. No old test deleted/disabled and no placeholder production APIs introduced. Full model test-suite compilation remains a known migration gap, NOT fixed by this isolation.
- Source-review correction after `64640fa2b`: corrected three overqualified GORM references introduced while moving the test package. Production behavior unchanged; validation remains remote CI plus local diff review.
- Final source push: `ab8179816ee27196f39058fa33b7e0a84f0a309f` on origin/codex/migrate-upstream-structural-v3. [Actions run 34129267334](https://github.com/1412212638/OmniRouters/actions/runs/34129267334) completed successfully: Telegram regression checks and independent AuthFlow contracts with SQLite, MySQL 8 and PostgreSQL 16. Supersedes the failed intermediate runs above. No local compilation was performed.
- Completion boundary: one-time storage prerequisite completed; full model suite, authoritative session/version lifecycle, Telegram callback/binding and frontend activation remain outstanding. Documentation-only status follow-up will use [skip ci]; main remains unchanged.

## 2026-09-07 Structural-v3: authoritative session backend

- Upstream reference: `3e84ec0ab:model/user_session.go` and session identity/validation portion of `model/auth_flow.go`. Ported the complete session model with DB lookup, active-session listing/counts, revoke/refresh CAS, Redis deny fences and bounded cache lifetime, auth-version advancement and cleanup APIs. Added upstream retention defaults and TTL helper dependency.
- Added User.AuthVersion (default 1, private JSON field), UserSession to normal/fast migration, AuthSessionIdentity/Authorization and real ValidateAuthSessionWithTx. Validation rereads and locks the user/session inside the caller transaction rather than trusting cookie state.
- Deliberate local protection: AuthVersion is create-only in GORM User writes so existing stale Save/Updates cannot decrease it. Future auth-version mutation must use an explicit dedicated column update and integrate cache fencing; upstream credential-mutation/cache-version logic is NOT ported in this step.
- Regression source in model/authflowtest: DB schema repeatability; owner mismatch, revoke and cached denial; binding-flow rollback when session revoked; refresh invalid token/grace/reuse; user/session version mismatch, expiry and stale User.Save protection. Three-database harness now sets the main DB dialect so MySQL/PostgreSQL exercise FOR UPDATE. Redis 7 service exercises both cached and uncached paths.
- Preserved/not activated: existing cookie login/logout, password/2FA changes, API keys, Telegram widget, frontend, custom pricing/mail/payments/plugins. No new session issuance/refresh/revoke HTTP routes or scheduled cleanup; Telegram provider remains unregistered/disabled. These backend APIs do not make existing cookie sessions revocable automatically.
- Still required before activation: issuance limits/configuration, auth-version increments and cache fences across credential mutations, JWT/refresh lifecycle and cookie compatibility, middleware enforcement, session-bound Telegram callbacks and identity claim lifecycle. Existing full-model-test missing helpers remain separate work.
- Validation: source comparison and git diff --check only locally; no local compilation/build/tests. Migration-branch Actions expanded to test session contracts with SQLite/MySQL 8/PostgreSQL 16 and Redis 7. Full image build and old database version upgrades are not covered.
- Local commit/push: pending on codex/migrate-upstream-structural-v3; main unchanged. Remote CI outcome will be appended after push.
- Source commit `61c5d39a8ae7beb16fb64a5dc031f7e4149a093f` pushed to origin/codex/migrate-upstream-structural-v3. [Actions run 34130741264](https://github.com/1412212638/OmniRouters/actions/runs/34130741264) passed both Telegram and auth-flow jobs, including the three-database session tests with Redis enabled/disabled. This is targeted backend validation, not activation or a full image acceptance test.
- Status-only log follow-up uses [skip ci]. Next implementation boundary: authoritative login/session issuance, logout/revocation, credential-change auth-version/cache fencing, then middleware/callback integration. No claim that these paths were completed here.

## 2026-09-07 Structural-v3: isolated authentication token layer

- Upstream references: `3e84ec0ab:service/auth_token.go` and the normalized verification binding portion of `service/security_verification.go`. Added short-lived HS256 dashboard access tokens, strict issuer/audience/algorithm/expiry/issued-at/use validation, server-derived operation context hashes, and security-proof identity/scope/context binding. The token layer is not wired into existing middleware or login routes.
- Preserved: existing opaque access-token/PAT authentication, cookie login/logout, Telegram legacy routes, session model, Sora/audio billing, pricing, mail, plugin and frontend behavior. No production route behavior changes.
- Regression source: access-token round trip, security-proof purpose isolation, tamper rejection, internal JWT classification and expiry rejection. Database-backed proof issuance requires the existing application DB and remains covered by the remote target suite only after auth-session service integration.
- Deferred: service auth-session issuance/refresh adapter, JWT middleware enforcement, login/logout controller swap, auth-version mutation hooks for password/2FA/passkey changes, full security verification service, and Telegram callback activation. These are deliberately separate because the current application still uses the legacy cookie session contract.
- Validation: source review and `git diff --check` only locally; no local compilation/build/tests. This source-only step is not a deployable authentication migration by itself.
- Local commit/push: pending on codex/migrate-upstream-structural-v3; main unchanged. Remote result to be recorded after push.
- Auth-version/cache prerequisite source commit is being prepared: `model/user_auth_cache.go` adds monotonic Redis pending/committed fences and transactional version bump helpers; `UserBase` now carries the private auth version, and normal/fast migrations initialize missing versions to 1. This is required before issuing sessions from existing login paths.
- Source commit `333ea234f3033a897e1d559aa172944ea5374e6c` pushed to origin/codex/migrate-upstream-structural-v3. [Actions run 34132002060](https://github.com/1412212638/OmniRouters/actions/runs/34132002060) completed successfully; targeted Telegram/session checks and the new service token source checks passed. No local compilation/build/tests were run.
- Completion boundary: token validation is integrated as an isolated service layer only. Existing cookie/PAT middleware and login routes remain unchanged; access-token issuance, refresh endpoint, security-proof consumption, auth-version mutation hooks and Telegram callback activation remain the next integration work. main remains unchanged.
-

## 2026-09-07 Structural-v3: login session issuance

- Added the upstream session issuance service: active/issuance limits, server-side refresh-secret hashes, UUID session IDs, Access JWT bundles and HttpOnly refresh cookies.
- Integrated the existing shared `setupLogin` so successful password, 2FA, OAuth, Telegram legacy and Passkey logins issue the new bundle while retaining the legacy Gin session and response user data.
- Preserved PAT/API-key authentication, existing logout behavior and all OmniRouters billing/payment/mail/plugin/frontend behavior. Unified Telegram provider remains disabled.
- Deliberately deferred refresh rotation endpoint, JWT middleware switch, logout revocation, session management routes, auth-version mutation hooks and Telegram callback integration.
- Validation: source review and `git diff --check` only; no local build or tests. GitHub Actions is required to catch remaining package/signature issues.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; `main` unchanged.

## 2026-09-07 Structural-v3: refresh/logout controller layer

- Added the upstream refresh/logout/session-management controller and origin guard. Refresh reads only the HttpOnly cookie, validates optional `X-Auth-Session`, rotates refresh secrets, and clears invalid cookies; logout revokes the matching server session before clearing cookies. Added session listing/revoke routes and explicit no-store responses.
- Added `POST /api/user/auth/refresh` and `/auth/logout`; existing legacy `GET /api/user/logout` remains untouched for compatibility. New routes are origin-guarded only when secure cookie mode is enabled and do not affect relay/PAT routes.
- Source correction: local user response shape lacks the upstream `buildSelfUserData` helper, so refresh returns the existing loaded user object rather than introducing unrelated response restructuring.
- Preserved billing/payment/mail/plugin/frontend behavior and disabled Telegram unified provider. No Telegram callback activation or main merge.
- Validation: source review and `git diff --check` only; no local compilation/build/tests. Remote CI is required for package integration.
- Local commit/push: pending on `codex/migrate-upstream-structural-v3`; main unchanged.
- CI result: initial refresh/logout commit `5414d0844` failed because the auth cache port missed local `UserBase.Role` and schema-version definitions. Repair `3db33dac9` still exposed duplicate declarations caused by the corrective patch; cleanup `9e654d44b` removed only those duplicates. [Actions run 34138830581](https://github.com/1412212638/OmniRouters/actions/runs/34138830581) passed after the cleanup. Remote branch is at `9e654d44b46b052a973f84254914880148f60712`; main unchanged. No local compile/build/test was run.

## 2026-09-06 (Pancake USD quote display)

- Local bug: Pancake returns USD quotes but the shared wallet formatter divided them by the configured exchange rate again, displaying a USD 10 quote as approximately USD 1.39.
- Added provider-aware quote formatting for wallet quoted amounts and confirmation amounts/discounts/display fees. Pancake uses its checkout currency USD directly with two decimals; other providers retain existing formatting. Preset estimates retain their existing base-currency formatting.
- Preserved: quote APIs, order creation, payment totals, credits, callbacks and all backend billing. Combined with pending display-only fee changes, no fee is added to the quoted total.
- Validation: targeted Node formatter regression checks and git diff --check; full frontend build/browser verification unavailable locally (dependencies absent).
- Commit/push: integrated in `d6dc48aaa`, pushed to `origin/main` on 2026-09-06. This status update follows in a documentation-only commit.

## 2026-09-06 (per-payment-method display fees)

- Local request: configure wallet display fees independently for payment methods without changing checkout charges or credited quota.
- Added an optional 0-100 percent field to the payment-method editor and a fee column; stored as a string ratio in existing PayMethods JSON, preserving the backend map-of-strings contract. Applies to the configurable Epay, Stripe and Waffo Pancake entries, not separate Creem product or legacy Waffo editors.
- Wallet payment buttons and confirmation resolve the method rate before the legacy global fallback. Explicit zero disables the display; omitted values retain the global fallback. Invalid rates are suppressed on display. Payment totals now show the backend quote without adding the informational fee.
- Preserved: all backend payment handlers, callbacks, discounts, order amounts, credited quota, and corporate transfer behavior. No database migration.
- Validation: diff whitespace check, JSON parsing and targeted Node checks of rate normalization; full frontend typecheck and browser checks unavailable because local frontend dependencies are absent.
- Commit/push: integrated in `d6dc48aaa`, pushed to `origin/main` on 2026-09-06. This status update follows in a documentation-only commit.

## 2026-09-06

- Local change: enable the default quota warning threshold consistently.
- Changed `common.QuotaRemindThreshold` from `1000` to `500000`, matching the default frontend user setting; the existing notification type and per-user overrides remain unchanged.
- Preserved: pre-consume, settlement, refund, and insufficient-quota response behavior were not modified.
- Validation: source diff review and `git diff --check`; full Go/frontend test suites were not run because the local Go/Bun toolchains are unavailable.
- Local commit/push: implemented in commits `9da5fc10d`, `b030d2065`, `49a7960d6`, `989cf467a`, `c7252725d`, `442c80721`, `bb508aed0`, `3b67f3e83`; current `origin/main` is `156fc65b2`.
- Final current-upstream review: `upstream/main` remains `0c76e4dae`. No new independent third-round patch is available beyond the already reviewed structural migrations. The model/vendor/pricing rewrite and Telegram unified OAuth remain deferred pending a dedicated compatibility branch or staged port.
- Second-round status: token lifecycle and existing account-security success events are integrated; upstream's full session-bound verification and audit schema/UI suite is not claimed as fully equivalent.
- Validation: `git diff --check`; Go/Bun toolchains unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added a separate Telegram OAuth start endpoint that stores PKCE flow data in the session and returns an authorization URL; legacy Telegram routes and generic OAuth state remain unchanged.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: completed the OAuth registry interface scaffold for Telegram while keeping the provider disabled until callback/session integration is complete.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: registered a disabled-by-default `telegram_oauth` provider adapter behind the existing registry; it cannot authenticate or replace the legacy Telegram route until session/callback integration is complete.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added Telegram ID Token verification through OIDC JWKS with issuer/client/signature/expiry validation delegated to the verifier; only validated identity claims are returned.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added bounded Telegram authorization-code exchange with PKCE verifier/config matching and ID-token presence checks; signature verification and route integration remain pending.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added isolated Telegram OAuth PKCE flow generation and authorization URL construction; provider registration, token exchange, ID-token verification, and route switching remain intentionally deferred.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added isolated Telegram OAuth client configuration with explicit readiness checks; legacy bot configuration and login flow remain unchanged.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added idempotent legacy Telegram binding backfill into external identity claims after schema migration; duplicate ownership fails rather than being silently reassigned.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 3 progress: added the isolated external-identity ownership table and atomic claim helper as the first Telegram OAuth migration layer; legacy `telegram_id` login remains unchanged and no OAuth flow was replaced.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: successful email binding now emits a sanitized security audit event; email address and verification code are excluded.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: successful 2FA enable and backup-code regeneration now emit sanitized security audit events; secrets remain excluded.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: added success audit events for WeChat binding and administrator-triggered OAuth unbinding.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: successful custom OAuth unbind and Telegram bind operations now emit security audit events without storing provider credentials or Telegram secrets.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: successful self-service password changes now emit a security audit event; password values are never included.
- Validation: `git diff --check`; Go toolchain unavailable locally.
- Local commit/push: pending.
- Round 2 progress: successful account deletion and 2FA disable operations now emit sanitized security audit events.
- Validation: `git diff --check`; full Go tests unavailable locally.
- Local commit/push: pending.
- Round 3 assessment: `0c76e4dae` is a broad model/vendor/pricing and frontend structure rewrite; it is not safe to cherry-pick over OmniRouters' custom pricing, plugin, wallet, and default-frontend code. Telegram OAuth and account-security changes remain separately scoped for later compatibility review.
- Round 2 progress: successful personal access-token generation/rotation now records a sanitized security event alongside revoke and request events.
- Validation: `git diff --check`; full Go tests unavailable locally.
- Local commit/push: pending.
- Round 2 progress: authenticated bearer-token requests now create sanitized audit entries containing only token fingerprint, route, status, IP, and request ID.
- Validation: `git diff --check`; full Go tests unavailable locally.
- Local commit/push: pending.
- Round 2 progress: added admin/self audit query endpoints over the isolated audit table. No usage-log endpoint was changed.
- Validation: `git diff --check`; full Go tests unavailable locally.
- Local commit/push: pending.

- Round 2 progress: added access-token creation timestamp tracking and a user-scoped token revoke endpoint.
- Validation: `git diff --check`; full Go tests unavailable in the local environment.
- Local commits/push: `c25d3b484` and `d3637953c`, both pushed to `origin/main`.
- Round 2 progress: added isolated `AuditLog` storage with token fingerprints only, automatic migration registration, and revoke-event recording. Existing usage-log audit fields remain unchanged.
- Validation: `git diff --check`; Go tests unavailable locally.
- Local commit/push: pending.

## 2026-09-05 (notification timeline alignment)

- Local reason: align the timeline with the date column in the supplied reference.
- Changed: `web/default/src/components/notification-popover.tsx` places the dashed connector behind centered date badges; undated entries use a dot on the same axis. Removed duplicate title-side dots and the content border, and corrected the rich-content title wrapper to a div.
- Preserved: announcement content, expansion controls, read state, and backend contracts.
- Validation: `git diff --check`; no browser visual verification or frontend build performed locally.
- Local commit and push status: pending.

## 2026-09-05 (announcement backend length correction)

- Local reason: saving announcements still failed because the earlier inspection missed the backend 500-character check.
- Changed: `setting/console_setting/validation.go` now accepts up to 5000 UTF-16 code units, matching the default frontend, and reports the correct limit. Added boundary regression tests in `announcement_validation_test.go` for ASCII, Chinese, and supplementary Unicode characters.
- Preserved: announcement count, date/type validation, extra-field limits, storage format, and all billing behavior.
- Validation: `git diff --check` passed; Go and gofmt are unavailable locally, so the regression tests could not be executed here.
- Local commit and push status: pending.

## 2026-09-05 (announcement content length)

- Local reason: the previous 500-character announcement limit was too restrictive for Markdown content, image URLs, and detailed notices.
- Changed: raised the default frontend announcement content limit to 5000 characters and updated the form guidance in all maintained frontend locales. The backend 500-character limit was mistakenly overlooked in this change; corrected in the follow-up entry above.
- Validation: all maintained locale files pass `JSON.parse`, and `git diff --check` passes; frontend build/type validation was not run because Bun is unavailable locally.
- Local commit and push status: pending.

## 2026-09-05 (notification timeline default state)

- Local reason: correct the notification timeline interaction after visual review.
- Changed: notifications and announcements now start expanded; the unrelated external-link icon was removed from the expand/collapse control. Existing content, read state, and data contracts remain unchanged.
- Validation: pending; frontend build/type validation may be unavailable locally if Bun is not installed.
- Local commit and push status: pending.

## 2026-09-05 (notification timeline display)

- Local reason: align the notification popover with the dashboard announcement timeline presentation requested by the user.
- Changed: `web/default/src/components/notification-popover.tsx` now uses date labels, timeline nodes, dashed connectors, title/body previews, and expand/collapse controls for notices and announcements. Existing notification tabs, read-state inputs, rich-content rendering, and data contracts are preserved.
- Validation: pending; frontend build/type validation may be unavailable locally if Bun is not installed.
- Local commit and push status: pending.

## 2026-09-05 (announcement timeline display)

- Local reason: update the dashboard announcement presentation to a compact product-update timeline based on the requested reference layout.
- Changed: `web/default/src/features/dashboard/components/overview/announcements-panel.tsx` now displays date labels, dashed timeline nodes, announcement titles/body previews, and a detail affordance; the existing announcement data shape, detail dialog, settings editor, and click behavior are preserved.
- Validation: `git diff --check`; frontend build/type validation was not run because the local Bun toolchain is unavailable.
- Local commit and push status: pending.

## 2026-09-04 (remaining upstream audit closeout)

- Audit scope: upstream history through `32c261923a9786c64d2af087327ef057e7bde7e3`, with emphasis on `0ed497f06`, `bbd97446c`, `057f71c23`, `9f506dd7f`, `219c9e063`, `aece11d2f`, and `73afad588`.
- Integrated or already present: hosted-tool conversion and billing integrity are covered by the local conversion/usage commits (`b250536ca`, `0f884cfa9`, `eb85ad878` and existing relaykit changes); log privacy and projection are covered by `eb85ad878`; task lock and quota-stat fixes are already present; MiniMax-H3 and H3 media usage were integrated in `e2d2cf65f`; public-content ETag behavior and plugin no-channel diagnostics were integrated in `5b9c39048`.
- Intentionally skipped: upstream anonymous session-hint cookies and route-session revalidation do not map to this branch's local auth architecture, which uses the existing localStorage-based frontend auth flow and does not expose the upstream refresh-session helpers. Importing the hint alone would be inert and misleading.
- Preserved: all OmniRouters Sora/audio pricing, dynamic/group pricing, task plugin polling and billing, mail/wallet/payment features, model marketplace, and log visibility rules.
- Validation: `node --check plugins/tasks/hailuo/plugin.js`, `git diff --check`, static symbol checks, and staged-file review pass. Go/gofmt/Bun are unavailable locally; GitHub Actions must provide backend/frontend build and test verification.
- Local commit and push status: pending.

## 2026-09-04 (MiniMax-H3 task plugin follow-up)

- Upstream source reviewed: `aece11d2f` and `73afad588`.
- Integrated: the Hailuo task plugin now supports `MiniMax-H3`, including multimodal content validation, frame/reference media limits, 768P/2K resolution, 4-15 second duration, ratio handling, `/v2/video_generation` submission and polling, H3 result/error envelopes, public CDN artifacts, and resolution-based usage metadata. Input media accounting from `73afad588` was included.
- Preserved: the local task-plugin polling context, normalized actions, bounded failure handling, task identity mapping, and OmniRouters Sora/Suno/plugin billing paths were retained; upstream host/adaptor hunks were not allowed to replace those newer local implementations.
- Intentionally skipped: the upstream anonymous session-hint optimization because this branch uses the existing local authentication architecture without the upstream refresh-session flow; importing only that cookie would not be meaningful. Broad protocol-conversion and unrelated upstream changes remain separate audit items.
- Validation: `node --check plugins/tasks/hailuo/plugin.js` and `git diff --check` pass. Go/gofmt/Bun are unavailable locally; production build and backend tests remain for GitHub Actions.
- Local commit and push status: pending.

## 2026-09-04 (upstream plugin error, ETag, and release version fixes)

- Upstream source reviewed: `32c261923a9786c64d2af087327ef057e7bde7e3`, `8f5ab8e4048a90d88b20ae1e6d5228b04233d3b8`, and `36dbbf0f77e710455e745048f4a32e8120ad3fd2`.
- Integrated: plugin-claimed models now return a localized 503 message naming the claiming plugin when no enabled channel is available; public Notice/About/legal/home content endpoints now use stable weak ETags with RFC weak matching while preserving the existing `{success,message,data}` response envelope; Release workflow version resolution now prefers the triggering tag and only falls back to version tags for manual runs.
- Deliberately adapted: the upstream ETag implementation was made compatible with the current local JSON wrapper and Go toolchain; only the version-resolution portion of the CI commit was copied, preserving OmniRouters' existing default and classic frontend release builds and action pins.
- Already present: plugin routing, plugin channel binding, local billing/plugin behavior, and the existing public content endpoints were retained rather than replaced.
- Deferred/skipped: unrelated upstream CI action upgrades, frontend build restructuring, compliance-message changes, and broad upstream refactors were not included.
- Preserved: local Sora/audio billing, dynamic/group pricing, mail settings/templates, wallet/payment behavior, model marketplace, task plugins, and all other OmniRouters customizations.
- Validation: `git diff --check` passes; Go/gofmt are unavailable locally, so Go tests and the production build remain for GitHub Actions; workflow structure and changed references were inspected manually. Untracked local helper/report files were excluded.
- Local commit and push status: pending.

## 2026-09-03 (plugin polling compatibility complete)

- Upstream source reviewed: `9df450fe54e1a874a5339b7c38a61014217f02c3`.
- Integrated: `9df450fe54e1a874a5339b7c38a61014217f02c3` plugin polling contract, including persisted state, real query contexts, batch task contexts, HTTP response metadata, `UNKNOWN` status handling, bounded consecutive poll failures, CAS-protected terminal transitions, and refund reconciliation.
- Follow-up hardening: restored the upstream canonical task-action vocabulary through `constant.NormalizeTaskAction` while retaining legacy native action values, counted successful batch responses that omit a requested task as one unresolved poll failure, and kept the legacy adapter bridge from emitting a literal `<nil>` task ID.
- Integrated: the ten built-in task plugins were updated for the new context and explicit unknown-state behavior; Jimeng persists `req_key`, Suno batch polling receives task contexts, and Google/Vertex preserve missing-`done` in-progress semantics.
- Already present and retained: PostgreSQL JSON string writes, string/byte JSON scanning compatibility, refund-pending markers, atomic refund claims, and local task billing protections were kept as the surrounding implementation rather than overwritten by upstream variants.
- Intentionally skipped: upstream-only broad refactors and unrelated authentication, ticket, frontend, and CI changes from the upstream branch are outside this sync boundary.
- Preserved: local Sora per-call billing, fixed `audio_generation` surcharge, dynamic/group pricing, plugin billing, pre-consume/settlement/refunds, quota-saturation auditing, Suno batch polling, and all native task adaptors.
- Validation: `git diff --check` passes; all embedded task plugin files pass `node --check`; canonical action and batch omission regression coverage was added. Go, `gofmt`, and Bun are unavailable in this local environment, so Go tests and the production build must be verified by GitHub Actions. Existing local test history includes the SQLite fixture limitation (`tickets` table is not created) in `go test ./service`.
- Local commit and push status: integrated in `f5735642d` and pushed to `origin/main`; the log-only status correction follows in the next commit.

## 2026-09-03 (database compatibility follow-up)

- Upstream source reviewed: `1751f43ee`, `66031a09d`, `6eb6f35ed`, with current upstream `main` at `9df450fe54e1a874a5339b7c38a61014217f02c3`.
- Integrated: SQLite WAL/busy-timeout/`_txlock=immediate` behavior was already present; PostgreSQL GORM prepared statements are disabled for transaction-pooling proxies; JSON column Valuers return strings for PostgreSQL simple protocol; JSON Scanners accept both `[]byte` and `string` while preserving NULL/empty semantics; PostgreSQL prepared-statement SQLSTATE errors now include an actionable diagnostic.
- Already present: shared JSON marshal/unmarshal wrappers, `StringList`, `SubscriptionGroupList`, and existing task JSON fields already use the required cross-database patterns.
- Deferred: `9df450fe5` task/plugin polling contract changes, legacy Token Key migration, and `prefill_groups` uniqueness migration remain separate batches because they touch polling behavior, authentication data, or schema migration semantics.
- Preserved: local Sora per-call billing, fixed `audio_generation` surcharge, dynamic/group pricing, plugin billing, refunds, quota-saturation auditing, usage logs, mail settings, and other OmniRouters customizations.
- Validation: `gofmt` and `git diff --check` are required for this batch. Targeted model tests remain blocked by pre-existing test compilation errors (`useUserCacheMiniRedis`, `AuthVersion`, and `UpdateUserAccessToken` symbols); production build result is recorded with the commit.
- Local commit and push status: pending.

## 2026-09-03 (upstream log privacy and billing follow-up)

- Upstream sources reviewed: `057f71c23` and `bbd97446c`, plus dependencies from the already integrated `0ed497f06`.
- Integrated scoped log metadata with user/admin/root visibility, conversion diagnostics, hosted-tool task metadata, and related usage-log UI/test updates. Preserved local fixed-quota/Sora/audio_generation billing fields while adapting writers to `LogOther`.
- Integrated follow-up task billing settlement behavior, including tiered task usage facts and per-call billing semantics; added the required compatible snapshot/relay metadata fields.
- Deliberately did not restore the upstream deletion of the legacy log cleanup handler and did not modify local billing formulas or refund ownership. The Hailuo/MiniMax-H3 plugin batch and database/stability batch remain separate planned stages.
- Preserved: local Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, task plugins, refunds, quota saturation auditing, and usage-log quota statistics. Reapplied the local `type=0` all-types sentinel and separate RPM/TPM scan after upstream merge.
- Validation: production Go build, `go test ./service ./relay -run '^$' -count=1`, focused task-settlement tests, `go test ./pkg/billingexpr ./relay/helper -count=1`, and `git diff --check` passed. The full `service` suite also exercises unrelated existing failures: missing `tickets` table in the test database and pre-existing task test fixture expectations; these are not part of this sync.
- Local commit and push status: pending commit and push.

## 2026-09-02 (billing settlement, phase C review)

- Upstream source reviewed: `0ed497f06`, billing and settlement-related portions.
- Result: no additional code was integrated in this phase. The current code already has `BillingSession` pre-consume/settle/refund orchestration, tiered-expression actual-usage settlement, quota saturation protection, and local Sora per-call plus fixed `audio_generation` surcharge handling.
- Deliberately skipped upstream changes that would alter local semantics: removing group-model ratios, changing quota-notification links/templates, changing subscription-to-wallet fallback rules, and the broad task/plugin billing rewrite. These require a separate compatibility design and must not overwrite OmniRouters billing behavior.
- Validation: existing targeted billing, tiered settlement, task refund, and quota safety tests were reviewed; no source changes were made in this review-only phase.
- Local commit and push status: no new code commit; the review record is included in `9c1badd67`, which is pushed to `origin/main`.

## 2026-09-02 (reasoning core, phase D review)

- Upstream source reviewed: `0ed497f06`, reasoning normalization and model-suffix handling.
- Integrated the protocol-independent reasoning intent/rendering core, suffix parsing, conversion-state DTO, and focused upstream reasoning tests. Existing legacy `TrimEffortSuffix` behavior remains available for current converters.
- Deliberately did not integrate the host helper that depends on upstream-only `RelayInfo.ReasoningConversion` and `ConvOptions.PreserveEffortTail`; it requires the broader conversion-host refactor. Responses stream conversion, Claude/Gemini host conversion, and hosted tools remain separate follow-up stages.
- Preserved local Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and usage-log behavior.
- Validation: reasoning package tests, OpenAI Responses/OAI chat converter tests, targeted channel tests, production Go build, and `git diff --check` passed after excluding the host helper.
- Local commit: `771434efe` (`sync upstream reasoning core phase D`); remote `origin/main` now points to this commit. The push command reported a transient ref-lock race, but remote verification confirmed the commit is present.

## 2026-09-02 (OpenAI Responses to Chat conversion, phase E)

- Upstream source: `0ed497f06`, Responses-to-Chat request/response and streaming conversion improvements.
- Integrated reasoning-aware Responses request mapping, response reasoning/citation preservation, sparse stream event handling, annotation propagation, and the required Responses/Chat DTO fields.
- Deliberately deferred Responses-to-Claude/Gemini target conversion and Hosted Tools/toolconv. No billing, task plugin, Sora, or `audio_generation` behavior was changed.
- Validation: `relaykit/relayconvert/internal/oai_responses` tests, OpenAI Responses/channel tests, production Go build, and `git diff --check` passed.
- Local commit: `bafa5f80e` (`sync upstream Responses to Chat conversion`); remote verification confirms it is present on `origin/main` despite a transient `unexpected eof` reported after upload.

## 2026-09-02 (Responses to Claude conversion, phase F)

- Upstream source: `0ed497f06`, OpenAI Responses to Claude Messages conversion.
- Integrated direct Claude request conversion with portable reasoning state, Claude usage mapping, ordinary response conversion, streaming response state handling, citations, and the required host conversion metadata/DTO fields.
- Updated compatibility tests and the response golden fixture for preserved reasoning content. Hosted Tools/toolconv and Responses-to-Gemini remain separate follow-up work.
- Preserved local Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and usage-log behavior.
- Validation: `relaykit` conversion tests, relay metadata tests, targeted channel tests, production Go build, and `git diff --check` passed.
- Local commits: `0f884cfa9` (`sync upstream Responses to Claude conversion`) and `30a12c89f` (`fix include Claude conversion dependencies`); remote verification confirms both are present on `origin/main` despite transient TLS/ref-lock messages.

## 2026-09-02 (Responses to Gemini request conversion, phase G)

- Upstream source: `0ed497f06`, OpenAI Responses to Gemini request conversion.
- Integrated reasoning-aware thinking configuration, explicit zero-value preservation for `top_p` and `max_output_tokens`, function-call response IDs, and the required Gemini DTO compatibility field.
- Deliberately deferred Gemini grounding/hosted-tool response conversion and toolconv. No billing, task plugin, Sora, or `audio_generation` behavior was changed.
- Validation: Responses converter tests, Gemini/OpenAI targeted channel tests, production Go build, and `git diff --check` passed.
- Local commit: `9283bd5fa` (`sync upstream Responses to Gemini request conversion`); remote verification confirms it is present on `origin/main` despite transient TLS/ref-lock messages.

This file records the upstream `QuantumNous/new-api` commit that has been reviewed or integrated into this repository.

## 2026-09-02 (usage log quota statistic preservation)

- Local reason: usage-log header showed `$0` even though individual consume logs had non-zero charges.
- Changed `model/log.go`: scan RPM/TPM into a separate result structure so the second aggregate query cannot overwrite the quota returned by the first query.
- Preserved: all-type and consume-only filtering, recent RPM/TPM window, billing writes, and quota units.
- Validation: `git diff --check`; production build and package tests pending.
- Local commit and push status: pending validation.

## 2026-09-02 (usage log statistics type sentinel)

- Local reason: usage log header statistics were always zero when the frontend selected all log types.
- Changed `model/log.go`: `SumUsedQuota` now treats `type=0` as the all-types sentinel, matching the usage-log list API; consume-only filtering remains applied when `type=2` is explicitly requested.
- Preserved: quota, RPM, and TPM aggregation filters and all billing/log write behavior.
- Validation: `git diff --check` passed; model package tests could not compile because the existing test suite references unrelated missing helpers/fields (`useUserCacheMiniRedis`, `AuthVersion`, and `UpdateUserAccessToken`).
- Local commit and push status: pending validation.

## 2026-09-02 (Hosted Tools/toolconv follow-up)

- Upstream source: `0ed497f06`, hosted tool conversion and protocol DTO dependencies.
- Integrated the portable `relaykit` tool conversion package, conversion-loss diagnostics/policy, hosted-tool response artifact handling, web-search action normalization, Gemini grounding metadata compatibility, Claude server-tool fields, and Responses hosted-tool output fields.
- Updated the Responses-to-Gemini golden fixture to preserve function-call IDs in function calls and results.
- Deliberately did not alter the host routing/relay selection layer or local task-plugin system; this stage supplies and tests protocol conversion primitives only.
- Preserved local Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and usage-log behavior.
- Validation: `go test ./relayconvert/internal/toolconv -count=1` and all relayconvert packages except the stale golden snapshot passed; after updating the expected upstream ID behavior, the focused conversion suite and `git diff --check` are the remaining final checks.
- Local commit and push status: pending final validation and commit.

## 2026-09-02 (usage stream merging, phase B)

- Upstream source: `0ed497f06`, selectively integrated from the stream-usage portion.
- Integrated `relaykit/dto/usage_merge.go` and focused tests so partial OpenAI, Claude, and Gemini usage snapshots retain earlier non-zero fields; provider-native billing dialects are preserved when snapshots are merged.
- Updated OpenAI Chat final-frame handling, OpenAI Responses completion-event handling, and Gemini streaming metadata accumulation to merge cumulative usage instead of allowing a later sparse frame to erase token/cache/modality data.
- Deliberately deferred the same commit's hosted-tool conversion, reasoning/Responses protocol rewrites, broader Claude/Gemini conversion changes, and billing pre-consume/settlement changes. Existing Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and quota protections remain unchanged.
- Validation: `go test ./dto` in `relaykit`, targeted usage tests for Gemini/OpenAI/Claude, production Go build, and `git diff --check` passed.
- Local commit: `9e05339da` (`sync upstream stream usage merging phase B`), included in `9c1badd67`; pushed successfully to `origin/main` after switching the Git connection to OpenSSL.

## 2026-09-02 (reasoning core, phase D)

- Upstream source: `0ed497f06`, reasoning normalization and model suffix support.
- Integrated the protocol-independent reasoning intent/rendering core for Claude and Gemini, model suffix parsing, in-process reasoning state on OpenAI request DTOs, and compatibility for existing OpenAI suffix callers.
- Deliberately deferred the host helper until the surrounding host conversion state was available; it is now represented by the compatible `RelayInfo`/`convmeta` state additions in the Claude conversion phase. Full Hosted Tools/toolconv remains separate.
- Preserved local Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and usage-log behavior.
- Validation: all `relaykit` tests, targeted channel tests, production Go build, and `git diff --check` passed.
- Local commit: `771434efe` (`sync upstream reasoning core phase D`), pushed to `origin/main`.

## 2026-09-02 (usage normalization, phase A)

- Upstream source: `0ed497f06`, selectively integrated from the usage/billing portion only.
- Integrated provider-native usage canonicalization for OpenAI Chat/Responses, Claude Messages, and Gemini Chat in `relaykit/dto`; Gemini estimated usage now retains reasoning, cache, and modality details.
- Consolidated the service usage interpretation path onto `BillingUsage.CanonicalUsage()` and removed the duplicate conversion implementation.
- Deliberately did not integrate stream-wide usage merging, hosted-tool conversion, reasoning protocol rewrites, or any new pre-consume/settlement behavior. Existing Sora per-call pricing, fixed `audio_generation` surcharge, dynamic pricing, plugin billing, refunds, and quota protections remain authoritative.
- Validation: `go test ./dto` in the standalone `relaykit` module, targeted `service` tests, production Go build, and `git diff --check` passed.
- Local changes are prepared as phase A only; the remaining upstream commit stays split for later review.

## 2026-09-02 (system task no-op state update)

- Upstream source: `b7017c251` (`fix(model): do not treat no-op system task state writes as lock loss`).
- Integrated the lock confirmation fallback in `UpdateSystemTaskState`: when a database reports zero changed rows for an identical state payload, the task and unexpired lease are checked before returning `ErrSystemTaskLockLost`.
- Added a regression test for repeated identical state persistence and successful task completion.
- Preserved all local relay, billing, plugin, mail, branding, and usage-log audit behavior; no frontend or request path was changed.
- Validation: `gofmt`, `git diff --check`, and production Go build passed. The broader model test suite remains blocked by pre-existing missing test helpers/fields.
- Local commit: `26106919d` (`fix system task no-op state updates`).

## 2026-09-01 (Sora pricing detail display)

- Local reason: simplify Sora per-second pricing in the model detail view.
- Changed `web/default/src/features/pricing/components/model-details.tsx`: removed the base per-second price and resolution multiplier labels, leaving only final resolution prices; renamed the group price column to `Price`.
- Preserved: all billing calculation and stored pricing configuration behavior.
- Validation: `git diff --check`; Go/Bun tests not run because the local toolchains are unavailable.
- Validation: `git diff --check`; Go/Bun tests not run because the local toolchains were unavailable.
- Local commit and push status: this local change predates the current upstream-sync tracking entries.

## 2026-09-01 (usage-log request audit tabs)

- Local feature: expanded the existing usage-log detail dialog with `Basic Information`, administrator-only `Request Audit`, and administrator-only `Raw Data` tabs.
- The request audit summarizes existing request identifiers, caller identity, routing/model mapping, retry chain, timing, token usage, billing path, parameter overrides, and diagnostics. Raw data shows only the log object already returned by the backend.
- No request prompt, response body, or complete API key collection was added. Existing backend removal of `other.admin_info` for non-admin users remains authoritative, and non-admin users continue to see only the original detail view.
- Added translations for the new tabs in English, Simplified/Traditional Chinese, French, Japanese, Russian, and Vietnamese.
- Validation: locale JSON parsing, protected-header format check, and `git diff --check` passed. Full frontend build remains delegated to GitHub Actions because local frontend dependencies are not installed.
- Code commit: `b3467bb80b` (`feat: add request audit to usage log details`).

## 2026-09-01 (task quota error retry and logging)

- Local fix: task submission converted local billing errors into `TaskError` without retaining their local/skip-retry semantics. A wallet quota 403 was consequently treated as an upstream channel failure, recorded once per attempt, and retried through the same channel (`2 -> 2 -> 2 -> 2`).
- `TaskErrorFromAPIError` now marks pre-upstream API failures as local errors. Insufficient quota still returns HTTP 403 with code `insufficient_user_quota`, but task submission no longer retries it or records it as a channel error.
- Added a regression test covering status, message, error code, and local-error preservation.
- Preserved real upstream task retry behavior for 429, 307, and eligible 5xx responses, along with all billing/refund logic.
- Validation: targeted service regression test and `git diff --check` passed.
- Code commit: `81ea90fa4a` (`fix task quota errors retrying as channel failures`).

## 2026-09-01 (task usage-log route)

- Local fix: the default frontend requested admin task logs at `/api/task`, while Gin registers the admin collection route as `/api/task/`, producing a 404 for administrators.
- Updated the shared usage-log API path builder to add the collection trailing slash for admin requests; user requests continue using `/self`.
- Preserved task-log filters, model visibility rules, and all local billing/plugin behavior.
- Validation: source diff reviewed; frontend build was not run because the local frontend dependency setup is incomplete.

## 2026-08-31 (PostgreSQL compatibility and initialization dependencies)

- Upstream sources: `6eb6f35ed` (PostgreSQL JSON compatibility) and `74158715c` (database initialization dependencies); `98d50d538` was rechecked and was already integrated.
- Integrated:
  - JSON model values now write as strings so PostgreSQL does not interpret JSON bytes as `bytea`.
  - JSON scanners accept both `[]byte` and `string`, covering SQLite/MySQL/PostgreSQL driver return types.
  - Updated `ChannelInfo`, `JSONValue`, task `Properties`, and `TaskPrivateData` while retaining the project `common` JSON wrappers.
  - Updated the GORM MySQL/PostgreSQL driver versions required by the initialization fix.
- Preserved local billing, Sora/audio-generation pricing, plugin, mail, branding, and frontend customizations.
- Validation: production Go build passed; model tests remain blocked by pre-existing missing test helpers and fields. No live PostgreSQL DSN was available, so a real PostgreSQL migration test is still pending.
- Local commit: `7d6909995` (`fix PostgreSQL JSON field compatibility`), pushed to `origin/main`.

## 2026-08-30 (task plugin migration, phase 1)

- Upstream source: `eb48396d5` (`feat(task): replace built-in task adaptors with a sandboxed JS plugin system`)
- Integrated only the dormant foundation:
  - Added the sandbox engine, plugin metadata/registry, routing primitives, request helpers, and plugin DTOs.
  - Added the task-plugin channel type and protocol timeout configuration.
  - Added `TASK_PLUGIN_ENABLED`, defaulting to `false`.
- Deliberately retained the existing Go task adapters and production task routing. No Sora, Suno, Wan, async-image, billing, settlement, or refund path is switched to plugins in this phase.
- The upstream plugin UI, plugin routers, task-plugin adaptor, built-in JS task plugins, and task lifecycle replacement remain deferred until the host bridge is implemented and tested.
- Local protections remain authoritative: Sora per-request pricing, fixed `audio_generation` surcharge, checked quota accounting, async OpenAI image handling, and task refund reconciliation.
- Validation: `git diff --check` passed. Go/Bun are unavailable locally; GitHub Actions must perform dependency resolution, compilation, and tests.

## 2026-08-29

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous local sync point: `85db3cf85`
- Reviewed upstream `main` through: `918427d8a`
- Integrated selectively:
  - Invalid relay request parameters now return HTTP 400 and skip retry (`0f2a2075a`).
  - Time-based billing rules distinguish same-day ranges from overnight ranges and reject invalid time bounds (`ac381acf4`), preserving local Sora and `audio_generation` pricing.
  - Setup status is rechecked after a page refresh instead of trusting a persistent browser cache (`98d50d538`).
  - Usage-log sensitive filters disable credential autofill while retaining the local visibility toggle (`2d8e50bf3`).
  - Ollama can pass through native Claude and OpenAI Responses requests (`ba2e9287b`).
  - Zhipu supports the OpenAI Responses endpoint (`cae3676ec`).
  - Built-in OAuth binding keys use stable provider keys without changing the local custom OAuth layout (`692e8d6ee`).
- Already present in local adaptations:
  - Recharge quota pre-validation and atomic wallet-ceiling enforcement (`2a0ce3475`, `47ba9d2c6`).
  - Ali `top_p` omission and explicit-boundary clamping (`2399de97d`).
  - Native Claude/Gemini channel testing and Gemini streaming URL handling (`b941253ae`, `4add708eb`).
  - vLLM `thinking_token_budget` passthrough (`8f6961c67`).
- Deferred:
  - Password transport/encryption changes (`b80d633cf`, `918427d8a`) require a separate authentication compatibility review.
  - Sandboxed JavaScript task plugins (`eb48396d5`) require a dedicated migration because they affect Sora, Wan, async image tasks, and settlement/refund logic.
  - Upstream CI/workflow, Bun, test-infrastructure, and development-image-only changes were not copied over the local GitHub/GHCR workflow.
- Validation notes:
  - `git diff --check` passed. Go and Bun are unavailable locally, so compilation, tests, and image publishing remain delegated to GitHub Actions.
  - Existing untracked `bin/sync-upstream.ps1` and i18n report files remain excluded.

## 2026-08-15

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `823e26304a396854ace30b52b98ec497c2dd9c36`
- Reviewed and selectively integrated through upstream `main`: `e2c7aa7b102c2075eae2377df3508658d45e88dc`
- Integrated:
  - Async task refunds now reverse user and channel accumulated usage exactly once through the existing `refund_pending` and quota CAS path (`58d4e9bd3`).
  - Ali image protocol selection uses the mapped upstream model (`93d2df85f`).
  - Recharge requests reject uncreditable amounts before payment, and settlement atomically enforces the final wallet quota ceiling across Epay, Stripe, Creem, Waffo, Waffo Pancake, and manual completion (`2a0ce3475`, `47ba9d2c6`).
  - Channel fetched-model selection follows the current unsaved form state (`15cfdedde`).
  - OpenAI Chat to Responses conversion preserves `prompt_cache_key`, and Claude conversion omits empty tools (`7d09c6954`, `4442bb302`).
  - Updated DOMPurify to `3.4.13` and added reusable custom OAuth access-policy/message templates without changing the local unified OAuth binding layout (`f250f3b58`, adapted from `116255f07`).
- Already present:
  - Gateway channel field-passthrough controls from `e90a7c48e` were already implemented in `web/default`; no duplicate UI was added.
- Skipped:
  - Electron-only dependency updates (`626058075`, `53a8739ee`, `e5efc73cd`, `cf38105a9`, `bbf67df04`) because they do not affect the server or GHCR deployment.
  - The broad Vitest migration in `e2c7aa7b`; it changes test infrastructure without runtime benefit and is independent of the fixes above.
- Validation notes:
  - Targeted frontend lint and TypeScript typecheck passed using the existing dependencies.
  - `git diff --check`, call-signature scans, and conflict-marker scans passed. Go execution remains delegated to GitHub Actions because no local Go runtime is installed.
  - `bin/sync-upstream.ps1` and i18n temporary reports remain untracked and are excluded.

## 2026-08-10

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `0ab02020603d22e5613bc4cf46bfab06f8567769`
- Reviewed and selectively integrated through upstream `main`: `823e26304`
- Integrated:
  - Native Claude/Gemini channel test requests and Gemini streaming test URL handling (`b941253ae`).
  - Per-user critical rate limits for access-token generation and affiliate quota transfer (`1da23d6b3`), retaining local route protections.
  - Ali/Qwen `top_p` behavior: omitted values remain omitted; explicit boundary values are clamped (`2399de97d`).
  - Default frontend fetched-model categorization and Qwen TTS classification (`c9bc03864`, `823e26304`).
  - Redemption-code editable precision and stale-update protection, adapted to the local currency and drawer implementation (`e926e5cac`).
  - Replayable outbound request bodies with `GetBody`, independent memory/disk readers, redirect handling, and HTTP/2 stream-reset retry support (`d6b5ce99d`, `ea4f02101`).
- Local safety adaptations:
  - Kept Sora per-request pricing, fixed per-call `audio_generation` surcharge, quota saturation audit, async image request handling, and all existing RelayInfo billing fields.
  - Merged the new Sora pass-through replay test with local audio surcharge overflow tests.
  - Moved upstream frontend tests from `web/src` to the deployed `web/default` tree.
- Skipped:
  - `5c3abffe8`, because it only changes upstream GitCode release synchronization workflow and OmniRouters uses GitHub Actions/GHCR.
- Validation notes:
  - Checked replay metadata call sites and confirmed no stale `UpstreamRequestBodySize`/`UpstreamRequestGetBody` references remain.
  - `git diff --check` and conflict-marker scans passed. Go tests require the unavailable local Go toolchain; frontend dependency/build validation remains delegated to GitHub Actions.
  - `bin/sync-upstream.ps1` and i18n temporary reports remain untracked and are excluded.

## 2026-08-05

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `afe16c64cd73853da1eda3bf236f15d69637b4bf`
- Upstream `main` reviewed and selectively synced through: `0ab02020603d22e5613bc4cf46bfab06f8567769`
- Integrated:
  - Configurable OIDC display name, Qwen `thinking_budget` zero-value passthrough, zstd request decoding, owner-visible stream status, multipart image-edit preservation, safe OAuth callback-mode detection, and DeepSeek Responses support.
  - Final-group tiered retry settlement and group-switch billing hardening, preserving local checked quota conversion, saturation auditing, refund reconciliation, Sora pricing, and fixed per-call `audio_generation` surcharge.
  - Bedrock client-disconnect cancellation and effective billing-path logging.
  - Per-API-key custom Auto group ordering across token persistence/cache, channel selection, model ownership, settings, editor UI, and tests.
- Local adaptations:
  - Auto group resolution combines the token-specific order with current base and extra-group permissions; it cannot bypass either permission source.
  - Ported active frontend changes to `web/default`, retained the local DataTable timestamp implementation and drawer layout, and kept the startup nil-adapter guard for intentionally disabled Advanced Custom.
  - Preserved existing locale dictionaries and added the new Chinese Auto-order UI strings without accepting upstream locale deletions.
- Skipped:
  - `c27d1ef65` (`.gitattributes`) and `aa7d0d39a` (public-nav font-size only), because neither changes required OmniRouters runtime behavior.
- Validation notes:
  - Source conflict-marker and whitespace checks passed. TypeScript errors introduced by the Auto group port were resolved; remaining local typecheck dependency errors require the frozen Bun install used by Actions.
  - Go is unavailable locally, so GitHub Actions remains responsible for Go compilation/tests and image publishing. No local Docker image was built.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-28

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `3e1e728279884d83358811aec00980dd55f6ad4e`
- Upstream `main` reviewed and selectively synced through: `afe16c64cd73853da1eda3bf236f15d69637b4bf`
- Local integration commits:
  - `f9531cc27` parameterizes and sanitizes slow/error SQL logging, adds `SQL_SLOW_THRESHOLD_MS`, and removes the ineffective copied `CustomEvent` mutex.
  - `b0a13c1b7` adds configurable tool surcharges, Alpha Search billing, and the Sub2API channel while preserving checked quota conversion.
  - `b27dcec4a` adds New API channel type `60`; numeric type `58` remains reserved for upstream compatibility without enabling Advanced Custom.
  - `fdace003a`, `10b3a8056`, `b28cc9777`, and `249468137` migrate protocol conversion into the standalone RelayKit module, restore host-owned pricing/container types, configure trusted proxies in middleware, and harden Gemini stream state and terminal handling.
  - `32b1b9beb` adds per-channel HTTP protocol and HTTP/2 connection-shard controls across validation, client caching, runtime transport selection, tests, channel editing, and locales.
- Deferred, skipped, or equivalent:
  - Skipped `bc14c18f6` because it removes OmniRouters refund-pending, atomic refund-claim, reconciliation retry, and legacy-cutoff protections.
  - Skipped `f51dd4d80` because Advanced Custom remains disabled by product decision; its DTO compatibility plumbing stays dormant inside RelayKit.
  - Deferred `b27b2b1d6` because no equivalent iPad-specific session regression has been established locally.
  - `60a1acb70`, `c3db41407`, and the applicable part of `8e2bfe278` are already represented by the local migration and logging commits.
  - Skipped GitCode release workflows, upstream CI/rules changes, and RelayKit documentation-only commits because OmniRouters keeps its own GitHub/GHCR source-build workflow and project documentation policy.
- Notes:
  - Preserved Sora per-request pricing, the fixed per-call `audio_generation` surcharge, checked/saturated quota accounting, async OpenAI image tasks, task refund reconciliation, tickets, mail settings, wallet behavior, and model-mapping privacy.
  - HTTP transport settings validate `auto` or forced HTTP/1.1 and allow 1-8 HTTP/2 connection shards; Advanced Custom validation was intentionally excluded.
  - Locale JSON parsing, targeted channel formatting, conflict-marker checks, and source diff checks passed. Frontend typecheck no longer reports New API channel errors and only retains the previously known local `yace` installation, dynamic-price null-index, and duplicate `StatusBadge` issues.
  - Go tests could not run because Go is unavailable locally. The source-only workflow was followed; GitHub Actions remains responsible for dependency installation, tests, and image publishing after push.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-26

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `1721144221ec5c94dd87891a7ae1bee228e7bb63`
- Upstream `main` reviewed and selectively synced through: `3e1e728279884d83358811aec00980dd55f6ad4e`
- Local integration commits:
  - `f12f5a017` protects existing model pricing during create/rename, keeps open model forms stable during option refreshes, adds Gemini image GA models, fixes clearable/minimum top-up input behavior, debounces user search, and safely logs empty upstream errors.
  - `5127f76af` stabilizes debounced channel priority/weight updates and table row IDs, and adds Tencent TokenHub single-key routing while preserving native TC3 credentials.
  - `087c453a1` migrates real JSON configuration fields to the Yace-based unified editor with syntax highlighting, line numbers, formatting, copy, cursor location, form integration, and focused utility tests.
- Deferred, skipped, or excluded:
  - Skipped `cb96ab020` and `cbd9b30aa` because they only replace upstream GitHub issue templates and do not affect OmniRouters runtime behavior.
  - Skipped `257223be2` and `5ede832d8` because they only change upstream README badges.
  - Did not add `happy-dom`; it is only needed by upstream DOM-specific editor tests. OmniRouters keeps focused dependency-light utility coverage instead.
- Notes:
  - Preserved OmniRouters Sora per-request pricing, `audio_generation` fixed surcharge, payment and corporate-transfer settings, custom OAuth behavior, tickets, member tiers, mail settings, wallet behavior, and model-mapping privacy.
  - Kept the product decision to exclude paid-feature compliance confirmation.
  - Source checks passed for staged whitespace, locale JSON parsing, protected headers, and targeted frontend lint. Full typecheck still requires Actions to install the new `yace` dependency and continues to expose the previously known dynamic-price and upstream-ratio-sync errors.
  - Followed the source-only workflow; no local Docker image was built and GitHub Actions remains responsible for dependency installation and image publishing after a later push.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-22

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `7c28993f6bd9e92616f3f578212577f8b7c40b45`
- Upstream `main` reviewed and selectively synced through: `1721144221ec5c94dd87891a7ae1bee228e7bb63`
- Local integration scope:
  - Integrated authentication-data cleanup on hard user deletion, Telegram callback verification hardening, fail-closed 2FA queries, and concurrency-safe authentication updates.
  - Integrated server-side user sorting, immediate DataTable column updates, action-column sizing, fixed-height Playground model groups, unlimited-key used-quota display, and high-risk retry confirmation copy.
  - Integrated Responses-to-Chat streaming tool-call deduplication, MiniMax vendor inference, realtime GA header/model updates, and auto-group model listing while preserving local `ExtraGroups` behavior.
  - Integrated Codex upstream model discovery, compact model variants, proxy URL validation, canonical proxy-client caching, and precise cache invalidation while retaining the complete local static Codex model list.
  - Integrated async task failure compare-and-swap handling and refund reconciliation. OmniRouters additionally records `refund_pending` so only failures produced by the new transition path are eligible for reconciliation; historical failed tasks cannot be refunded a second time.
- Deferred, skipped, or excluded:
  - Deferred `a6cf42c0f` and `5a6c53d49` because Advanced Custom upstream model fetching and its wording changes remain outside the current channel policy.
  - Deferred `31d70fca3` and dependent `172114422` because the stateless-auth and `web/default` to `web` architecture migration is a high-impact authentication/frontend restructuring that requires a dedicated migration and rollout plan.
  - Skipped `d0e23e1e0` because it only changes repository language-statistics configuration.
- Notes:
  - Preserved OmniRouters Sora per-request pricing, `audio_generation` fixed surcharge and refund accounting, tickets, member tiers, extra user groups, email settings, marketing mail, wallet behavior, and model-mapping privacy.
  - Task refunds use the persisted total task quota and never reprice Sora or audio surcharges during recovery.
  - Source-level checks passed for whitespace, locale JSON parsing, and targeted frontend formatting. Go tests could not be run because Go is unavailable locally; GitHub Actions remains responsible for the full build and test run after push.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-13

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `8739c05c0e2aa96d69faec3b9f76b4d2c7f66108`
- Upstream `main` reviewed and selectively synced through: `7c28993f6bd9e92616f3f578212577f8b7c40b45`
- Local integration scope:
  - Integrated table resizing, Playground selector synchronization, GORM v2 row locks, case-sensitive custom model names, external iframe navigation, the `x/crypto` update, Codex field synchronization, model filtering, and referral-copy fixes.
  - Integrated upstream pricing-sync improvements, the unset-price channel-model workflow and hardening, stream/timing log details, and stale-instance actions while preserving local pricing columns.
  - Integrated saturated pre-consume rejection, image-count billing corrections, OpenAI image-stream disconnect protection, and the local Sora surcharge overflow audit path.
  - Selectively migrated `c36418c86` protocol conversion into the registry architecture with `BillingUsage` propagation across OpenAI, Responses, Claude, and Gemini formats.
  - Integrated native OpenAI `cache_write_tokens` parsing and cache-creation pricing, non-negative uncached remainder handling, tiered-expression propagation, and Compact `prompt_cache_key` forwarding from `48068ce92` and `92d3c9d18`.
- Deferred, skipped, or excluded:
  - Excluded Advanced Custom channel backend/frontend routing, channel-settings DTOs, model ability/cache/pricing rewrites, related translations, poster deletion, and upstream workflow changes from `c36418c86`.
  - Did not retain the broad design-system refactors in `262ab9312`, `0918bdb49`, and `9d1ca545e`; upstream subsequently reverted that line in `337169e0a` and `1b1b23d1d`.
  - Excluded unrelated dashboard/theme, sidebar hover-color, model-card unit, mobile log-card width, and branding/rules churn bundled with otherwise selected fixes.
  - Did not replay merge wrapper `ad900bbba`; selected underlying changes were integrated directly.
- Notes:
  - Preserved OmniRouters Sora per-request and `audio_generation` fixed surcharge billing, asynchronous OpenAI image handling, email settings and marketing mail, wallet/corporate-transfer behavior, model-mapping privacy, external homepage/about integration, tickets, custom OAuth/login behavior, and marketplace pricing labels.
  - Local validation was source-only because Go and Bun are not installed; conflict-marker checks, staged diff checks, relay-converter export checks, and all frontend locale JSON parsing passed.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-08 (follow-up)

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `6ce7305cd36f16506fb6a2c3c524a5a318539ba7`
- Upstream `main` reviewed and synced through: `8739c05c0e2aa96d69faec3b9f76b4d2c7f66108`
- Local integration scope:
  - Integrated default channel connection paste restoration and OAuth callback URL display/copy helpers.
  - Integrated browser-translation protection on React roots.
  - Integrated group-aware model-square dynamic pricing display, preserving OmniRouters Sora per-request pricing and `audio_generation` fixed surcharge display.
  - Integrated channel table manual column resizing.
  - Added playground per-model parameter settings, with Claude/Anthropic-like models defaulting `temperature` off.
- Notes:
  - Preserved local deferred Advanced Custom channel policy, custom OAuth behavior, model marketplace labels, Sora/audio surcharge pricing, model-mapping privacy, and the no local Docker image build policy.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-08

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `fc26b88fd131fecf179c94eacb86775748c60fd1`
- Upstream `main` reviewed and synced through: `6ce7305cd36f16506fb6a2c3c524a5a318539ba7`
- Local integration scope:
  - Integrated stale stream-write protection after client disconnects, quantity parameter validation, saturating quota conversions, quota saturation admin indicators, transactional row locking, adjusted quota bounds, and the tiered-expression default token estimate.
  - Integrated the PriceData other-ratio encapsulation while preserving local fixed-quota support for Sora and `audio_generation` surcharges.
  - Integrated subscription quota reset actions, stale system-instance cleanup, wallet reward-transfer quota-unit handling, zh-TW locale resources, Intl locale normalization, Chinese browser-language detection mapping, and the classic build source fix.
  - Restored the upstream classic-builder filtered dependency install so classic builds do not resolve against the default frontend `date-fns` dependency set.
  - Integrated the 5.6 preparation, group-ratio decimal draft editing fix, and GPT-5.6 token ratios.
- Deferred, skipped, or equivalent:
  - Skipped `5cbb7b0be17c7258def3ec835e0fee26076caac0` because it only updates upstream README architecture requirements.
  - Skipped `8bc4bf1d6b1fd7d117100edadcf4257d3a4eb479` because Docker cosign signing and publishing permissions are handled by the GitHub image workflow policy rather than local source sync.
- Notes:
  - Preserved OmniRouters email settings, marketing mail, wallet/corporate-transfer display, Sora per-request and `audio_generation` fixed-surcharge billing, model-mapping privacy, external homepage/about integration, tickets, custom OAuth behavior, and local no-payment-compliance-gate policy.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-06

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `b6e8ff9dd5d22399ca558193ced497e4aa81680a`
- Upstream `main` reviewed and synced through: `fc26b88fd131fecf179c94eacb86775748c60fd1`
- Local integration scope:
  - Integrated the classic build source fix, redemption-code filtering and cleanup, username normalization, Codex passthrough controls, mobile user-card ordering, Shadow DOM theme synchronization, and authenticated sign-up redirect.
  - Integrated account email/password hardening, disabled-token read-only protection, opt-in Secure session cookies, and their regression coverage.
  - Integrated async task quota persistence and Ali video-duration fallback while preserving local Sora per-request and `audio_generation` fixed surcharges.
  - Integrated dial-time SSRF protection for user-controlled downloads, webhooks, notifications, and media proxies without applying it to operator-configured model upstreams.
  - Integrated compact dynamic-pricing log display and the group-ratio editor redesign while retaining local fixed-price columns, Sora/audio pricing, and model-mapping privacy.
- Deferred, skipped, or equivalent:
  - Skipped `a1301039` because it only renames local Makefile development targets.
  - Skipped `86021d8e` because the classic deprecation banner and broad generated i18n refresh are not required and include unrelated compliance-copy churn.
  - Skipped `1e80ce03` because it only changes legacy audit-warning copy and conflicts broadly with local translation files.
  - `2f91d8cc` is already superseded by the local `ExternalContentFrame` theme, language, and scroll bridge.
  - Did not replay merge wrappers `722d0366` and `1ae75747`; their selected underlying changes were integrated directly.
- Notes:
  - Preserved local email templates, marketing mail, extra user groups, member tiers, tickets, GHCR publishing, wallet behavior, and external homepage/about integration.
  - Redemption failures no longer expose detailed state to users or write full redemption keys to server logs.
  - Controller JSON decoding touched by this sync now uses the shared `common/json.go` helpers.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-04

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `8874d1929f97bb3f7fcae2af81c9e114535044f1`
- Upstream `main` reviewed through: `b6e8ff9dd5d22399ca558193ced497e4aa81680a`
- Local integration scope:
  - Integrated `0565e626793da84606190f9ad0d4e2d0fa349202` so transient network and server errors do not invalidate authenticated sessions.
  - Integrated `bfddc5fea0ba9010a14d7f88f43f08478aac9446` and `dfc0d6324b40c1d6c2972e524409f933541bfb0f` for access-token query protection and race-safe user setting/cache updates.
  - Integrated `69c4d83df403c834c1476b732add66ca8a08b36e` and `1dcb389d008ea912224abedff3aeb8cde28e2693` for the Go network and image dependency updates.
  - Integrated `0977965d933f599b0bbed3ca501b67abce6ce712` for Ollama non-stream tool-call conversion and regression tests.
  - Integrated `a6c02012571602b9d7da8ab3a35c6471460d0b3a`, `aa334c0850b10ca91d56d1b0792927c26575f1c9`, and `70c0b37eec6ec8d31196f2a61090f861cb210a45` for the AI SDK 7 frontend dependency set and nested usage details.
  - Integrated `c1903607d5c1d22a503153c81b694ed72b50a97d`, `b35dfa32efad17a6acb01ccea6a241cc8d1ab2c5`, and `c5600f9b11b913a8898f8ac340ab56b856afd2c4` for channel filter persistence and channel test dialog improvements.
- Deferred or skipped:
  - Skipped `55858f353c95376d1e1d69af8893e9b9e182d0d0` because it replaces local image workflows with upstream Docker Hub publishing and removes workflows still used by OmniRouters.
  - Skipped the empty Electron dependency commit `917a2cff64feed0acd687298252bd400adf293e0`.
  - Did not cherry-pick merge wrappers `f5bba114` and `b6e8ff9d`; their selected underlying commits were integrated directly.
- Notes:
  - Preserved local member tiers, extra user groups, tickets, email settings, billing extensions, and GHCR publishing.
  - Extended the upstream non-quota cache refresh to include `ExtraGroups` without overwriting quota fields.
  - Extended access-token omission to local bulk user queries used by tickets and marketing email services.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-03

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `5bf346836273fc201a0a479aff5b257b4553e478`
- Upstream `main` reviewed through: `8874d1929f97bb3f7fcae2af81c9e114535044f1`
- Local integration scope:
  - Integrated `52858ad1e617069b708d820e1ea8a312b8077c85` for Wan2.7 image-to-video media mapping and regression coverage.
  - Integrated `759ab6bbca57074d85822f6e31b9332b383d3552` so route-local tabs retain their page state.
  - Integrated `fda8177864d7ce0f3ebf9c615e1700eb234b5b45` and `1f4d8d2b26815e836cda6ca16e8920fdabd7d069` for isolated custom HTML rendering and application style injection.
  - Integrated `986d90ae046f28e2f7377715a4feb721b57b52eb` and the code changes from `8874d1929f97bb3f7fcae2af81c9e114535044f1` for graceful shutdown, synchronous quota aggregation, and startup logging order.
  - Integrated `95e8c5eecff54dc032c7bbc9aa2ca2a37b13c766` for the Rsbuild and Tailwind build pipeline update.
- Deferred or skipped:
  - Skipped the Makefile-only developer workflow changes in `f9165e7b` and `e1fd9cc2`.
  - Skipped the upstream-only `AGENTS.md` update in `bff701b0`.
  - Excluded the poster assets bundled with `8874d192`; they are unrelated to runtime behavior.
- Notes:
  - Preserved the local `ExternalContentFrame` handling for external home and about page URLs.
  - Preserved local mock scripts, `historyApiFallback`, support ticket and member tier startup tasks, and log model-mapping privacy filtering.
  - Preserved the local unified task media normalization and added the Wan2.7 direct-request regression test without duplicating normalization logic.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-07-01

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `25f998595d2da4ac9c749f3eae8fffcf9047bc3e`
- Upstream `main` reviewed through: `5bf346836273fc201a0a479aff5b257b4553e478`
- Local integration scope:
  - Integrated `c8491b41bc4491f9cda5a440b481bb53f9d2d7e1` so Doubao Seedance 2.0 task billing reflects output resolution and video input.
  - Integrated `e514db20f762649014bce8950ef85b182f5f1b3f` for Seedance 2.0 `safety_identifier`, explicit-zero-safe `priority`, and 4K billing.
  - Added focused regression coverage for the standard/fast model billing matrix, request metadata extraction, explicit `priority: 0` forwarding, and the local blank-prompt behavior.
- Deferred or skipped:
  - Kept Advanced Custom channel support deferred, so `43591fba` was not integrated.
  - Skipped the Electron-only lockfile refresh in `12fc0100`; server and GHCR builds do not consume it.
  - Skipped the 679-file frontend formatting commit `5bf34683` to avoid unrelated churn across OmniRouters custom UI and project rules.
- Notes:
  - Preserved the local Doubao behavior that omits blank prompt content.
  - Preserved OmniRouters Sora per-request and `audio_generation` fixed-surcharge billing; Seedance uses its own task adapter and `OtherRatios` path.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-29

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `9ba251ce5f2acdbeda9d67fac3fb7353ec666955`
- Upstream `main` reviewed and synced through: `3a506f50f08b4c11968f102972bc814e0fc9da0d`
- Local integration scope:
  - Integrated Waffo goods information and SDK updates, tiered-pricing editor refresh, theme-switch route reset, async task node attribution, ClickHouse `LIKE` filtering, and password validation copy from `79396745`, `3245b2b7`, `c0e42bfb`, `d10fc762`, `df44a75d`, and `df5ba9fa`.
  - Integrated rich HTML/Markdown rendering and sanitization from `0b48ad86` and `626dadb5`, while retaining the local external-page theme, language, and scroll bridge.
  - Integrated OpenAI Chat-to-Responses compatibility hardening from `3a506f50`.
  - Integrated the Playground experience and Markdown renderer refactor from `966af88e`, preserving group-aware OpenAI endpoint model filtering.
  - Integrated channel-scoped administrator permissions from `4aee5f7d`, preserving the local Codex OAuth/usage routes and classifying credential-changing operations as sensitive.
- Already satisfied or skipped:
  - `35074345` was already satisfied by the existing exact DOMPurify `3.4.11` package and lock entries.
  - `6c35e1ef` only updates upstream i18n skill metadata; local project skills and rules remain authoritative.
- Notes:
  - Preserved OmniRouters mail settings and marketing mail, wallet fee/currency and corporate-transfer display, Sora per-request/audio-generation surcharge pricing, model marketplace labels, custom OAuth/login behavior, ticket routes, task-log model display, OpenAI asynchronous image handling, and external homepage/about integration.
  - Added regression coverage for the local Codex OAuth channel routes and combined Playground group/endpoint filtering.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-29 (follow-up)

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `3a506f50f08b4c11968f102972bc814e0fc9da0d`
- Upstream `main` reviewed and synced through: `25f998595d2da4ac9c749f3eae8fffcf9047bc3e`
- Local integration scope:
  - Integrated the Responses-to-Chat and Chat-to-Responses conversion expansion from `2d5a041639e56316a45e8a2a11e5b5fb50c7a6ac`, including Gemini Responses relay support, stream handling, and conversion regression tests.
  - Integrated the channel editor section navigation and layout update from `1d166532fe954a45207dffd2924697796a984159`.
  - Integrated the channel management refinements from `25f998595d2da4ac9c749f3eae8fffcf9047bc3e`, including opt-in batch operations, consistency-repair confirmation, card/table sensitive-data masking, JSON editor initialization, and channel drawer navigation refinements.
- Adaptations:
  - Excluded Advanced Custom channel DTO, adapter, editor, and translation fragments because that channel remains intentionally deferred in OmniRouters.
  - Restored the local Codex OAuth authorization dialog and credential workflow in the refactored channel drawer.
  - Preserved channel-scoped administrator permissions, sensitive-field write protection, and the local Codex usage/operation route classifications.
- Notes:
  - Preserved OmniRouters mail settings and marketing mail, wallet fee/currency and corporate-transfer display, Sora per-request/audio-generation surcharge pricing, model marketplace labels, custom OAuth/login behavior, tickets, task-log model privacy, OpenAI asynchronous image handling, and external homepage/about integration.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-25

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `f8cfbfa4dfd92e0a34f1e62225af2223dad48f62`
- Upstream `main` reviewed and synced through: `9ba251ce5f2acdbeda9d67fac3fb7353ec666955`
- Local integration scope:
  - Integrated SMTP STARTTLS/NTLM support, the SMTP PLAIN TLS guard, ClickHouse dependency updates, and DOMPurify dependency hardening from `2f23a667`, `cf6ae6fd`, `993d67eb`, `acb52d0f`, and `0bf42781`.
  - Integrated small default-frontend fixes for channel card selection, wallet-menu visibility, user token limits, async polling delay, token-limit translations, and neutral drawing task labels from `de0d6ac9`, `0b2cf43e`, `5d943281`, `d2dcbc31`, `5814ca90`, and `b191f473`.
  - Integrated the persistent system task runner and system instance info panel from `53771922` and `2cbdfa03`, while preserving OmniRouters ticket maintenance and member-tier scheduled tasks.
  - Integrated the expanded default Markdown renderer from `f4473d96`, keeping DOMPurify locked to `3.4.11`.
  - Integrated the DataTable row-action/destructive-dialog refactor from `9ba251ce`, preserving OmniRouters API-key CC Switch/chat actions and keeping subscription row actions free of the upstream paid-feature compliance gate.
- Deferred or skipped:
  - Reviewed but did not integrate upstream agent/skill metadata rewrites from `9fc9c8f1`, `72b3f345`, and `ad35ab1d`; local `.agents` skills and project rules remain the source of truth.
  - Did not take the date-fns/classic release build commits `64eafc94`, `48da37a3`, `69b0f0b5`, and `c12e5db4` because OmniRouters already carries the local classic date-fns resolution and Docker/GHCR image builds are handled by GitHub Actions.
- Notes:
  - Preserved OmniRouters mail settings under the admin console mail-settings page, existing ticket/member-tier background tasks, local model marketplace pricing/badge behavior, Sora/audio-generation pricing customizations, and API-key chat/CC Switch integrations.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-23

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `0229dc20573f728ec1140543cdee291197d67e8c`
- Upstream `main` reviewed through: `f8cfbfa4`
- Local integration scope:
  - Integrated small backend/frontend fixes from `2c2d9211`, `fae39cd9`, `74091744`, `0c6c1b37`, `d58029c6`, `1f1da553`, `0b7ae4ea`, and `354d0fed`.
  - Integrated routing reliability, channel-card performance, channel test environment toggles, and passive channel monitoring from `91ab664c`, `f9e508bd`, `44e0e686`, and `efd6c445`.
  - Integrated Dashboard traffic-flow Sankey chart, node limits, persistent filters, interactive highlighting, and sensitive-data toggle from `a68041f7`, `06194801`, `8ad83bf6`, and `5e866446`.
  - Integrated ClickHouse log database support and log cleanup task improvements from `6dc4030f`, `a162163b`, `f84b7d59`, and `f8cfbfa4`.
  - Integrated the default-frontend `tsgo` typecheck tooling migration from `e5694748`.
- Deferred or skipped:
  - Skipped `cb841850` because the referenced channel type is not present locally.
  - Did not introduce upstream `allow_wallet_overflow` / downgrade fields from `dfcb74b5`; only retained applicable low-risk migration cleanup already compatible with local behavior.
  - Preserved local `AGENTS.md` and `CLAUDE.md` project rules.
  - Kept OmniRouters mail settings under the admin console mail-settings area instead of moving SMTP/mail options back into upstream operations settings.
  - Kept the legacy synchronous `DELETE /api/log/` handler and route for the classic frontend while the default frontend now uses the persistent `/api/system-task/log-cleanup` task flow.
- Notes:
  - Preserved OmniRouters tickets, member-tier tasks, wallet/payment display, mail settings, marketplace labels, Sora/audio pricing, route privacy, channel sensitive-info masking, and local model metadata migrations while integrating this batch.
  - `perf_metrics_setting.excluded_status_codes` remains exposed in Monitoring & Alerts after upstream moved performance metrics out of Performance settings.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-20

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `f7dae5cbe620c4f643b0802ab9221e221036e996`
- Upstream `main` reviewed through: `0229dc20573f728ec1140543cdee291197d67e8c`
- Local integration scope:
  - Integrated first-pass low-risk frontend updates from `6ad5dbb641c40771b8ca4c2e75f8ee8f56d831c2`, `490395b2f8a62c95ca376d25cb104ab170b523f8`, `0c806db9961c3686db4fbd63764f70bbfcf899fe`, and `6bd69f3edfdd21bcd8817adbed4485f2295e1319`.
  - Selectively integrated usage-log retry-chain and multi-key index display from `0467d5401430680b7b09a6ce83a5cea2136f0a95`, without taking the upstream frontend branding-copy changes.
  - Adapted the channel sensitive-info toggle from `9100e15e4e9c9b31bb46dc1348d99ec7c9e1383d` and then completed the DataTable card/table view, channel-card, mobile-card, toolbar, and model-drawer refinements from `685855689232474b55d05dc6d6c9f0ea8b523d4e`, `29c3dcb9c8add1b49d6ba78ce2be0f72d6391ecc`, `a0de4b56090f170ebf69c3ce87f048a236d2cf5c`, `50b8f2a2399322bb3b46ef15086ae64205eb6506`, `4206d7fd7d81def24e7a6f8ad36d0d2d37766c62`, and `0229dc20573f728ec1140543cdee291197d67e8c`.
  - Integrated the Codex usage UI/backend refactor from `3fcd741c4eb9e620186e9f6f2fb1c1c45dded19b`, preserving the local channel sensitive-info masking in the default frontend dialog.
  - Integrated the default-frontend OXC tooling migration from `5b4839fa370af1444424f9383e0150805cd4ee36`, plus the later `curly` rule relaxation from `50b8f2a2399322bb3b46ef15086ae64205eb6506`.
- Deferred or skipped:
  - Skipped the upstream frontend branding-copy changes from `0467d5401430680b7b09a6ce83a5cea2136f0a95`.
  - Preserved local `AGENTS.md` and `CLAUDE.md` rules instead of taking the upstream restructuring from `490395b2f8a62c95ca376d25cb104ab170b523f8`.
  - Did not add channel type `58` to the default-frontend display order because that channel type is not present locally.
  - Did not apply the later Codex dialog import/style-only reshuffle from `50b8f2a2399322bb3b46ef15086ae64205eb6506`; retained the functional `3fcd741c4eb9e620186e9f6f2fb1c1c45dded19b` implementation to keep protected headers intact.
- Notes:
  - Preserved OmniRouters-specific marketplace, wallet, mail, Sora/audio pricing, route privacy, and channel sensitive-info behavior while integrating this batch.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-18

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `eb8631160423f4e4548c1949590d34b07f95ccd8`
- Upstream `main` reviewed through: `f7dae5cbe620c4f643b0802ab9221e221036e996`
- Local integration scope:
  - Integrated first-batch low-risk fixes from `17e342738e6cc28d8252e566e15ac9d977db48ca`, `34287afec74392f4518d07873e5c148377566e0a`, `43c7e30a4732590e7bd684ad7fba7bab0af8e7b0`, `b798e3496fa2ebbfd438f6eda3ab0ff674d58aa7`, `502858d35d053c89e68e891a8e5ad53f1c86bfa7`, `97eadbefa667e5405aac352c758dfe7538043f17`, `1aa77e6698f70d1f7e0659653aa5c5c0c354ac54`, and `122a730a7748942ec4a0ec890aa1e9d089f97c6f`.
  - Integrated second-batch usage-log dialog and channel test dialog fixes from `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab`, `a2f3ac02e4268c3a880f277b993900c13f6e6a83`, `3cc2b1bea44f25dfe2aee70215ed43a25c7b3769`, and `a37ce3d6b5d0b129357b23818447475854ae0628`.
  - Integrated third-batch performance and model-details updates from `21636fc1b5a5d7bba21a399ce0c09c69363caa1c`, `a95655a245522a9d3b433f7fe3f7c2cb4424e99a`, `208d86e96e5a9f6c08f7e9372bb1b6f066b4a748`, `df013946d77a802c03b0688a9a677059371c6e35`, and `1414569b636c1e66bf88df2d27d82df5f252973e`.
  - Integrated fourth-batch OAuth/test/payment cleanup from `3b345cfd45a685bd90b8704b1dfe830d89758d15`, `8d87d5fd52b5c9ec5be093870886485632f5c5e0`, `2154fce08d97388e9bf8805801a9c6f7b2d59757`, and `06f9dec915f0cab308bd4bb04a4db2b454c2edee`.
  - Integrated fifth-batch usage-log layout and number/timestamp formatting fixes from `cfc9bbcdbf4a21c96093afe008d45b3156e9a8d0`, `f4575fe6641e4703a4ce36c9477dde1f31fc2c66`, and `f7dae5cbe620c4f643b0802ab9221e221036e996`.
  - Preserved local ticket test tables while adding upstream OAuth binding cleanup coverage.
  - Kept the Claude empty tool-call-arguments behavior while using the project JSON wrapper for the touched parse path.
  - Preserved the local usage-log privacy rule that only admins can see the actual mapped upstream model.
  - Preserved OmniRouters Sora/audio-generation pricing display, marketplace NEW/discount badges, and three-bar model status display while adopting upstream model details and recent performance metrics.
  - Preserved OmniRouters wallet currency/fee/corporate-transfer display while adding payment-method icon support and clearer minimum-top-up button labels.
  - Kept the local decision to skip upstream paid-feature compliance confirmation UI while integrating the safe payment icon and recharge display pieces.
- Deferred:
  - Still deferred from previous reviews: column visibility persistence (`4e8b5e9b`), subscription wallet-overflow/downgrade support (`f6c26043` and `fd557064`), setup guide expansion tweak (`b8f5ba4a`), subscription product GET endpoints (`50784c10`), rankings period removal (`21d4d18d`), and advanced custom channel support (`3f2c0aed` plus `55b00fcf`).
- Notes:
  - Legacy OAuth controller files were already absent locally and the API router already uses the unified OAuth handler.
  - Some reward-hacking test cleanup from `8d87d5fd` was not directly applicable because local test files have diverged or are absent; the applicable redundant/random/timing-heavy cases were removed.
  - Existing local `web/default/src/routeTree.gen.ts` changes and untracked `bin/sync-upstream.ps1` were not part of this upstream batch.

## 2026-06-16

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `9bc1a53dea0d9e5c9e6f165d3bd8a681fd925fc1`
- Upstream `main` synced through: `eb8631160423f4e4548c1949590d34b07f95ccd8`
- Local integration scope:
  - Integrated channel test dialog status refresh from `be60e25a94dad0d24188ed28c13c93db9ee7cb7b` and the follow-up state-reset fix from `c67c6fc740a6ce58f625167fe36d9e2404b39201`.
  - Integrated DataTable header-selector, row-selection memoization, and column-class comparison fixes from `a59e0eb59afeef807095c318b8b9f66e6d5dad76`, `8477f6288b7277388c1f46fd4788d8799c3094e9`, and `179f69dfcaa232600157e8602412eb6a8a744732`.
  - Integrated wallet/profile/table interaction alignment from `eb8631160423f4e4548c1949590d34b07f95ccd8`.
- Skipped:
  - `426c9664e98a36aa5fca308e2cf02f37e23d9d0b` was already satisfied locally after resolving `data-table-row.tsx` with a trailing newline.
- Notes:
  - Preserved OmniRouters custom profile metadata line (`username`, `ID`, user group, role), wallet corporate-transfer/payment fee/currency handling, Sora/audio-generation pricing display, custom OAuth icon URL behavior, and user-facing hidden routed-model details.
  - Did not introduce upstream paid-feature compliance disabling into subscription row actions, because OmniRouters intentionally keeps that feature disabled.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-15

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `51475c8062e53d4f731ce9e5f7e6c8ea9ce77cb9`
- Upstream `main` reviewed through: `9bc1a53dea0d9e5c9e6f165d3bd8a681fd925fc1`
- Local integration scope:
  - Integrated authentication-method tracking in operation audit logs from `1ac0f5807a8a538fa9a1ec1d86e692210243ed6a`, including default-frontend log detail display and locale entries.
  - Integrated API key form option refresh behavior from `aeea3fae9bf6deb01a90c71016a7361fb5532ed1`, so the drawer refetches models/groups when opened.
  - Integrated the CC Switch model selector fix from `9bc1a53dea0d9e5c9e6f165d3bd8a681fd925fc1`, keeping `CC Switch` as an untranslated product name.
  - Integrated the DataTable text/badge overflow fixes from `3c1bb0a7d3e3b4039dd1caf2220f10967587d841`, including shared truncated/badge cell wrappers and affected list-table columns.
- Notes:
  - Preserved OmniRouters custom model-marketplace labels, Sora/audio pricing, wallet/payment display, mail settings, tickets, profile display, OAuth icon URL behavior, task-log model display, and Codex OAuth surfaces.
  - Kept the local API info settings state/save flow while applying only the upstream table overflow display wrappers there.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-13

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `4ca47ee236fd5f09ec71d732fbe3d4270f03bec3`
- Upstream `main` reviewed through: `51475c8062e53d4f731ce9e5f7e6c8ea9ce77cb9`
- Local integration scope:
  - Integrated upstream OpenAI Images API streaming relay and image edit support from `d2576ddcd31ff752c30b54d1781e802e4021f824` plus the follow-up relay split/governance alignment from `59a93cf5c7bb4f7e428e36bfaa2458b474c281a3`.
  - Integrated channel search debounce and IME-composition handling from `30d3a3a5f7036a005cf2938a66eed5e7606bf76a`.
  - Integrated Kimi K2.6 temperature normalization from `867d8acfc3cb001cc560869bd52b9c1c21cff99a`.
  - Integrated upstream DataTable rendering/pinned-column refactor from `6f415428d3e6ac7d136f44808fc76e0f3aebab1e` and the layout/badge display follow-up from `27b2b2c4b95536fb832b9e9059ab00ec79d7e5d9`.
  - Integrated deleted-user status filtering from `1507229238f08836673c8b4a7138b1d21634b155`, adapted to the current pre-DataTable-refactor table implementation.
  - Integrated deployment-settings lazy fetch from `51475c8062e53d4f731ce9e5f7e6c8ea9ce77cb9`, keeping the local models page layout while moving deployment settings requests into the deployments-only section.
  - Integrated localized security audit logs from `d0c4305a16d168e4e3863cae36ba17b91974af14`, preserving local pricing refresh behavior and adding structured operation/login audit display.
- Deferred:
  - Deferred upstream `1292b8b2d5e90480521d45af05ff0e8b38a199f6` Codex channel update because it removes Codex OAuth surfaces that require product confirmation here.
- Notes:
  - Preserved OmniRouters Codex OAuth surfaces, model marketplace New/discount/promotion badges, Sora/audio pricing, wallet/payment display, mail settings, tickets, profile display, deleted-user filtering, deployment-settings lazy fetch, and OAuth icon URL behavior while adopting the upstream DataTable structure.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-07

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `32805849d683fb3347650173932d4f1f4ac613b4`
- Upstream `main` reviewed through: `4ca47ee236fd5f09ec71d732fbe3d4270f03bec3`
- Local integration scope:
  - Integrated mobile usage-log cost badge alignment while preserving the existing local row-data guard.
  - Integrated multiselect combobox theme-aware popover styling and six-decimal model-pricing editor steps.
  - Integrated public pricing/ranking hero copy simplification.
  - Integrated the shared default-frontend dialog wrapper component and the broad dialog sizing/footer migration across the default frontend.
  - Integrated the model-pricing mode tab placement improvement.
  - Manually integrated the model-pricing visual editor draft-save fix so page-level "Save model prices" first commits the open editor draft.
  - Integrated the full visual model-pricing module split, model-pricing snapshot/table-column extraction, and reusable JSON code editor migration.
  - Preserved OmniRouters Sora per-request pricing and fixed per-request `audio_generation` surcharge editing across visual editing, JSON editing, draft detection, deletion, and batch-copy flows.
- Deferred or skipped:
  - Skipped upstream `b5331936` profile user-id badge because OmniRouters already shows username, ID, user group, and role in a richer profile metadata line.
- Notes:
  - Preserved OmniRouters wallet/payment display, mail settings, ticket routes, profile display, OAuth icon URL support, subscription purchase behavior, fetch-model redirect-source filtering, and local model marketplace behavior.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-05

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `7aaa5332657e00fe801a2a7dd8b421e4ce4c842c`
- Upstream `main` synced through: `32805849d683fb3347650173932d4f1f4ac613b4`
- Local integration scope:
  - Integrated issue-template refinements, relay idle connection timeout configuration, and stream scanner buffer reuse in channel handlers.
  - Integrated Dify remote-image file pointer initialization, GLM Anthropic-compatible non-chunked relay behavior, and narrower OpenAI o-series adaptation.
  - Integrated video task lookup model resolution for `GET /v1/video/generations/:task_id`.
  - Integrated anonymous request body limiting for unauthenticated write callbacks and auth flows.
  - Integrated configurable channel-affinity retention when a previously affined channel becomes disabled or unusable.
  - Integrated classic quota amount display using configured exchange-rate conversion.
  - Reviewed `b0ac0429` usage-log mobile-card TypeScript fix; the same `created_at` row-data guard was already present locally.
- Notes:
  - Corrected the previous `7aaa5332` full-hash record from an invalid hash to `7aaa5332657e00fe801a2a7dd8b421e4ce4c842c`.
  - Preserved OmniRouters wallet corporate-transfer display, payment fee/currency handling, mail settings, ticket routes, profile display, OAuth icon support, Sora/audio pricing, and local model marketplace display behavior.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-06-02

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `0c7aceb8319b2fdc67e7eb65773c30ac87174d3f`
- Upstream `main` synced through: `7aaa5332657e00fe801a2a7dd8b421e4ce4c842c`
- Local integration scope:
  - Integrated model-marketplace custom model icon display while preserving OmniRouters model card badges, pricing labels, Sora/audio pricing, and status display customizations.
  - Integrated frontend workspace dependency centralization with a shared `web/package.json` and root `web/bun.lock`.
  - Integrated classic frontend Rsbuild support and updated Docker/release/make build paths to install from the shared `web` workspace.
  - Integrated classic React 19 Semi adapter injection.
  - Integrated channel drawer advanced-settings error detection, while keeping model-mapping errors from auto-expanding the advanced section.
- Notes:
  - Preserved OmniRouters classic login/register `AuthShell` visual layout instead of reverting those pages to the upstream plain wrapper.
  - Preserved OmniRouters wallet corporate-transfer display, payment fee/currency handling, mail settings, OAuth icon URL support, ticket navigation, task-log model column, profile display tweaks, and local model marketplace display behavior.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-31

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `5b86ce0d7001df96bb0f7d32446926c030addf6f`
- Upstream `main` synced through: `0c7aceb8319b2fdc67e7eb65773c30ac87174d3f`
- Local integration scope:
  - Integrated Claude Opus 4.8 support across Claude, Bedrock, Vertex, default model ratios, and cache ratios.
  - Integrated admin log ordering/index fixes for `created_at` composite index usage.
  - Integrated subscription plan balance-redemption toggle while preserving the local decision to exclude paid-feature compliance locks.
  - Integrated default frontend form-validation focus behavior and API key custom `cc-switch` name persistence fix.
  - Integrated classic frontend Axios patch update and Playwright MCP artifact ignore rule.
- Notes:
  - Preserved OmniRouters wallet corporate-transfer display, payment fee/currency handling, Sora/audio pricing, mail settings, OAuth icon URL support, login-page layout/header behavior, ticket feedback routing, task-log model column, model marketplace labels, and profile display tweaks.
  - Skipped upstream merge commit `e8c836d7` because its non-merge contents were covered by `63ead2bf` and `e79cee1e`.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-27

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `5bc4c748139029a8856191d5820f7aff90c5ae3d`
- Upstream `main` synced through: `5b86ce0d7001df96bb0f7d32446926c030addf6f`
- Local integration scope:
  - Integrated system-settings save detection fixes for dotted option keys and safer numeric inputs.
  - Integrated the `simple-large` theme preset, `xl` font scale, and related usage-log/channel badge cleanup.
  - Integrated channel and usage-log UI improvements, including the responsive mobile log card.
  - Integrated exact log filtering behavior for usage/token log filters unless `%` is explicitly supplied.
  - Integrated batch update optimization that combines user quota, used quota, and request-count writes.
- Notes:
  - Preserved OmniRouters corporate-transfer payment settings, OAuth icon URL support, Telegram login icon display, task-log model column, Sora/audio pricing, mail settings, wallet fee/currency display, and model marketplace status bars.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-26

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `583da45296eda8a9950a346055997e53cb8a7e1e`
- Upstream `main` reviewed through: `5bc4c748139029a8856191d5820f7aff90c5ae3d`
- Local integration scope:
  - Integrated relay/backend fixes for image quality handling, oversized upstream error log truncation, Claude/Gemini tool-call conversion, and channel test user IDs.
  - Integrated default-frontend fixes for API-key search pagination, duplicate channel toast handling, badge sizing/colors, usage-log spacing/typography, chart dark-mode readability, and default-theme font fallback.
  - Integrated Anthropic theme preset and font customization while keeping the default preset on sans.
  - Integrated Waffo payment settings save-flow consolidation while preserving OmniRouters corporate-transfer settings and excluding paid-feature compliance confirmation.
  - Integrated subscription purchases with wallet balance, without adding the upstream compliance-gate check.
  - Integrated the modular channel create/edit drawer refactor, model-mapping editor improvements, and Base UI multi-select follow-up.
- Deferred:
  - `51ca897cf4136bb2ecff7b69ef66bc6a778ff661` home hero redesign remains intentionally deferred.
- Notes:
  - Preserved OmniRouters wallet corporate-transfer display, payment fee/currency handling, Sora/audio pricing, mail settings, OAuth icon URL support, login-page layout/header behavior, ticket navigation, task-log model column, and model marketplace labels.
  - The `33608826` hero-file formatting conflict was resolved by keeping the local hero because the upstream home hero redesign is still deferred.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-25

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `b9bc6f0e21fb3b87267475912fc7c31fa0494d6e`
- Upstream `main` synced through: `49bc3a1175fd28726bc62596cb321b546ed02e95`
- Local integration scope:
  - Integrated upstream relay memory-residency reduction for large base64 request bodies, including byte-based param override processing and disk-backed outbound JSON bodies.
  - Integrated Gemini response content assembly optimizations for large inline media payloads.
  - Integrated multi-key channel status cache handling so auto-disabled channels are evicted/re-enabled correctly when individual keys change.
  - Integrated Waffo Pancake webhook trade number handling using `OrderMerchantExternalID`, including session creation, webhook dispatch, subscription handling, and tests.
  - Integrated the upstream classic-frontend hiding of Waffo Pancake payment settings.
- Notes:
  - Preserved the local decision to exclude paid-feature compliance confirmation and avoided adding payment/reward locks.
  - Preserved OmniRouters wallet, corporate-transfer, Sora/audio pricing, mail settings, OAuth icon URL, login header, ticket workspace, and model marketplace customizations.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

### Partial follow-up from upstream `b302be30e3fd1e548d47a6add7ea2eedfd3ca6c0`

- Integrated low-risk fixes from the upstream v1 feedback batch:
  - Channel copy now inserts the cloned channel directly so the response includes the new ID.
  - `/api/status` exposes `password_login_enabled`, and the new login form respects it without changing the login page layout.
  - User search supports server-side `role` and `status` filters, with matching default-frontend query parameters.
- The rest of `b302be30` remains selectively deferred where it introduces unrelated frontend-cache behavior or paid-feature compliance locks.

### Large frontend refactor follow-up through upstream `583da45296eda8a9950a346055997e53cb8a7e1e`

- Integrated upstream frontend restructuring commits:
  - `92a0959448751d858c42f749b46be6a69820998b` drill-in sidebar/navigation refactor.
  - `b08febaa3c41b7ea1da5118744f661073a585ba5` compact system-settings layout refactor.
  - `88437a18691ad13687f1aad073b4e67b93ab90c0` default frontend dependency refresh.
  - `583da45296eda8a9950a346055997e53cb8a7e1e` usage-log filter responsiveness/mobile UX refactor and build metadata helper.
- Notes:
  - Preserved OmniRouters admin Email Settings as a standalone admin entry rather than moving SMTP back under System Settings.
  - Preserved wallet corporate transfer display, payment fee/currency handling, Sora/audio pricing, OAuth icon URL support, login-page custom layout/header behavior, ticket navigation, and model marketplace labels.
  - Excluded upstream paid-feature compliance confirmation and payment/reward locks by product decision.
  - Did not import the `initializeFrontendCache` call from the unselected remainder of `b302be30`, so no missing `frontend-cache` dependency is introduced.

## 2026-05-22

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `2d1ca1538457869c8fbb650c02df628b6d943e5e`
- Upstream `main` synced through: `b9bc6f0e21fb3b87267475912fc7c31fa0494d6e`
- Local integration scope:
  - Integrated upstream performance metric active-group handling, request metadata extraction, route-link cleanup, and model `owned_by` resolution from active channels.
  - Integrated channel-test UX updates and normalized model pricing display formatting.
  - Integrated Turnstile handling on the new sign-up page.
  - Integrated Waffo Pancake wallet top-up and subscription payment support, including admin store/product binding and subscription-plan product IDs.
  - Integrated the upstream usage-log filtering revert.
- Notes:
  - Preserved the local decision to exclude paid-feature compliance confirmation and avoided adding payment/reward locks.
  - Preserved OmniRouters wallet corporate-transfer display, fee/currency handling, Sora/audio pricing, mail settings, OAuth icon URL support, login header, ticket workspace, and model marketplace custom labels.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-19

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `f69ceb6967901d3939f69d6467d9929ab41d8eae`
- Upstream `main` synced through: `2d1ca1538457869c8fbb650c02df628b6d943e5e`
- Local integration scope:
  - Integrated upstream auth fixes for registration visibility, affiliate payload field naming, forgot/reset password submission, and reset-confirm translations.
  - Integrated user/admin handling fixes for user deletion errors, create-user password validation, role-management checks, and sensitive access token JSON hiding.
  - Integrated default frontend fixes for wallet dark-mode preset selection, model detail tabs, table filter popover width, model-card pagination labels, API key drawer save handling, and API info color dots/save result handling.
  - Integrated upstream dashboard content visibility handling so overview panels respect the status switches.
  - Integrated upstream param override audit expansion for sensitive request body fields and log detail display.
  - Integrated upstream analytics placeholders and debug logging lazy-formatting cleanup.
- Notes:
  - Upstream commits were selectively integrated because local OmniRouters auth, wallet, pricing, i18n, and system-settings customizations touch the same files.
  - Preserved local wallet corporate transfer display, Sora/audio pricing, mail settings, OAuth icon URL support, and model marketplace custom labels.

## 2026-05-17

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `18282e610ddf3c8c39732fe84e50ded2cf6dcc7f`
- Upstream `main` synced through: `f69ceb6967901d3939f69d6467d9929ab41d8eae`
- Local integration scope:
  - Integrated `faa0f142` performance metric upsert column qualification.
  - Integrated `3caa6e46` default frontend batch fixes, including table truncation, channel fetch/edit UI, log columns, and wallet affiliate copy behavior.
  - Integrated `8f9ee9ba`, `554defe4`, `132d7b9f`, and `2d968c3e` channel remark clearing, usage-log filtering, and group-filtered channel list fixes.
  - Integrated `8a10dedb` unlimited API key quota validation handling.
  - Integrated `6f8668e4` public header navigation access control and middleware tests.
  - Integrated `68830e60` channel affinity `request_header` key source support.
  - Integrated `f69ceb69` new UI language and copy fixes.
- Notes:
  - Preserved OmniRouters external homepage/about iframe scroll handling while adding upstream public navigation auth prompts and visibility filtering.
  - Preserved OmniRouters login legal text translations and email settings / marketing email locale keys while accepting upstream i18n helper and locale updates.
  - Preserved local wallet corporate transfer display, model marketplace Sora pricing, discount badges, mail settings, and OAuth icon URL support.

## 2026-05-14

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `aa56667b8f233958aec0f593b3960c04230de6d3`
- Upstream `main` reviewed through: `18282e610ddf3c8c39732fe84e50ded2cf6dcc7f`
- Local integration scope:
  - Integrated `3e588b4d` electron lockfile `ip-address` dev dependency update.
  - Integrated `51b5cbe1` default frontend combobox focus filtering fix.
  - Integrated `18282e61` classic frontend `bun.lock` axios `1.15.2` alignment.
- Deferred:
  - `0526a226` paid-feature compliance confirmation was intentionally not integrated by product decision.

## 2026-05-13

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `543cc64ea3805a3f2291b86525ad83771cb61423`
- Upstream `main` reviewed and synced through: `aa56667b8f233958aec0f593b3960c04230de6d3`
- Local integration scope:
  - Integrated default frontend regression fixes from `ba474393`, `2b89989f`, `fde2cac9`, and `469d3747`.
  - Integrated performance metrics handling/UI updates from `19fc384e` and `03d53732`.
  - Integrated user-group ratio display fix from `7fe896d2`.
  - Integrated classic dependency/resource refresh from `3856b9d2` and `428e3d91` where it applies to the current tree.
  - Integrated upstream request ID tracking and response-header protection from `aa56667b`.
- Skipped or equivalent:
  - `5fa103fa` was already equivalent for `THIRD-PARTY-LICENSES.md`; this sync still kept the new frontend `node_modules`/`dist` Docker ignores.
  - `3057f04a` had no file delta against this branch.
  - Merge commit `a720064d` was reviewed but not replayed as a merge object.
- Notes:
  - Kept the local absence of `README.en.md` and `web/classic/src/i18n/locales/zh.json`.
  - Preserved local OmniRouters customizations around model marketplace pricing, mail settings, external page header behavior, and top-up notification templates.
  - Quota notification top-up links now use the upstream `PaymentReturnURL` helper while retaining the local remaining-quota email values.

## 2026-05-10

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `a7475a1e67ff0d5a46c683f3c24430cf83d25f50`
- Upstream `main` synced through: `543cc64ea3805a3f2291b86525ad83771cb61423`
- Local integration commits:
  - `f2226194` `✨ feat: Add model performance metrics to dashboard`
  - `60a65e2b` `🎨 fix(theme): align UI controls with global radius tokens`
  - `944eca94` `feat: add DeepChat deeplink support (#4668)`
  - `6acdb666` `⚖️ chore(web/default): add reusable copyright header tooling`
  - `c0f3c18a` `feat(licenses): add LICENSE, NOTICE, and THIRD-PARTY-LICENSES files to Docker images`
- Notes:
  - The copyright-header commit was conflict-resolved in local OmniRouters-modified files so model marketplace, Sora pricing, and email settings customizations remain intact.
  - `bin/sync-upstream.ps1` remains an untracked local helper and was not included.

## 2026-05-07 (theme follow-up)

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Upstream `main` synced through: `a7475a1e67ff0d5a46c683f3c24430cf83d25f50`
- Previous upstream sync point: `415d21d07100fbf767255cecde6e5c48752daa35`
- Local integration scope:
  - Integrated the upstream theme-token and preset alignment across the default frontend.
  - Updated status badges, copy/group badges, sidebar, and AI element UI helpers to use the new theme palette behavior.
  - Synced dashboard chart and color utilities so overview/model/user charts follow the new preset-aware colors.
- Notes:
  - This upstream commit is UI-only and does not interfere with the local Sora pricing or model marketplace changes currently in progress.

## 2026-05-07 (follow-up)

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Upstream `main` synced through: `415d21d07100fbf767255cecde6e5c48752daa35`
- Local integration commits:
  - `ce108dc6e756598c121d40dc527d06e9314e52f8` `♻️ refactor(layout): rename workspace switcher to system brand`
  - `c4a9a313277517e7495c750525200abb545c31b3` `✨ feat(default): redesign dashboard overview`
- Notes:
  - `abc255dd6dfb08fddefd531f984048b554bbd437` was empty on this branch because the equivalent `SectionPageLayout` description-slot behavior was already aligned.
  - `415d21d0` introduces `system-brand.tsx`, removes `workspace-switcher.tsx`, and churns related layout i18n keys.
  - `a7d019e3` is the larger default-dashboard refresh, touching overview panels, stat cards, filters, and system-settings routing.
  - These upstream changes are now synced into OmniRouters main.

## 2026-05-07

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `38a3314b9b7ba504773056c8408d5072da3a3aff`
- Synced through upstream `main`: `e8cfb546fa7e1d5bf266c5998181c0021826e045`
- Local integration branch: `codex/direct-main-upstream-sync`
- Local integration scope:
  - Integrated upstream `d98f0e8ac3d31bdbc22afd234e7428b4b6a91d45` through `e8cfb546fa7e1d5bf266c5998181c0021826e045`.
  - Integrated the Base UI Select items API migration across the default frontend.
  - Integrated model performance summary APIs and model square performance badges.
  - Preserved local OmniRouters model marketplace NEW, discount, and promotion badges while adding upstream performance badges.
- Notes:
  - Upstream commits were cherry-picked and conflict-resolved to preserve local OmniRouters customizations.

## 2026-05-06

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream sync point: `dac55f0fdeb16bbbc2bdc472bda14e60431f3845`
- Synced through upstream `main`: `38a3314b9b7ba504773056c8408d5072da3a3aff`
- Local integration branch: `codex/direct-main-upstream-sync`
- Local integration scope:
  - Integrated upstream `8b2b03d2761f08195a35b9a71c82f96b2f3b2ea7` through `38a3314b9b7ba504773056c8408d5072da3a3aff`.
  - Integrated the Base UI/default frontend overhaul, model performance metrics, real rankings data, channel table server-side sorting, subscription payment display fixes, billing settings form improvements, `topup_link` API relocation, and OpenAI image edit reference field preservation.
  - Preserved local OmniRouters customizations for the classic auth shell, model marketplace NEW/discount badges, mail settings templates, marketing email sending, top-up success email notifications, and payment fee-rate display.
- Notes:
  - Upstream commits were cherry-picked and conflict-resolved to preserve local OmniRouters customizations.

## 2026-04-30

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- V1 migration branch: `codex/migrate-upstream-v1`
- Synced through upstream `main`: `dac55f0fdeb16bbbc2bdc472bda14e60431f3845`
- Local integration scope:
  - Integrated the v1.0 frontend migration line and subsequent default/classic frontend fixes.
  - Integrated Vertex custom `base_url` gateway-prefix handling.
  - Integrated tiered billing display fixes, including UTF-8 Base64 decoding and normalized tier-label matching.
  - Integrated the classic frontend switch back to the default frontend.
- Notes:
  - Upstream commits were cherry-picked and conflict-resolved to preserve local OmniRouters customizations.
  - `ghcr.io/1412212638/omnirouters:v1-ui-test` is used as the test image tag for this branch.

## 2026-04-28

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Upstream `main` reviewed through: `df14a0bf18917feaa667c250aa24704fd0c7c932`
- Local integration scope:
  - Integrated upstream `02aacb38a2523411df93077cd52c2ddccdb86560` user `created_at` / `last_login_at` tracking.
  - Integrated upstream `4e93148d9ee80ab27a334f262908a71b9f90912d` config map replacement fix.
  - Integrated upstream `bee339d279ccecbf8c8a89e14ddbbd902f78bd5d` tiered billing ratio/price fallback serialization fix.
  - Integrated upstream `9f8a4ec05010da20704c1b55aa8b9af5630df72e` tiered billing cache-price display fix.
- Deferred:
  - Upstream `a42b397607780bb0f2dbc851ae0c01043244691d` v1.0 frontend migration (`web/default` + `web/classic`) remains under evaluation.
  - Upstream CI/README-only commits were reviewed but not integrated because they do not affect runtime behavior here.

## 2026-04-27

- Upstream repository: `https://github.com/QuantumNous/new-api.git`
- Previous upstream baseline: `02aacb38`
- Synced through upstream `main`: `e36d191c2e31d31d0a7b8da51da1dcb93f63f681`
- Local integration commit: `477717f71cba8221f0ab8c212fe1e024d852dc69`
- Local branch pushed: `main`
- Notes:
  - Integrated the relevant upstream changes after `02aacb38` through `e36d191c2e31d31d0a7b8da51da1dcb93f63f681`.
  - The upstream commits were adapted into this repository as a local integration commit, not merged as upstream commit objects.

## 2026-12-08 - Add personal device, scoped token and audit controls

- Local feature based on the reviewed upstream account-security flow and current dashboard session/audit APIs. The default frontend profile now lists login sessions, supports signing out a device or all other devices, and manages separately named, expiring panel access tokens with four narrowly scoped grants for personal usage, personal API-key listing, personal API-key management, and full key reveal. Full credential text appears once after creation. The prior single user access token remains available until individually revoked, and its bearer-prefixed historical audit fingerprint remains searchable.
- Added a personal audit route and server-side owner restriction, credential-specific filtering, client software metadata, and API-key target/change summaries. Scoped panel tokens are denied organization-selected contexts, sessions, admin routes, and ungranted scopes.
- Added My audit log below Profile in the personal workspace's Account & Support sidebar group. It follows Profile sidebar visibility and keeps the profile and per-token shortcuts. Verified navigation and loading the signed-in user's audit data in Chrome at 1366px and 390px on the local preview.
- Renamed the overview entry and dashboard heading to Platform Overview, and the personal audit entry, heading and profile shortcut to Audit Logs across the seven default frontend locales. The token-specific activity heading and the owner-scoped route remain intact. Updated dashboard skeleton keys and the type-only import to pass targeted lint.
- Refined the root-only organization directory in the default frontend. Search reports the matching organization count, with distinct empty and no-match states. Responsive linked rows show identity, ownership, balance and status; the detail header shows usage, request count and creation time. Existing API pagination, tab loading and reason-based moderation are preserved. Verified production build, typecheck, targeted lint and local Chrome list/search/reset/detail/tab/moderation-dialog flows at 1366px and 390px.
- Replaced separate action and target columns in both audit views with a localized event summary and recorded change labels. Defaulted the administrator view to all recorded requests. Rendered existing action templates and mapped control-plane routes covering accounts, organizations, support, finance, model and channel management, subscriptions, plugins, and configuration. Unrecognized requests retain their recorded method/route. Added allowlisted business IDs, specific moderation and invoice commands, ticket and organization creation IDs, and reusable editable-key diffs with sensitive list values redacted. Preserved actor scoping, status and technical details. Verified typecheck, build, targeted lint, four audit UI regressions, Go audit middleware and organization moderation tests, and real local Chrome admin/personal audit events. Historical metadata gaps persist.
- Local source only. Verified default frontend production build and typecheck, targeted lint, existing audit UI tests (3 passed), Chrome Chinese UI flow for login, token creation/one-time display, token-scoped audit and revocation, and isolated SQLite HTTP acceptance covering session ownership/revocation, grants, expiry, key secrecy, audit views and filtering. The broad controller test package is blocked by unrelated pre-existing missing test symbols. Broad middleware/model suites also contain unrelated pre-existing failures, including CORS trusted-origin setup and duplicate SQLite fixture affiliate codes. No production deployment or cross-database verification.
- Feature commit `857591cb0` (`Add account security controls and platform audit events`) pushed to `origin/main` on 2026-12-08.

## 2026-12-08 - Compact the usage-log token column

- Local UI adjustment based on the production screenshot. The default common usage-log table and mobile cards keep the token badge above a single ownership/group/ratio line. Long fields truncate individually and expose their displayed values on hover. Existing organization links, visibility checks and sensitive-data masking are preserved.
- Verified default frontend typecheck, targeted lint and production build. Confirmed two-line layout, link destination and truncation with standard and long fixture names in local Chrome at 1366px and 390px. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-08 - Show organization top-ups in payer history

- Payer order history and personal usage logs expose the payer's own organization orders and top-up events. The administrative funding detail reads settled organizational top-up transactions alongside personal entries, paginates the combined result and matches paid amounts by order, payer and wallet. The default frontend identifies the credited wallet. Personal balance, cumulative funding, invoice eligibility, callback settlement and organization usage visibility retain their accounting scopes.
- Verified five provider callback regressions, order history isolation/search/pagination, organization usage isolation, targeted funding controller tests, default frontend typecheck, changed-file lint and production build. Tested three rendered views plus repeated completion against a separate local SQLite preview. The full controller test package has unrelated missing test symbols and wallet-wide lint reports existing diagnostics in other files. MySQL, PostgreSQL and production were not exercised. Included in the source commit named "Improve organization management and configure sign-in media" for push to origin/main.

## 2026-12-09 - Preview API-key selection in Studio

- Local preview support for the Studio API-key selector. The mock API now returns demo personal or organization keys according to workspace scope and provides the groups/models needed to render the chat Studio. The selected-key control displays the key name instead of its internal ID.
- Source files: `web/default/mock/server.mjs` and `web/default/src/features/studio-key/studio-key-selector.tsx`.
- Validation: default frontend typecheck and `git diff --check` passed. Opened the signed-in chat Studio in the local mock preview and confirmed the demo key is selectable and the composer becomes enabled. Mock API and frontend development servers are running locally. Real backend/API-key integration was not exercised in this preview.
- Local source only. No commit or push.

## 2026-12-09 - Place Studio key selection with request controls

- Moved the API-key picker from the page header into the prompt composer controls for chat and image Studio. The selected key is now a compact control beside model/group selection, with a separate key-management shortcut. Loading, failure/retry, and no-key guidance remain available in the same composer area.
- Source files: `web/default/src/features/studio-key/studio-key-selector.tsx`, `web/default/src/features/playground/components/input/playground-input.tsx`, `web/default/src/features/playground/components/input/playground-input-controls.tsx`, `web/default/src/features/playground/index.tsx`, and `web/default/src/features/image-playground/index.tsx`.
- Validation: default frontend typecheck and `git diff --check` passed. Verified the updated chat composer in the local browser and inspected the image composer layout. The chat Studio remains open at localhost for user review.
- Local source only. No commit or push.

## 2026-12-09 - Match the Studio key picker to existing popovers

- Replaced the native-looking key select menu with the shared Base UI popover used by Studio parameter controls. The menu opens above the lower-left key icon when space requires it, uses a compact header and clear key rows, and marks the selected key with a check. The separate management shortcut remains removed.
- Source file: `web/default/src/features/studio-key/studio-key-selector.tsx`.
- Validation: default frontend typecheck, scoped Oxlint and `git diff --check` passed. Opened the picker in local image Studio and visually confirmed its size, placement and key selection state. Local mock API and preview remain running. No commit or push.

## 2026-12-09 - Use consistent dropdowns and neutral organization surfaces

- Local UI refinement from user feedback. Reimplemented the shared `NativeSelect` wrapper with existing Base UI Select primitives so organization, ticket, audit, profile, payment-settings, and WeChat menu controls use the same keyboard-accessible popup and selection styling. Preserved controlled values, change callbacks, disabled options, labels and form names. Converted the remaining raw WeChat menu `<select>` to the shared wrapper.
- Removed decorative teal gradients and icon fills from organization workspace and administrator directory headers/cards. Tabs, balance cards, metric icons and pricing labels now use neutral theme colors. Semantic status colors remain.
- Source files: `web/default/src/components/ui/native-select.tsx`, `web/default/src/features/system-settings/auth/wechat-official-menu-editor.tsx`, and organization UI components.
- Validation: default frontend typecheck, production build, changed-file Oxlint and `git diff --check` passed. The full lint script reports existing diagnostics in unrelated files. Verified the shared dropdown opens with selectable rows in the local mock browser. No commit or push.

## 2026-12-10 - Restore model multiplier previews when editing a demo key

- Local preview fix in `web/default/mock/server.mjs`. Added authenticated reads for key details scoped to the active workspace and for Auto routing groups. Detail views use the masked key representation and retain saved form fields.
- The default key drawer shows searchable available models with group, model and effective multipliers. Its solid scrolling table header and removal of the price column affect display only. Production key management and billing logic are unchanged.
- Verified Node syntax, successful detail, Auto group and pricing responses through the local frontend proxy, and the edit drawer for Studio · Default showing 30 models. Local mock data only. Uncommitted and unpushed.
## 2026-12-10 - Add Vidu one-click AI-MV models and catalog pricing preview

- Local feature work: registered the public aliases `agent-mv-1.0` and `agent-mv-2.0` in the Vidu task plugin, added their one-click creation request paths and model-specific pricing usage profiles. The default catalog mock now contains both models with per-second tiers derived from the supplied ¥0.03125 per credit, including resolution, lip-sync, and premium-mode differences. The model detail view expands all eight premium mode/resolution combinations through the existing task pricing UI. The mock currency conversion is configured to preserve the requested 1 USD = 1 CNY display.
- Preserved: existing Vidu model routes and pricing schemas, shared task pricing editor and catalog display behavior, and the user's unrelated `public-header.tsx` change and untracked deployment documents.
- Validation: plugin/mock JavaScript syntax checks, focused plugin smoke checks for both AI-MV routes and task-ID parsing, 27 pricing library tests, frontend typecheck, and the default frontend production build passed. Local mock API and frontend servers are running, and the premium model detail page was checked in the browser. No paid request to Vidu or production deployment was performed. The official completion-credit behavior has not been exercised against a live task.
- Follow-up display correction: task pricing conditions now place resolution fields before feature options, preserving the relative order of all other conditions. Added a regression test for the Chinese AI-MV display format (`输出分辨率: 1080p · 对口型: 是`), covering both model detail pricing tables through the shared renderer.
- Result: no local commit; not pushed.

## 2026-12-10 - Unify public header presentation

- Local UI correction: public pages now share the model-square header's full-width solid background, compact height, logo spacing, navigation typography and responsive breakpoint. Fixed versus sticky positioning remains controlled by the existing page prop. Removed the scroll-triggered floating-pill transition so the public header does not change shape between pages or while scrolling. The authenticated app header now shares the same solid background and bottom divider while retaining its workspace controls.
- Preserved: all page content layout, navigation behavior, and the existing dark-mode logo adjustment in `public-header.tsx`.
- Also included the completed local catalog preview adjustment that makes the mock Claude 4 Opus model available to the default and premium groups.
- Validation: `bun run build:check` and targeted Oxlint for both header components passed during development. The local preview was checked on the model plaza and `agent-mv-2.0` detail page. Release checks include default frontend typecheck, the two header lint checks and mock server syntax.
- Release commit titled `fix: unify default frontend headers`, prepared for the operator-requested push to origin/main. Production rollout is managed separately.

## 2026-12-10 - Add one-shot Vidu narrated-drama models

- Local feature work in the existing Vidu task plugin. Registered `agent-explain-comic-1.0` and `agent-short-play-1.0` with request validation, Vidu task submission, per-task polling, final-video artifact proxying, and completion-credit capture. Both use the existing Vidu channel credential and `Token` authorization header. The short-play docs' cURL example uses `Token`, while its header table says `Bearer`.
- Added model-specific usage facts for script character count, resolution, aspect ratio, quality, and optional short-play duration. Script character count is bounded at 20,000,000 before it can enter billing facts, and the serialized provider request is capped at 20 MiB. The public operation ends with one final video. No shot rerender or recomposition endpoints were added.
- Preserved existing Vidu model aliases, AI-MV request conversion and pricing profiles, and all unrelated working-tree changes.
- Validation: Node syntax check and direct plugin-hook smoke checks passed for both submit URLs, shared credentials, metadata-based requests, task-ID handling, per-task polling, final-video extraction and limit rejection. Added Go plugin regression tests, but could not run them because this workspace has no Go executable. No paid request to Vidu or production deployment was performed.
- Sources: [Vidu narrated-drama API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/one-click-narrated-drama), [Vidu short-play API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/short-play), [Vidu task plugin](../plugins/tasks/vidu/plugin.js), and [plugin regression tests](../plugins/vidu_narrative_test.go).
- Result: local source only; no commit or push.

## 2026-12-10 - Document Vidu model request parameters

- Added `docs/vidu-model-parameters.md` for `agent-mv-1.0`, `agent-mv-2.0`, `agent-explain-comic-1.0`, and `agent-short-play-1.0`. It records public request fields, gateway defaults and validation bounds, field semantics, representative JSON bodies, Responses API input handling, task polling paths, and the distinction between the user's OmniRouters API Key and the Vidu channel credential.
- Preserved all plugin/runtime behavior and existing route contracts. Added no code or configuration changes.
- Validation: compared documented fields and limits with `plugins/tasks/vidu/plugin.js`, route registration in `router/video-router.go` and `router/task-plugin-protocol-router.go`, and the Responses request decoder. Checked Markdown structure and JSON example syntax. No live Vidu request or Go test was needed for this documentation-only change. Official Vidu references are included in the document.
- Result: local documentation only; no commit or push.

## 2026-12-10 - Add Vidu solution pricing to parameter guide

- Updated `docs/vidu-model-parameters.md` with the user-provided Vidu pricing-page evidence. Recorded per-output-second rates for standard and high quality, and the listed storyboard-editing and final-video-recomposition charges. Clarified that the current gateway plugin does not expose those separate edit operations and its current billing facts do not contain actual output seconds. Short-play `duration` is the requested duration, with zero meaning automatic planning. The plugin captures upstream `credits`, but the model-specific billing schema does not currently expose it as a selectable pricing fact.
- Preserved plugin code and billing behavior. No pricing configuration or runtime code was changed.
- Validation: compared the added price table with the user's screenshot and the official pricing page reference; cross-checked the settlement limitation against `plugins/tasks/vidu/plugin.js`. Documentation-only change. No live generation or billing test was run.
- Result: local documentation only; no commit or push.

## 2026-12-10 - Settle Vidu narrative models from actual credits

- Local feature work: `agent-explain-comic-1.0` and `agent-short-play-1.0` now reserve against estimated billable seconds and settle against the actual Vidu `credits` returned on task completion. The frozen task resolution selects the conversion rate: explain comic uses 20/25 credits per second for 720p/1080p, and short play uses 28/58. Completion usage preserves credits, a marker distinguishing Vidu-reported actual credits from the reservation estimate, and calculated billable seconds in the task billing snapshot/log. The accepted quality value is bound to resolution so upstream quality matches the configured rate.
- Admin pricing uses the existing task usage pricing editor with two resolution rows and site-currency price per second. Existing model plaza/detail price rendering therefore keeps the same customer-facing currency and per-second unit. Only the two narrative model profiles changed; existing Vidu models retain their default usage schema and billing behavior.
- Pre-consume uses requested duration for fixed-duration short plays. Automatic short plays and explain comic use a capped 400-character/minute estimate, then reconcile to actual credits after successful completion. If valid credits are absent, the reserved estimate is retained under the existing expression-settlement behavior.
- Updated the Vidu parameter guide, project maintenance memory and regression tests. Preserved unrelated working-tree changes and existing video/MV plugin behavior.
- Validation: Node syntax check and direct plugin-hook checks passed for all four model/resolution credit rates, reservation estimation and quality/resolution validation. The generated pricing expression was evaluated at both resolution tiers; the task plugin metadata and pricing editor test files passed (9 and 4 tests). Frontend typecheck and targeted Oxlint passed. `go test ./plugins -run TestViduNarrative -count=1` could not run because Go is not installed. No live paid Vidu request or production deployment was performed.
- Sources: [Vidu short-play API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/short-play), user-provided Vidu price-page screenshot and [implementation](../plugins/tasks/vidu/plugin.js).
- Result: local source only; no commit or push.

## 2026-12-10 - Keep Vidu credits out of customer usage logs

- Customer-visible Vidu narrative usage facts and log content now omit upstream `credits` and the `credits_actual` marker. The full facts remain under `admin_info.vidu_usage_facts` for administrator reconciliation. This is limited to `agent-explain-comic-1.0` and `agent-short-play-1.0`.
- Preserved the customer-visible billable seconds, resolution and other useful request facts. Other task models retain their existing log fields and behavior.
- Validation: added service regression tests for submit-time and persisted task log projections; default frontend typecheck, task pricing tests, Vidu plugin syntax check and `git diff --check` passed. Go tests could not run because Go and gofmt are unavailable in this environment. No live Vidu request was made.
- Result: local source only; no commit or push.

## 2026-12-10 - Add Vidu video replicate and general-film models

- Local feature work in the existing Vidu task plugin. Registered `agent-video-replicate-1.0` and `agent-general-film-1.0` with request validation, upstream submission, task polling, final artifact URL extraction and completion-usage reconciliation. Video and image inputs accept Vidu-accessible HTTP(S) URLs. The source video is passed as a URL and is never Base64-uploaded or copied by the gateway. The replication `video_seconds` field is a bounded reservation hint and is omitted from the upstream request.
- Replication completion uses upstream-reported credits converted to billable seconds at the selected resolution. General film completion sums successful generated-video job durations and adds one successful composition at 1 credit. Its 40 credits/second generation price and 1-credit composition charge are represented through the existing customer-currency-per-second pricing schema.
- Updated `docs/vidu-model-parameters.md` with model fields, validation, JSON examples, public request/query paths, billing setup, reservation behavior and the general-film signed-URL lifetime limitation. Updated project memory with implementation details and outstanding live-provider validation.
- Preserved existing Vidu model aliases, AI-MV and narrative task behavior, and unrelated working-tree changes. No code from other worktree changes was staged or reverted.
- Validation: Node syntax check, direct Node runtime smoke checks for both request routes, URL-only rejection, task polling paths, completion-credit conversion, generated-duration aggregation and final URL extraction passed. Added Go plugin regression tests, but could not run them because Go is unavailable in this workspace. `git diff --check` passed. No paid Vidu task, commit or push was performed.
- Sources: [Vidu replicate API](https://platform.vidu.cn/docs/api-reference/solutions/general/one-click-trending-replicate), [Vidu pricing](https://platform.vidu.cn/pricing), [plugin](../plugins/tasks/vidu/plugin.js), [regression tests](../plugins/vidu_narrative_test.go), and [parameter guide](../docs/vidu-model-parameters.md).
- Result: local source only; no commit or push.

## 2026-12-10 - Reserve 60 seconds for Vidu video replication

- Changed the Vidu plugin and parameter guide so replication requests only require a model and source URL. The plugin reserves 60 billable seconds at the selected resolution and ignores the legacy duration hint. Completion still reconciles valid upstream credits using the original resolution. General film keeps its duration-based reservation.
- Updated the Go regression cases and project memory. Local Node checks passed for both public protocol decoders, all three resolutions, legacy requests and completion usage below, at and above the reservation, plus missing usage. Git whitespace checks passed. Go was unavailable and no live paid task was run.
- Result: local source only, no commit or push.

## 2026-12-10 - Reconcile Vidu MV seconds-based billing

- Local billing correction in `plugins/tasks/vidu/plugin.js`. Both MV versions reserve for 60 seconds of source audio, ignore client-supplied duration and settle the existing seconds expression from valid terminal credits. MV 1.0 high-quality reservations include the upstream quality premium. The existing resolution, lip-sync and mode sale tiers remain usable. The credit conversion basis is snapshotted and new model audit facts follow the existing admin-only projection in `service/task_billing.go`.
- Updated the parameter guide and maintenance decision. Official pricing verified for MV 1.0 and MV 2.0 at 720p. MV 2.0 at 1080p uses the existing project pricing convention, pending provider confirmation. No historical invoices or production settings changed.
- Validation: 108 local Node submit/completion combinations across both protocol decoders, tiers and legacy inputs, including missing, invalid and zero credits. Added Go regression tests through the existing expression evaluator. Go is unavailable here, so those tests were not run. No paid provider call. Git whitespace check passed.
- Result: local source only, no commit or push.

## 2026-12-10 - Add Vidu e-commerce and drama advertising

- Local feature requested by the operator. Added two URL-input ad models, Video and Responses decoders, per-task polling, final video delivery and four reference sale tiers. Drama creation uses Bearer and polling uses Token. Both models reconcile final credits at the reserved credit rate with the frozen sale expression and multiplier. A successful zero-credit response refunds the reservation. Missing or invalid final usage retains the reservation with a private reconciliation marker and a correlated warning.
- Updated the default catalog, localized model and tier names, second-price precision, mock preview and parameter guide. Preserved API model IDs for copy and routing, operator pricing overrides, other Vidu submission routes and the existing terminal failure refund path. Reference amounts assume the operator's 1:1 currency convention.
- Fixed prerequisites verified by Go factory registration, including bounded unitless numeric audit fields, a complete general-film usage example and stale Vidu test signatures. Updated a stale Responses conversion call in the billing test package.
- Validation used cached Go 1.26.10 for Vidu, task expression and refund tests, 28 frontend pricing tests, frontend typecheck, and browser checks of all four prices on the two Chinese catalog detail pages. DeepSeek built-in billing test passed. A broader GPT-6 administrator-options test panicked in GetOptions with an uninitialized test database. Live Vidu authentication and final credits remain unverified.
- Release scope: this entry and the preceding Vidu work are included in the main-branch release commit titled `feat: publish Vidu solution models and credit-based ad billing`. The operator authorized pushing this commit to origin/main. Deployment and paid upstream acceptance are separate.

## 2026-12-10 - Edit task plugin boolean price tiers in the default admin

- Operator reported that the Vidu MV table exposed only three resolution rows. The shared task editor now includes boolean sale conditions, restores inherited tier prices and writes typed boolean comparisons. Vidu declares the valid resolution combinations for MV lip sync and replication quality. Audit flags stay out of the sale table. Existing model prices and plugin overrides are read without writing on open.
- Updated the plugin schema, default pricing UI, parameter guide and maintenance memory. Verified all eight Vidu solution profiles and the five MV rows through editing, expression evaluation, reopening and restoring inheritance. Fifteen frontend tests, frontend typecheck, targeted Oxlint and Go Vidu/factory/schema checks passed. No paid upstream task or production pricing change.
- Release commit titled `fix: expose valid task plugin pricing combinations` targets origin/main as the follow-up to the published Vidu integration.

## 2026-12-10 - Restore configured video model suppliers

- Local regression fix after the credit-pricing release. The public pricing projection now preserves administrator-configured vendor/developer IDs, names, icons, and available vendor lists for video task models. The default catalog cards, table, and details again render those configured suppliers and provider counts instead of hiding the entire supplier area or labeling it "Video".
- Kept Vidu implementation branding out of the public plugin metadata and preserved all billing, model IDs, routes, and existing task behavior. The regression test now verifies that the configured `omnirouters` supplier remains in the public projection while plugin branding is sanitized.
- Validation: `bun run typecheck`, the 10-test `task-plugin-usage.test.ts` suite, targeted Oxlint for the pricing entry and pricing metadata tests, `gofmt`, and `git diff --check` passed. The controller test could not compile because unrelated existing controller tests reference undefined symbols in `channel_test_internal_test.go`, `model_list_test.go`, `model_pricing_conversion_endpoints_test.go`, and `relay_stream_test.go`. No live provider call or production configuration change.
- Result: source commit `a64287bed` pushed to `origin/main` under the operator's prior direct-push authorization. Existing untracked deployment documents were left untouched.

## 2026-12-11 - Use consistent supplier-prefixed names for video agents

- Removed the two advertising models' hardcoded localized display names. All eight video task models now use the catalog's existing developer/supplier prefix followed by the configured model ID, such as `omnirouters/agent-mv-1.0`.
- Added a regression case covering the eight model IDs with the configured `omnirouters` supplier. No API identifiers, routing, pricing, model descriptions, or provider metadata changed.
- Validation: the targeted pricing test file passed all 20 tests, including the eight-model supplier-prefix regression. Frontend typecheck and `git diff --check` passed. The helper file's targeted Oxlint/format checks report pre-existing style issues outside the changed lines. No production configuration or provider request was changed.
- Result: source commit `f8a280968` pushed to `origin/main` under the operator's direct instruction. Existing untracked deployment documents were left untouched.

## 2026-12-11 - Document Vidu task responses and live MV results

- Local documentation update to `docs/vidu-model-parameters.md`. Added create and polling response examples for `/v1/video/generations` and the OpenAI Video compatible `/v1/videos` route, their distinct status mappings, public failure shape, proxy content retrieval, and a Responses API completion example. Recorded two successful live MV tasks with sanitized IDs and URL placeholders, observed credits, billing seconds, reservation and settlement amounts, and the `200 video/mp4` proxy check. Clarified that client query responses omit Vidu credits while administrator billing audit stores `admin_info.vidu_usage_facts`.
- Updated `project-memory/decisions/maintenance.md` and `project-memory/changelog.md`. Preserved all existing Vidu implementation and pricing behavior. No provider requests were made during this documentation update. The recorded live outcomes apply only to the two successful MV tasks. Other models and upstream failure billing have not been verified.
- Validation: cross-checked public response fields and state mappings against `dto/task.go`, `relay/public_video_task.go`, `relay/channel/task/jsplugin/adaptor.go`, `relay/relay_task.go` and `plugins/tasks/vidu/plugin.js`. Checked examples and diff for formatting and accuracy. Documentation-only change, no tests run.
- Result: source changes are included in commit `1e323174e` and pushed to `origin/main`.

## 2026-12-11 - Settle general-film tasks from returned credits

- User-authorized one-task live validation of `agent-general-film-1.0`. Vidu rejected the first 1-second request with a 10–180 second constraint, then accepted a 10-second request. The task succeeded and the gateway content endpoint returned `200 video/mp4`. The provider task record returned `credits: 290`, while the previous gateway logic settled 401 credits from 10 generated seconds plus one composition. At the configured ¥0.05 per credit this produced a ¥5.55 difference.
- Updated `plugins/tasks/vidu/plugin.js` to settle from valid returned credits, retain the reservation with a reconciliation marker when credits are absent or invalid, and accept explicit zero credits. Updated the gateway duration minimum to 10 seconds. Added regression coverage in `plugins/vidu_narrative_test.go` and documented the real request, status sequence, provider result, and billing discrepancy in `docs/vidu-model-parameters.md` and project memory. The completed test task remains at its original 401-credit settlement. No historical account adjustment or further paid request was made.
- Validation: a targeted Node.js invocation exercised the observed 290-credit payload, nested data, missing, zero, excessive-credit cases, and the 10-second validation boundary. All assertions passed. `git diff --check` passed. A targeted Go test was added but could not run because Go is unavailable in the current shell.
- Result: source changes are included in commit `1e323174e` and pushed to `origin/main`. Existing unrelated untracked deployment documents were preserved.

## 2026-12-11 - Remove the separate composition fee from general-film estimates

- Local correction after reviewing the actual integration flow and the user's clarification. The gateway submits the one-click general-film request and polls its task endpoint. It does not call a clip-editing or standalone recomposition endpoint. Removed the additional 1-credit composition fee from pre-consumption estimates and examples. Kept successful composition records as audit facts only. Successful tasks continue settling from valid credits returned by Vidu.
- Corrected `docs/vidu-model-parameters.md` and project memory to distinguish the previous 401-credit charge from the corrected 400-credit estimate for 10 seconds. The measured response remains 290 credits, so 110 credits of the gap against the 40-credit/second estimate is unresolved from this single task. No historic balance change or new paid request was made. Existing untracked deployment documents were preserved.
- Validation: Node.js imported the actual plugin and invoked its exported submit and completion handlers. A 10-second request estimated 400 credits with no composition charge, while a successful response retained the reported 290 credits and recorded the composition count for audit only. `node --check plugins/tasks/vidu/plugin.js` and `git diff --check` passed. The Go regression test was updated but could not run because Go is unavailable in this shell. No live paid request was made.
- Result: source changes are included in commit `1e323174e` and pushed to `origin/main`.

## 2026-12-11 - Validate the remaining Vidu task models

- User requested one lowest-cost real task for every previously untested Vidu model. Successfully completed `agent-drama-ad-1.0` (68 credits), `agent-short-play-1.0` (56 credits), `agent-ecommerce-ad-1.0` (232 credits), `agent-video-replicate-1.0` (35 credits), and `agent-explain-comic-1.0` (360 credits). Recorded minimum request parameters, observed status transitions, final usage, and artifact checks in `docs/vidu-model-parameters.md`. Four result proxy checks returned `200 video/mp4`; the short-play result query succeeded but a delayed content request returned 403.
- The low-cost short-play request exposed a code/documentation mismatch in authentication. Updated `plugins/tasks/vidu/plugin.js` so short-play create and poll requests use the documented Bearer scheme, while explain-comic keeps Token. Added matching assertions to `plugins/vidu_narrative_test.go`. Updated project memory with the real results and limits. The explain-comic request with a 1200-character script was rejected by local quota pre-consumption before any provider submission; the official 1200-character split threshold is not a minimum, so a one-character request was used successfully. That one-character task reserved 20 credits but reported 360 actual credits for 18 generated seconds.
- Validation: Node.js syntax check passed. Actual-plugin calls verified short-play create and query Authorization headers. The live requests were accepted, reached success, and returned final credits as recorded. Go tests were not run because Go is unavailable in the current shell. Existing unrelated untracked deployment documents were preserved. No extra retries were sent after successful task creation.
- Result: source changes are included in commit `1e323174e` and pushed to `origin/main`.

## 2026-12-11 - Standardize the Vidu customer guide on `/v1/videos`

- Reworked `docs/vidu-model-parameters.md` as a customer-facing JSON guide for the single `/v1/videos` API family. Added a parameter table and request example for each of the eight Vidu models, common creation/polling/completion/failure responses, status definitions, and proxy download instructions. Removed alternate request APIs, formats, upstream endpoints, and internal billing implementation details from the customer guide.
- Preserved the implementation-specific validation limits and disclosed that omitted narrative assets become an empty list even though an upstream short-play sample rejected empty assets. Clarified that `completed_at` currently reflects the gateway task update timestamp. Updated project memory to match the published documentation scope.
- Validation: checked every documented parameter and response field against `plugins/tasks/vidu/plugin.js`, `relay/channel/task/jsplugin/adaptor.go`, `relay/public_video_task.go`, `relaykit/dto/openai_video.go`, and the task endpoint router. Confirmed no alternate client API paths or request formats remain in the guide. `git diff --check` passed. No provider request was made.
- Result: documentation and memory changes are included in commit `eb19d5c22`, pushed to `origin/main`.

## 2026-12-11 - Fix Vidu plugin metadata validation in GHCR build

- GitHub Actions failed in `go run ./cmd/check-task-plugins` because `compose_count` was a numeric usage field declared with `pricingDisplay: "audit"`; the registry only permits boolean fields for this display mode. Replaced it with boolean audit fact `compose_recorded`, set only when a successful composition record is present, and updated the focused Vidu completion assertions.
- Kept the provider's actual credits as the settlement source and retained composition records as non-billing audit context. The new customer guide does not expose this internal audit field. No provider task or pricing behavior was changed.
- Validation: `node --check plugins/tasks/vidu/plugin.js`, an actual-plugin completion check for the boolean audit field and 290-credit settlement, and `git diff --check` passed. The task-plugin metadata command and focused Go test could not run because Go is unavailable in the local shell. GitHub Actions supplied the failing check and exact validation error.
- Result: source fix and customer documentation are included in commit `eb19d5c22`, pushed to `origin/main`.
