# ToolVane

**ToolVane** ([vane.toolsaid.com](https://vane.toolsaid.com)) is a fast, zero-database, Git-based open-source tool directory. Developers and makers submit tools via GitHub Pull Requests, and a zero-dependency Go Static Site Generator (SSG) compiles all tool JSON files into static HTML pages, SEO assets, and an instant client-side search index ready for Cloudflare Pages.

## Features

- **Zero-dependency Go SSG:** Uses only the Go standard library (`html/template`, `encoding/json`, `encoding/xml`, `net/url`, `os`, `path/filepath`).
- **Conflict-free Git storage:** One JSON file per tool inside `data/tools/`.
- **Instant client-side search & filtering:** Multi-token search, category filters, Open Source toggle, URL query sync, and `/` keyboard shortcut via Vanilla JS (`static/app.js`).
- **Dark mode & responsive UI:** Tailwind CSS with class-based dark mode persistence and zero-FOUC inline initialization.
- **SEO & embeddable badges:** Per-tool detail pages, category pages, Schema.org JSON-LD, `sitemap.xml`, `robots.txt`, and copyable SVG badge snippets (`static/badge.svg`).
- **Automated PR & Issue-to-PR validation:** GitHub Actions runs `go vet`, `go test`, and `go run ./cmd/build` on every Pull Request, and automatically turns Issue Form submissions into validated PRs.

## Project Structure

```text
.
├── .github/workflows/validate-pr.yml  # PR schema & build validation
├── cmd/build/
│   ├── main.go                        # Golang Static Site Generator
│   └── main_test.go                   # Build & schema validation tests
├── data/tools/                        # Individual tool JSON files
├── templates/                         # Semantic HTML5 + Tailwind templates
│   ├── base.html
│   ├── index.html
│   ├── tool.html
│   └── category.html
├── static/
│   ├── app.js                         # Instant search, filtering & copy-badge
│   └── badge.svg                      # "Featured on ToolVane" SVG badge
├── dist/                              # Generated static site (gitignored)
├── CONTRIBUTING.md                    # 3-step PR submission guide
├── README.md
└── go.mod
```

## Local Development

### Prerequisites
- Go **1.22+**

### Build the Static Site

```bash
go run ./cmd/build
```

Optional flags:
- `-base-url https://your-domain.com` (or set `SITE_URL` environment variable; defaults to `https://vane.toolsaid.com`)
- `-validate-only` (validates `data/tools/*.json` without writing `dist/`)
- `-update-readme` (regenerates the curated catalog table in `README.md`)
- `-out dist` (output directory)

### Run Tests & Vet

```bash
go vet ./...
go test -v ./...
```

### Preview Locally

Serve the generated `dist/` directory using any static file server, for example:

```bash
python -m http.server 8080 --directory dist
```

## Deploying to Cloudflare Pages

Configure your Cloudflare Pages project with:
- **Build command:** `go run ./cmd/build`
- **Build output directory:** `dist`
- **Environment variable (optional):** `SITE_URL=https://your-custom-domain.com`

## Contributing

Want to list your tool? Use the interactive generator at [vane.toolsaid.com/submit/](https://vane.toolsaid.com/submit/) or follow the instructions in [CONTRIBUTING.md](CONTRIBUTING.md).

## Curated Directory Catalog

<!-- TOOLVANE:CATALOG:START -->

**147 curated tools** across **9 categories** and **7 curated stacks** — explore interactively at [vane.toolsaid.com](https://vane.toolsaid.com).

Quick links: [Open Source](https://vane.toolsaid.com/open-source/) · [Free Tools](https://vane.toolsaid.com/free/) · [Stacks](https://vane.toolsaid.com/stacks/) · [Alternatives](https://vane.toolsaid.com/alternatives/) · [Compare](https://vane.toolsaid.com/compare/) · [Tags](https://vane.toolsaid.com/tags/) · [Changelog](https://vane.toolsaid.com/changelog/) · [Submit a Tool](https://vane.toolsaid.com/submit/)

_Click any category below to expand its tools._

<details>
<summary><strong>AI &amp; ML</strong> (17 tools) &middot; <a href="https://vane.toolsaid.com/category/ai-ml/">Browse on ToolVane</a></summary>

- **[Aider](https://aider.chat)** — Terminal AI pair programmer that edits local Git repositories and commits clean diffs. (Open Source · ★ 50.6k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/aider/)
- **[AnythingLLM](https://anythingllm.com)** — All-in-one desktop and self-hosted AI workspace for private RAG document chat and agents. (Open Source · ★ 69.6k · MIT) · [details](https://vane.toolsaid.com/tool/anythingllm/)
- **[ArtiGram](https://artigram.cafeboon.com)** — A place to share the small apps, games and tools you made with AI, try what others made and remix it. (Free) · [details](https://vane.toolsaid.com/tool/artigram/)
- **[ComfyUI](https://www.comfy.org)** — Powerful node-based workflow engine for local Stable Diffusion, Flux, and video AI models. (Open Source · ★ 153k · GPL-3.0) · [details](https://vane.toolsaid.com/tool/comfyui/)
- **[Continue](https://www.continue.dev)** — Open-source AI code assistant for VS Code and JetBrains supporting any LLM. (Open Source · ★ 36.7k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/continue/)
- **[Dify](https://dify.ai)** — Open-source LLM app development platform with visual AI workflows and RAG pipelines. (Freemium · ★ 164k · OSS) · [details](https://vane.toolsaid.com/tool/dify/)
- **[Flowise](https://flowiseai.com)** — Visual drag-and-drop builder for LLM agents, RAG chatbots, and AI API workflows. (Open Source · ★ 55.6k) · [details](https://vane.toolsaid.com/tool/flowise/)
- **[Improvado AI Agent](https://improvado.io/products/ai-agent)** — Ask questions about connected marketing data and compare campaign performance. (Paid) · [details](https://vane.toolsaid.com/tool/improvado-ai-agent/)
- **[Jan](https://jan.ai)** — Open-source ChatGPT alternative that runs 100% offline on your computer. (Open Source · ★ 46.9k) · [details](https://vane.toolsaid.com/tool/jan/)
- **[Langfuse](https://langfuse.com)** — Open-source LLM engineering platform for prompt versioning, tracing, and evals. (Open Source · ★ 39.0k) · [details](https://vane.toolsaid.com/tool/langfuse/)
- **[LM Studio](https://lmstudio.ai)** — Discover, download, and run local LLMs on your desktop with a clean offline GUI. (Free) · [details](https://vane.toolsaid.com/tool/lm-studio/)
- **[Ollama](https://ollama.com)** — Run open-weight large language models locally on macOS, Linux, and Windows via CLI. (Open Source · ★ 191k · MIT) · [details](https://vane.toolsaid.com/tool/ollama/)
- **[Open WebUI](https://openwebui.com)** — Extensible, self-hosted AI chat interface supporting Ollama and OpenAI-compatible APIs. (Open Source · ★ 162k) · [details](https://vane.toolsaid.com/tool/open-webui/)
- **[ReMynd](https://remyndai.com)** — Local photographic memory for your Mac and AI agents with private on-device capture and MCP support. (Freemium) · [details](https://vane.toolsaid.com/tool/remynd/)
- **[SpokesX](https://www.spokesx.com)** — AI video creation and marketing workspace with reusable AIGC spokesperson actors, dual creation modes, upfront credit quotes, and pre-publish review. (Paid) · [details](https://vane.toolsaid.com/tool/spokesx/)
- **[vLLM](https://docs.vllm.ai)** — High-throughput, memory-efficient inference engine for serving open-weight LLMs. (Open Source · ★ 99.5k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/vllm/)
- **[Web2MD](https://web2md.org)** — Turn any webpage into clean Markdown for ChatGPT, Claude and Cursor (Freemium) · [details](https://vane.toolsaid.com/tool/web2md/)

</details>

<details>
<summary><strong>Analytics</strong> (13 tools) &middot; <a href="https://vane.toolsaid.com/category/analytics/">Browse on ToolVane</a></summary>

- **[Apache Superset](https://superset.apache.org)** — Modern enterprise-ready open-source data exploration and BI visualization platform. (Open Source · ★ 76.1k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/apache-superset/)
- **[B2B Influencers](https://b2binfluencer.marketing/)** — Research B2B creators, newsletters and podcasts by topic and compare published sponsorship rates. (Freemium) · [details](https://vane.toolsaid.com/tool/b2b-influencers/)
- **[GlitchTip](https://glitchtip.com)** — Lightweight open-source error tracking and uptime platform compatible with Sentry SDKs. (Open Source) · [details](https://vane.toolsaid.com/tool/glitchtip/)
- **[Instaseer](https://www.instaseer.com/)** — Compare public Instagram accounts using dated reports and links to the original posts. (Freemium) · [details](https://vane.toolsaid.com/tool/instaseer/)
- **[Maestro B2B Ad Library](https://maestrogtm.com/b2b-ad-library/)** — Search LinkedIn and Meta ads by brand, keyword or screenshot and see the landing pages behind them. (Free) · [details](https://vane.toolsaid.com/tool/maestro-b2b-ad-library/)
- **[Matomo](https://matomo.org)** — Privacy-focused open-source web analytics platform with 100% data ownership. (Open Source · ★ 22.1k · GPL-3.0) · [details](https://vane.toolsaid.com/tool/matomo/)
- **[Metabase](https://www.metabase.com)** — Open-source business intelligence and self-hosted SQL dashboard builder for teams. (Open Source · ★ 51.1k) · [details](https://vane.toolsaid.com/tool/metabase/)
- **[Plausible Analytics](https://plausible.io)** — Lightweight, cookie-free open-source web analytics with a <1KB tracking script. (Freemium · ★ 30.2k · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/plausible/)
- **[PostHog](https://posthog.com)** — Open-source product analytics, session replay, feature flags, and A/B testing suite. (Freemium · ★ 41.8k · OSS) · [details](https://vane.toolsaid.com/tool/posthog/)
- **[SEO Checker](https://toolsaid.com/seo-checker)** — Instant on-page SEO audit for title tags, meta descriptions, headings, Open Graph, and schema. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-seo-checker/)
- **[Seonix](https://seonix.ai)** — SEO autopilot: site audit, keyword research, article writing and scheduled publishing to your CMS. (Freemium) · [details](https://vane.toolsaid.com/tool/seonix/)
- **[SEOTyde](https://toolsaid.com/extensions/seotyde)** — Instant on-page SEO audit for Chrome & Firefox — 100% local. (Free · Verified) · [details](https://vane.toolsaid.com/tool/seotyde/)
- **[Umami](https://umami.is)** — Simple, fast, privacy-focused open-source web analytics alternative to Google Analytics. (Open Source · ★ 41.0k · MIT) · [details](https://vane.toolsaid.com/tool/umami/)

</details>

<details>
<summary><strong>Design</strong> (18 tools) &middot; <a href="https://vane.toolsaid.com/category/design/">Browse on ToolVane</a></summary>

- **[AI Background Remover](https://toolsaid.com/image-background-remover)** — Remove image backgrounds free online with local AI, zero sign-up, and HD transparent PNG export. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-background-remover/)
- **[Blender](https://www.blender.org)** — Full open-source 3D creation suite for modeling, Cycles rendering, animation, and VFX. (Open Source · ★ 24.2k) · [details](https://vane.toolsaid.com/tool/blender/)
- **[CutPath](https://rel8ble.github.io/cutpath/)** — Turn a PNG or JPG into layered SVG or DXF cut files for Cricut and Silhouette, in your browser. (Freemium · Verified) · [details](https://vane.toolsaid.com/tool/cutpath/)
- **[Digital Scholar Facebook Ad Mockup Generator](https://digitalscholar.in/fb-ads-mockup/1/mockup-generator/index.html)** — Preview Facebook ad copy, images and calls to action in desktop and mobile layouts before sharing a creative draft. (Free) · [details](https://vane.toolsaid.com/tool/digital-scholar-facebook-ad-mockup-generator/)
- **[Excalidraw](https://excalidraw.com)** — Virtual collaborative whiteboard for sketching hand-drawn-like diagrams and wireframes. (Open Source · ★ 138k · MIT) · [details](https://vane.toolsaid.com/tool/excalidraw/)
- **[Flexbox Playground](https://toolsaid.com/flexbox-playground)** — Interactive visual CSS Flexbox builder to test alignments and generate cross-browser CSS. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-flexbox-playground/)
- **[GIMP](https://www.gimp.org)** — Free and open-source raster image editor for photo retouching, layers, and artwork. (Open Source) · [details](https://vane.toolsaid.com/tool/gimp/)
- **[Heroicons](https://heroicons.com)** — Hand-crafted MIT-licensed outline and solid SVG icons by the makers of Tailwind CSS. (Open Source · ★ 24.0k · MIT) · [details](https://vane.toolsaid.com/tool/heroicons/)
- **[Inkscape](https://inkscape.org)** — Professional open-source vector graphics editor built natively on the SVG standard. (Open Source) · [details](https://vane.toolsaid.com/tool/inkscape/)
- **[Krita](https://krita.org)** — Free open-source digital painting studio crafted for illustrators and concept artists. (Open Source · ★ 11.0k · GPL-3.0) · [details](https://vane.toolsaid.com/tool/krita/)
- **[Lucide](https://lucide.dev)** — Beautiful, consistent open-source SVG icon toolkit with 1,500+ community-crafted icons. (Open Source · ★ 26.7k) · [details](https://vane.toolsaid.com/tool/lucide/)
- **[Penpot](https://penpot.app)** — Open-source design and prototyping platform built on open web standards like SVG and CSS. (Open Source · ★ 63.7k · MPL-2.0) · [details](https://vane.toolsaid.com/tool/penpot/)
- **[Photopea](https://www.photopea.com)** — Free browser-based photo and vector editor supporting PSD, AI, XD, Sketch, and Figma files. (Freemium) · [details](https://vane.toolsaid.com/tool/photopea/)
- **[Squoosh](https://squoosh.app)** — Client-side image compressor comparing WebP, AVIF, MozJPEG, and OxiPNG side by side. (Open Source · ★ 26.3k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/squoosh/)
- **[Stencil Maker with Bridges](https://rel8ble.github.io/cutpath/stencil-svg-for-cricut/)** — Turn text or a picture into a stencil with bridges added, and save it as SVG or DXF, free. (Free) · [details](https://vane.toolsaid.com/tool/stencil-maker-with-bridges/)
- **[SVG to DXF for Silhouette](https://rel8ble.github.io/cutpath/svg-to-dxf-for-silhouette/)** — Convert an SVG cut file to DXF for Silhouette Studio Basic Edition, in your browser, free. (Free · Verified) · [details](https://vane.toolsaid.com/tool/svg-to-dxf-for-silhouette/)
- **[tldraw](https://www.tldraw.com)** — Fast, infinite multiplayer whiteboard and embeddable canvas SDK for the web. (Free · ★ 52.0k · OSS) · [details](https://vane.toolsaid.com/tool/tldraw/)
- **[TrueDraft CAD](https://www.truedraftcad.com)** — Open-source browser 2D/3D architectural floor plan CAD studio with AI sketch tracing and DXF/STL export. (Freemium · ★ 15 · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/truedraft-cad/)

</details>

<details>
<summary><strong>Developer Tools</strong> (45 tools) &middot; <a href="https://vane.toolsaid.com/category/developer-tools/">Browse on ToolVane</a></summary>

- **[Akii SEO & AI Search Optimizer](https://akii.com/portfolio#search-optimizer)** — Free Claude Code plugin for technical SEO, AI search visibility, structured data and link checks. (Open Source · ★ 86 · MIT) · [details](https://vane.toolsaid.com/tool/akii-seo-ai-search-optimizer/)
- **[Appwrite](https://appwrite.io)** — Open-source backend platform with auth, databases, storage, and serverless functions. (Open Source · ★ 59.3k · BSD-3-Clause) · [details](https://vane.toolsaid.com/tool/appwrite/)
- **[Astro](https://astro.build)** — Content-focused web framework shipping zero client JavaScript by default with Islands architecture. (Open Source · ★ 64.9k) · [details](https://vane.toolsaid.com/tool/astro/)
- **[Beiluo API / 北洛API](https://beiluoxi.xyz/)** — Paid third-party API gateway for multiple model families with usage-based billing. (Paid) · [details](https://vane.toolsaid.com/tool/beiluo-api/)
- **[binorytools JSON Workspace](https://binorytools.com/)** — Format and validate JSON, explore an editable tree, and run JSONPath queries in your browser without signing up. (Free) · [details](https://vane.toolsaid.com/tool/binorytools-json-workspace/)
- **[Biome](https://biomejs.dev)** — Fast Rust-powered formatter and linter for JavaScript, TypeScript, JSON, and CSS. (Open Source · ★ 26.5k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/biome/)
- **[Bruno](https://www.usebruno.com)** — Fast, Git-friendly open-source API client storing collections directly on your filesystem. (Open Source · ★ 49.0k · MIT) · [details](https://vane.toolsaid.com/tool/bruno/)
- **[Buidl Now!](https://buidl.pzza.works)** — 109 free developer tools that run in your browser: converters, encoders, formatters, generators and text helpers. (Free · ★ 1 · MIT) · [details](https://vane.toolsaid.com/tool/buidl-now/)
- **[Bun](https://bun.sh)** — All-in-one JavaScript runtime, package manager, bundler, and test runner built for speed. (Open Source · ★ 97.5k) · [details](https://vane.toolsaid.com/tool/bun/)
- **[Byheart](https://byheart.pzza.works)** — Tells code a coding agent looked up from code it wrote from memory, and checks the memory. (Open Source · MIT) · [details](https://vane.toolsaid.com/tool/byheart/)
- **[cURL to Code](https://toolsaid.com/curl-to-code)** — Convert cURL commands to Fetch, Axios, Python, Go, PHP, Rust, Java, and C# privately. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-curl-to-code/)
- **[DBeaver](https://dbeaver.io)** — Free universal open-source SQL client and database manager for 100+ databases. (Open Source · ★ 52.8k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/dbeaver/)
- **[Deno](https://deno.com)** — Secure, modern runtime for JavaScript and TypeScript with built-in tooling and web APIs. (Open Source · ★ 109k · MIT) · [details](https://vane.toolsaid.com/tool/deno/)
- **[DevPocketKnife](https://devpocketknife.com/)** — Free online tools for JSON, code, text, images and PDFs, with no sign-up. (Free) · [details](https://vane.toolsaid.com/tool/devpocketknife/)
- **[DevToys](https://devtoys.app)** — Offline Swiss Army knife for developers featuring formatters, encoders, converters, and testers. (Open Source · ★ 32.4k · MIT) · [details](https://vane.toolsaid.com/tool/devtoys/)
- **[Digital Scholar Schema Generator](https://digitalscholar.in/schema-generator-tools/)** — Generate copyable Schema.org JSON-LD from browser forms for articles and other common page types. (Free) · [details](https://vane.toolsaid.com/tool/digital-scholar-schema-generator/)
- **[Forgejo](https://forgejo.org)** — Community-governed, lightweight self-hosted Git software forge focused on independence. (Open Source) · [details](https://vane.toolsaid.com/tool/forgejo/)
- **[FREPNG Favicon Maker](https://frepng.com/tools/favicon-maker/)** — Create favicon and web app icon packs from images or text directly in your browser. (Free) · [details](https://vane.toolsaid.com/tool/frepng-favicon-maker/)
- **[Ghostty](https://ghostty.org)** — Fast, feature-rich, native cross-platform terminal emulator built in Zig. (Open Source · ★ 65.5k · MIT) · [details](https://vane.toolsaid.com/tool/ghostty/)
- **[Gitea](https://about.gitea.com)** — Lightweight self-hosted Git forge in Go with issues, pull requests, packages, and CI Actions. (Open Source · ★ 59.8k · MIT) · [details](https://vane.toolsaid.com/tool/gitea/)
- **[Hearl](https://hearl.org)** — Track every post about your product from X, Reddit and Hacker News to resolution (Freemium · ★ 1 · MIT) · [details](https://vane.toolsaid.com/tool/hearl/)
- **[Hoppscotch](https://hoppscotch.io)** — Open-source API development ecosystem for testing REST, GraphQL, WebSocket, and MQTT. (Open Source · ★ 81.2k · MIT) · [details](https://vane.toolsaid.com/tool/hoppscotch/)
- **[JSON Formatter](https://toolsaid.com/json-formatter)** — Beautify, validate, and minify JSON instantly in your browser with 100% client-side privacy. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-json-formatter/)
- **[JWT Decoder](https://toolsaid.com/jwt-decoder)** — Free JWT decoder and debugger to securely inspect token headers and payload claims locally. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-jwt-decoder/)
- **[Laravel Go](https://laravel.com/go/)** — Laravel's developer experience meets the speed and concurrency of Go. (Open Source · ★ 2.6k · MIT) · [details](https://vane.toolsaid.com/tool/laravel-go/)
- **[MaxGrowth AI Crawler Checker](https://maxgrowth.ai/en/research/ai-crawler-checker.html)** — Free, no-signup robots.txt and llms.txt checker for 10+ AI search crawlers (GPTBot, ClaudeBot, PerplexityBot, OAI-SearchBot) with MIT CLI. (Free · MIT) · [details](https://vane.toolsaid.com/tool/maxgrowth-ai-crawler-checker/)
- **[MD Convert – Paste to Markdown](https://mdconvert.net/paste-to-markdown)** — Turn copied web headings, lists, links, and simple tables into Markdown in your browser. (Free) · [details](https://vane.toolsaid.com/tool/mdconvert-paste-to-markdown/)
- **[Meilisearch](https://www.meilisearch.com)** — Lightning-fast, typo-tolerant open-source search engine written in Rust. (Open Source · ★ 60.3k) · [details](https://vane.toolsaid.com/tool/meilisearch/)
- **[Neovim](https://neovim.io)** — Hyperextensible Vim-based modal text editor built for speed, LSP, and Lua plugins. (Open Source · ★ 104k) · [details](https://vane.toolsaid.com/tool/neovim/)
- **[Orbi](https://orbi.build/?ref=dir-toolvane)** — File an Issue. Get a release. Open-source AI coding agent that takes GitHub Issues to reviewed, merged code and tagged releases. (Open Source · ★ 274 · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/orbi/)
- **[PageSnapshot](https://pagesnapshot.com/)** — Capture a full webpage or a specific viewport as PNG or JPEG with an HTTP request. (Freemium) · [details](https://vane.toolsaid.com/tool/pagesnapshot/)
- **[Pixel Hotbar](https://agents.reseorch-ai.com/pixel-hotbar)** — Arrange pixel icons in your browser and export a ready-to-use hotbar scene for Godot 4.3+. (Free) · [details](https://vane.toolsaid.com/tool/pixel-hotbar/)
- **[Playwright](https://playwright.dev)** — Reliable cross-browser end-to-end testing and automation for Chromium, Firefox, and WebKit. (Open Source · ★ 103k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/playwright/)
- **[PocketBase](https://pocketbase.io)** — Open-source Go backend in a single file with embedded SQLite, realtime APIs, and admin UI. (Open Source · ★ 61.6k · MIT) · [details](https://vane.toolsaid.com/tool/pocketbase/)
- **[Soloknuckle](https://github.com/z99wE/soloknuckle)** — Zero-config production hygiene checks before AI coding agents ship. (Open Source · ISC) · [details](https://vane.toolsaid.com/tool/soloknuckle/)
- **[SQL Query Playground](https://toolsaid.com/sql-query-playground)** — Free in-browser SQL playground and SQLite WASM editor for running and testing queries with zero uploads. (Free) · [details](https://vane.toolsaid.com/tool/sql-query-playground/)
- **[Supabase](https://supabase.com)** — Open-source Postgres development platform with auth, instant APIs, storage, and edge functions. (Freemium · ★ 116k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/supabase/)
- **[Tauri](https://v2.tauri.app)** — Build lightweight, secure cross-platform desktop and mobile apps with Rust and web UIs. (Open Source · ★ 114k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/tauri/)
- **[ToolsAid](https://toolsaid.com)** — 85+ free, privacy-focused developer, PDF, image, and SEO tools running locally in your browser. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-core/)
- **[Trodden](https://trodden.pzza.works)** — Finds the files coding agents wrongly expect in a codebase, and puts up signs to the real ones. (Open Source · MIT) · [details](https://vane.toolsaid.com/tool/trodden/)
- **[Unsaid](https://unsaid.pzza.works)** — Gives one prompt to several coding agents and finds the decisions it left open. (Open Source · MIT) · [details](https://vane.toolsaid.com/tool/unsaid/)
- **[Vite](https://vite.dev)** — Next-generation frontend build tool with instant ESM dev server and Rollup bundling. (Open Source · ★ 85.0k · MIT) · [details](https://vane.toolsaid.com/tool/vite/)
- **[VSCodium](https://vscodium.com)** — Community-driven, telemetry-free MIT binary builds of Visual Studio Code. (Open Source · ★ 34.6k · MIT) · [details](https://vane.toolsaid.com/tool/vscodium/)
- **[XXF Tools](https://xxf.app/)** — Format JSON without rounding large IDs, compare API responses and package MP4 videos for HLS in your browser. (Free) · [details](https://vane.toolsaid.com/tool/xxf-tools/)
- **[Zed](https://zed.dev)** — High-performance, multiplayer open-source code editor written in Rust. (Open Source · ★ 97.5k) · [details](https://vane.toolsaid.com/tool/zed/)

</details>

<details>
<summary><strong>DevOps</strong> (14 tools) &middot; <a href="https://vane.toolsaid.com/category/devops/">Browse on ToolVane</a></summary>

- **[authentik](https://goauthentik.io)** — Self-hosted identity provider supporting SSO, OAuth2, OIDC, SAML, LDAP, and passkeys. (Open Source · ★ 26.8k) · [details](https://vane.toolsaid.com/tool/authentik/)
- **[Caddy](https://caddyserver.com)** — Fast, extensible Go web server and reverse proxy with automatic HTTPS out of the box. (Open Source · ★ 80.4k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/caddy/)
- **[Coolify](https://coolify.io)** — Self-hostable open-source PaaS alternative to Heroku, Netlify, and Vercel. (Open Source · ★ 68.6k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/coolify/)
- **[Docker Engine](https://www.docker.com)** — Industry-standard containerization runtime and CLI for packaging reproducible apps. (Freemium · ★ 72.5k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/docker/)
- **[Dokploy](https://dokploy.com)** — Open-source self-hosted deployment platform for apps, Docker Compose, and databases. (Open Source · ★ 39.2k) · [details](https://vane.toolsaid.com/tool/dokploy/)
- **[Grafana](https://grafana.com)** — Open-source observability dashboards for visualizing metrics, logs, and traces. (Open Source · ★ 78.6k · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/grafana/)
- **[Headscale](https://headscale.net)** — Open-source, self-hosted control server implementation for standard Tailscale clients. (Open Source · ★ 47.3k · BSD-3-Clause) · [details](https://vane.toolsaid.com/tool/headscale/)
- **[Nginx Proxy Manager](https://nginxproxymanager.com)** — Simple web UI for managing Nginx reverse proxies and automatic Let's Encrypt SSL certs. (Open Source · ★ 35.1k · MIT) · [details](https://vane.toolsaid.com/tool/nginx-proxy-manager/)
- **[Podman](https://podman.io)** — Daemonless, rootless OCI container engine with drop-in Docker CLI compatibility. (Open Source · ★ 33.6k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/podman/)
- **[Portainer](https://www.portainer.io)** — Lightweight container management UI for Docker, Docker Swarm, and Kubernetes. (Freemium · ★ 39.1k · Zlib) · [details](https://vane.toolsaid.com/tool/portainer/)
- **[Prometheus](https://prometheus.io)** — Cloud-native time-series monitoring system with PromQL querying and pull-based alerts. (Open Source · ★ 68.4k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/prometheus/)
- **[Tailscale](https://tailscale.com)** — Zero-config WireGuard mesh VPN for connecting devices, homelabs, and private servers. (Freemium · ★ 41.6k · BSD-3-Clause) · [details](https://vane.toolsaid.com/tool/tailscale/)
- **[Traefik](https://traefik.io)** — Cloud-native open-source reverse proxy and edge router with automatic HTTPS. (Open Source · ★ 66.2k · MIT) · [details](https://vane.toolsaid.com/tool/traefik/)
- **[Uptime Kuma](https://uptime.kuma.pet)** — Fancy self-hosted uptime monitoring tool with status pages and 90+ alert channels. (Open Source · ★ 95.9k · MIT) · [details](https://vane.toolsaid.com/tool/uptime-kuma/)

</details>

<details>
<summary><strong>Education</strong> (3 tools) &middot; <a href="https://vane.toolsaid.com/category/education/">Browse on ToolVane</a></summary>

- **[Adun](https://adun.dev/)** — Adun is an AI tutor that checks your reasoning and gives you a new problem to solve on your own. (Paid) · [details](https://vane.toolsaid.com/tool/adun/)
- **[Health Vietnam](https://healthvietnam.com/en/tools)** — 41 free browser-private clinical calculators, 15-language medical reference directory, 5 Agent Skills, and zero-auth Remote MCP server. (Free · ★ 7 · OSS) · [details](https://vane.toolsaid.com/tool/health-vietnam/)
- **[Parle French Sound Chart](https://getparle.app/french-sound-chart/)** — Look up 35 French sounds by spelling or IPA and listen to examples in your browser. (Free) · [details](https://vane.toolsaid.com/tool/parle-french-sound-chart/)

</details>

<details>
<summary><strong>Productivity</strong> (21 tools) &middot; <a href="https://vane.toolsaid.com/category/productivity/">Browse on ToolVane</a></summary>

- **[AFFiNE](https://affine.pro)** — Open-source workspace combining docs, whiteboards, and databases in a local-first app. (Freemium · ★ 83.3k · OSS) · [details](https://vane.toolsaid.com/tool/affine/)
- **[Anytype](https://anytype.io)** — Encrypted, peer-to-peer local-first workspace for notes, objects, and personal wikis. (Free · ★ 9.2k · OSS) · [details](https://vane.toolsaid.com/tool/anytype/)
- **[AppFlowy](https://appflowy.io)** — Open-source, local-first Notion alternative built with Rust and Flutter. (Open Source · ★ 80.9k · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/appflowy/)
- **[Baserow](https://baserow.io)** — Open-source no-code database and application builder you can self-host via Docker. (Open Source · ★ 6.6k) · [details](https://vane.toolsaid.com/tool/baserow/)
- **[Cal.com](https://cal.com)** — Open-source scheduling infrastructure for individuals, teams, and developer platforms. (Freemium · ★ 51.1k · MIT) · [details](https://vane.toolsaid.com/tool/cal-com/)
- **[Free Custom Domain Email](https://freecustomdomain.email/)** — Hosted email for a domain you already own. (Free) · [details](https://vane.toolsaid.com/tool/free-custom-domain-email/)
- **[Inplain](https://inplain.app)** — Turn AI output into editable decks, reports and dashboards shared as live links (Freemium · ★ 1 · MIT) · [details](https://vane.toolsaid.com/tool/inplain/)
- **[Joplin](https://joplinapp.org)** — Privacy-first open-source Markdown note-taking and to-do app with E2EE sync. (Open Source · ★ 57.8k) · [details](https://vane.toolsaid.com/tool/joplin/)
- **[Logseq](https://logseq.com)** — Privacy-first, open-source outliner and knowledge graph stored in plain-text files. (Open Source · ★ 46.1k · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/logseq/)
- **[Mattermost](https://mattermost.com)** — Self-hosted, extensible team messaging and incident collaboration hub for engineers. (Open Source · ★ 39.9k) · [details](https://vane.toolsaid.com/tool/mattermost/)
- **[n8n](https://n8n.io)** — Fair-code workflow automation platform with 400+ integrations and native AI nodes. (Freemium · ★ 215k · OSS) · [details](https://vane.toolsaid.com/tool/n8n/)
- **[NocoDB](https://nocodb.com)** — Open-source Airtable alternative turning Postgres or MySQL into smart spreadsheets. (Open Source · ★ 65.8k) · [details](https://vane.toolsaid.com/tool/nocodb/)
- **[Obsidian](https://obsidian.md)** — Private, local-first Markdown knowledge base with graph view, backlinks, and plugins. (Freemium) · [details](https://vane.toolsaid.com/tool/obsidian/)
- **[Orkas](https://orkas.ai/?source=gh_toolvane)** — Coordinate an AI team to turn project materials into reports, slides, and media. (Freemium · ★ 5.4k · MIT) · [details](https://vane.toolsaid.com/tool/orkas/)
- **[Outline](https://www.getoutline.com)** — Fast, collaborative team knowledge base and Markdown wiki with instant search. (Open Source · ★ 41.7k) · [details](https://vane.toolsaid.com/tool/outline/)
- **[PDF Merger](https://toolsaid.com/pdf-merger)** — Combine multiple PDF files securely in your browser with drag-and-drop reordering and zero uploads. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-pdf-merger/)
- **[PDFFields](https://www.pdffields.com/)** — 151 browser-local PDF, document & accounting tools that run 100% in browser RAM with 0 KB uploaded (Freemium) · [details](https://vane.toolsaid.com/tool/pdffields/)
- **[Plane](https://plane.so)** — Open-source project management tool for tracking issues, sprints, and product roadmaps. (Freemium · ★ 64.7k · AGPL-3.0) · [details](https://vane.toolsaid.com/tool/plane/)
- **[Sign PDF](https://toolsaid.com/sign-pdf)** — Sign PDF documents free in your browser—draw, type, or upload signatures with zero watermarks or uploads. (Free) · [details](https://vane.toolsaid.com/tool/sign-pdf/)
- **[Small Biz Pricing Tools](https://dotorymook-studio.github.io/small-biz-pricing-tools/)** — 38 free pricing, profit and tax calculators for US service businesses. (Free) · [details](https://vane.toolsaid.com/tool/small-biz-pricing-tools/)
- **[ToolsAid Typing](https://typing.toolsaid.com)** — Free, zero-signup typing tutor with Bangla, Bijoy & Hindi support. (Free · Verified) · [details](https://vane.toolsaid.com/tool/toolsaid-typing/)

</details>

<details>
<summary><strong>Security &amp; Privacy</strong> (7 tools) &middot; <a href="https://vane.toolsaid.com/category/security-privacy/">Browse on ToolVane</a></summary>

- **[Bitwarden](https://bitwarden.com)** — Audited open-source password and passkey manager with zero-knowledge encryption. (Freemium · ★ 14.5k · OSS) · [details](https://vane.toolsaid.com/tool/bitwarden/)
- **[Cryptomator](https://cryptomator.org)** — Open-source client-side file encryption for Google Drive, Dropbox, OneDrive, and USBs. (Open Source · ★ 16.8k · GPL-3.0) · [details](https://vane.toolsaid.com/tool/cryptomator/)
- **[F*ck Data Brokers](https://databrokers.dev/)** — Local-first Python app and MCP server for preparing data-broker access, deletion, and opt-out requests. (Open Source · ★ 11.7k · MIT) · [details](https://vane.toolsaid.com/tool/f-ck-data-brokers/)
- **[Image Privacy Blur](https://toolsaid.com/image-privacy-blur)** — Blur, pixelate, or blackout faces, text, and sensitive photo details locally in your browser while stripping EXIF. (Free) · [details](https://vane.toolsaid.com/tool/image-privacy-blur/)
- **[KeePassXC](https://keepassxc.org)** — Cross-platform offline password manager storing AES-encrypted KDBX vaults locally. (Open Source · ★ 30.8k) · [details](https://vane.toolsaid.com/tool/keepassxc/)
- **[Metadata Viewer](https://toolsaid.com/metadata-viewer)** — Inspect EXIF, GPS coordinates, camera telemetry, AI prompts, hex headers, and PDF metadata locally in your browser. (Free) · [details](https://vane.toolsaid.com/tool/metadata-viewer/)
- **[Proton Pass](https://proton.me/pass)** — Open-source encrypted password manager with built-in hide-my-email aliases and 2FA. (Freemium · OSS) · [details](https://vane.toolsaid.com/tool/proton-pass/)

</details>

<details>
<summary><strong>Utilities</strong> (9 tools) &middot; <a href="https://vane.toolsaid.com/category/utilities/">Browse on ToolVane</a></summary>

- **[CyberChef](https://gchq.github.io/CyberChef)** — Browser-based cyber Swiss Army knife for encryption, encoding, compression, and data analysis. (Open Source · ★ 36.9k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/cyberchef/)
- **[IT-Tools](https://it-tools.tech)** — Collection of 70+ handy browser-based utilities for developers and IT professionals. (Open Source · ★ 41.6k · GPL-3.0) · [details](https://vane.toolsaid.com/tool/it-tools/)
- **[Klakk](https://tryklakk.com/en/download/)** — Hear mechanical keyboard sounds as you type on a Mac or Windows PC. (Paid) · [details](https://vane.toolsaid.com/tool/klakk/)
- **[LocalSend](https://localsend.org)** — Free, open-source cross-platform file sharing over local Wi-Fi—no internet required. (Open Source · ★ 106k · Apache-2.0) · [details](https://vane.toolsaid.com/tool/localsend/)
- **[Mondkalender](https://sternzeichenrechner.de/mondkalender)** — German moon calendar: phase and zodiac sign for today, all dates of the next six weeks, no account. (Free) · [details](https://vane.toolsaid.com/tool/mondkalender/)
- **[Photo Time Check](https://photo-time-check.reassuringpineapple64.chatgpt.site/)** — Check JPEG capture dates against Google Photos Takeout metadata before moving a photo library. (Free) · [details](https://vane.toolsaid.com/tool/photo-time-check/)
- **[QR Code Generator](https://toolsaid.com/qr-code-generator)** — Free custom QR code generator with logo support, custom colors, frames, and crisp SVG export. (Free) · [details](https://vane.toolsaid.com/tool/toolsaid-qr-code-generator/)
- **[Stirling-PDF](https://www.stirlingpdf.com)** — Self-hosted all-in-one local web app for merging, splitting, OCR, and editing PDFs. (Open Source · ★ 99.7k) · [details](https://vane.toolsaid.com/tool/stirling-pdf/)
- **[Syncthing](https://syncthing.net)** — Continuous, encrypted peer-to-peer file synchronization across all your devices. (Open Source · ★ 92.1k · MPL-2.0) · [details](https://vane.toolsaid.com/tool/syncthing/)

</details>

<!-- TOOLVANE:CATALOG:END -->
