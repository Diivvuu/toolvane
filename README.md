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

**109 curated tools** across **9 categories** and **7 curated stacks** — explore interactively at [vane.toolsaid.com](https://vane.toolsaid.com).

Quick links: [Open Source](https://vane.toolsaid.com/open-source/) · [Free Tools](https://vane.toolsaid.com/free/) · [Stacks](https://vane.toolsaid.com/stacks/) · [Alternatives](https://vane.toolsaid.com/alternatives/) · [Compare](https://vane.toolsaid.com/compare/) · [Tags](https://vane.toolsaid.com/tags/) · [Changelog](https://vane.toolsaid.com/changelog/) · [Submit a Tool](https://vane.toolsaid.com/submit/)

### Contents

- [AI & ML (13)](#ai-ml)
- [Analytics (9)](#analytics)
- [Design (14)](#design)
- [Developer Tools (29)](#developer-tools)
- [DevOps (14)](#devops)
- [Education (1)](#education)
- [Productivity (16)](#productivity)
- [Security & Privacy (4)](#security-privacy)
- [Utilities (9)](#utilities)

### AI & ML

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Aider](https://aider.chat) ([details](https://vane.toolsaid.com/tool/aider/)) | Open Source | ★ 50.5k · Apache-2.0 | Terminal AI pair programmer that edits local Git repositories and commits clean diffs. |
| [AnythingLLM](https://anythingllm.com) ([details](https://vane.toolsaid.com/tool/anythingllm/)) | Open Source | ★ 69.2k · MIT | All-in-one desktop and self-hosted AI workspace for private RAG document chat and agents. |
| [ComfyUI](https://www.comfy.org) ([details](https://vane.toolsaid.com/tool/comfyui/)) | Open Source | ★ 151k · GPL-3.0 | Powerful node-based workflow engine for local Stable Diffusion, Flux, and video AI models. |
| [Continue](https://www.continue.dev) ([details](https://vane.toolsaid.com/tool/continue/)) | Open Source | ★ 36.7k · Apache-2.0 | Open-source AI code assistant for VS Code and JetBrains supporting any LLM. |
| [Dify](https://dify.ai) ([details](https://vane.toolsaid.com/tool/dify/)) | Freemium | ★ 163k · OSS | Open-source LLM app development platform with visual AI workflows and RAG pipelines. |
| [Flowise](https://flowiseai.com) ([details](https://vane.toolsaid.com/tool/flowise/)) | Open Source | ★ 55.6k · OSS | Visual drag-and-drop builder for LLM agents, RAG chatbots, and AI API workflows. |
| [Jan](https://jan.ai) ([details](https://vane.toolsaid.com/tool/jan/)) | Open Source | ★ 46.6k · OSS | Open-source ChatGPT alternative that runs 100% offline on your computer. |
| [Langfuse](https://langfuse.com) ([details](https://vane.toolsaid.com/tool/langfuse/)) | Open Source | ★ 38.5k · OSS | Open-source LLM engineering platform for prompt versioning, tracing, and evals. |
| [LM Studio](https://lmstudio.ai) ([details](https://vane.toolsaid.com/tool/lm-studio/)) | Free | — | Discover, download, and run local LLMs on your desktop with a clean offline GUI. |
| [Ollama](https://ollama.com) ([details](https://vane.toolsaid.com/tool/ollama/)) | Open Source | ★ 190k · MIT | Run open-weight large language models locally on macOS, Linux, and Windows via CLI. |
| [Open WebUI](https://openwebui.com) ([details](https://vane.toolsaid.com/tool/open-webui/)) | Open Source | ★ 161k · OSS | Extensible, self-hosted AI chat interface supporting Ollama and OpenAI-compatible APIs. |
| [Transformer.gg](https://transformer.gg) ([details](https://vane.toolsaid.com/tool/transformer-gg/)) | Freemium | MIT | AI-powered creator marketplace and MCP server for buying sponsored posts on X, YouTube, TikTok, Instagram, and LinkedIn. |
| [vLLM](https://docs.vllm.ai) ([details](https://vane.toolsaid.com/tool/vllm/)) | Open Source | ★ 98.8k · Apache-2.0 | High-throughput, memory-efficient inference engine for serving open-weight LLMs. |

### Analytics

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Apache Superset](https://superset.apache.org) ([details](https://vane.toolsaid.com/tool/apache-superset/)) | Open Source | ★ 75.9k · Apache-2.0 | Modern enterprise-ready open-source data exploration and BI visualization platform. |
| [GlitchTip](https://glitchtip.com) ([details](https://vane.toolsaid.com/tool/glitchtip/)) | Open Source | OSS | Lightweight open-source error tracking and uptime platform compatible with Sentry SDKs. |
| [Matomo](https://matomo.org) ([details](https://vane.toolsaid.com/tool/matomo/)) | Open Source | ★ 22.1k · GPL-3.0 | Privacy-focused open-source web analytics platform with 100% data ownership. |
| [Metabase](https://www.metabase.com) ([details](https://vane.toolsaid.com/tool/metabase/)) | Open Source | ★ 50.9k · OSS | Open-source business intelligence and self-hosted SQL dashboard builder for teams. |
| [Plausible Analytics](https://plausible.io) ([details](https://vane.toolsaid.com/tool/plausible/)) | Freemium | ★ 30.1k · AGPL-3.0 | Lightweight, cookie-free open-source web analytics with a <1KB tracking script. |
| [PostHog](https://posthog.com) ([details](https://vane.toolsaid.com/tool/posthog/)) | Freemium | ★ 41.5k · OSS | Open-source product analytics, session replay, feature flags, and A/B testing suite. |
| [SEOTyde](https://toolsaid.com/extensions/seotyde) ([details](https://vane.toolsaid.com/tool/seotyde/)) | Free | Verified | Instant on-page SEO audit for Chrome & Firefox — 100% local. |
| [ToolsAid SEO Checker](https://toolsaid.com/seo-checker) ([details](https://vane.toolsaid.com/tool/toolsaid-seo-checker/)) | Free | — | Instant on-page SEO audit for title tags, meta descriptions, headings, Open Graph, and schema. |
| [Umami](https://umami.is) ([details](https://vane.toolsaid.com/tool/umami/)) | Open Source | ★ 40.8k · MIT | Simple, fast, privacy-focused open-source web analytics alternative to Google Analytics. |

### Design

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Blender](https://www.blender.org) ([details](https://vane.toolsaid.com/tool/blender/)) | Open Source | ★ 23.5k · OSS | Full open-source 3D creation suite for modeling, Cycles rendering, animation, and VFX. |
| [Digital Scholar Facebook Ad Mockup Generator](https://digitalscholar.in/fb-ads-mockup/1/mockup-generator/index.html) ([details](https://vane.toolsaid.com/tool/digital-scholar-facebook-ad-mockup-generator/)) | Free | — | Preview Facebook ad copy, images and calls to action in desktop and mobile layouts before sharing a creative draft. |
| [Excalidraw](https://excalidraw.com) ([details](https://vane.toolsaid.com/tool/excalidraw/)) | Open Source | ★ 137k · MIT | Virtual collaborative whiteboard for sketching hand-drawn-like diagrams and wireframes. |
| [GIMP](https://www.gimp.org) ([details](https://vane.toolsaid.com/tool/gimp/)) | Open Source | OSS | Free and open-source raster image editor for photo retouching, layers, and artwork. |
| [Heroicons](https://heroicons.com) ([details](https://vane.toolsaid.com/tool/heroicons/)) | Open Source | ★ 23.9k · MIT | Hand-crafted MIT-licensed outline and solid SVG icons by the makers of Tailwind CSS. |
| [Inkscape](https://inkscape.org) ([details](https://vane.toolsaid.com/tool/inkscape/)) | Open Source | OSS | Professional open-source vector graphics editor built natively on the SVG standard. |
| [Krita](https://krita.org) ([details](https://vane.toolsaid.com/tool/krita/)) | Open Source | ★ 10.9k · GPL-3.0 | Free open-source digital painting studio crafted for illustrators and concept artists. |
| [Lucide](https://lucide.dev) ([details](https://vane.toolsaid.com/tool/lucide/)) | Open Source | ★ 26.5k · OSS | Beautiful, consistent open-source SVG icon toolkit with 1,500+ community-crafted icons. |
| [Penpot](https://penpot.app) ([details](https://vane.toolsaid.com/tool/penpot/)) | Open Source | ★ 63.5k · MPL-2.0 | Open-source design and prototyping platform built on open web standards like SVG and CSS. |
| [Photopea](https://www.photopea.com) ([details](https://vane.toolsaid.com/tool/photopea/)) | Freemium | — | Free browser-based photo and vector editor supporting PSD, AI, XD, Sketch, and Figma files. |
| [Squoosh](https://squoosh.app) ([details](https://vane.toolsaid.com/tool/squoosh/)) | Open Source | ★ 26.3k · Apache-2.0 | Client-side image compressor comparing WebP, AVIF, MozJPEG, and OxiPNG side by side. |
| [tldraw](https://www.tldraw.com) ([details](https://vane.toolsaid.com/tool/tldraw/)) | Free | ★ 51.8k · OSS | Fast, infinite multiplayer whiteboard and embeddable canvas SDK for the web. |
| [ToolsAid AI Background Remover](https://toolsaid.com/image-background-remover) ([details](https://vane.toolsaid.com/tool/toolsaid-background-remover/)) | Free | — | Remove image backgrounds free online with local AI, zero sign-up, and HD transparent PNG export. |
| [ToolsAid Flexbox Playground](https://toolsaid.com/flexbox-playground) ([details](https://vane.toolsaid.com/tool/toolsaid-flexbox-playground/)) | Free | — | Interactive visual CSS Flexbox builder to test alignments and generate cross-browser CSS. |

### Developer Tools

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Akii SEO & AI Search Optimizer](https://akii.com/portfolio#search-optimizer) ([details](https://vane.toolsaid.com/tool/akii-seo-ai-search-optimizer/)) | Open Source | ★ 82 · MIT | Free Claude Code plugin for technical SEO, AI search visibility, structured data and link checks. |
| [Appwrite](https://appwrite.io) ([details](https://vane.toolsaid.com/tool/appwrite/)) | Open Source | ★ 58.9k · BSD-3-Clause | Open-source backend platform with auth, databases, storage, and serverless functions. |
| [Astro](https://astro.build) ([details](https://vane.toolsaid.com/tool/astro/)) | Open Source | ★ 64.6k · OSS | Content-focused web framework shipping zero client JavaScript by default with Islands architecture. |
| [Biome](https://biomejs.dev) ([details](https://vane.toolsaid.com/tool/biome/)) | Open Source | ★ 26.4k · Apache-2.0 | Fast Rust-powered formatter and linter for JavaScript, TypeScript, JSON, and CSS. |
| [Bruno](https://www.usebruno.com) ([details](https://vane.toolsaid.com/tool/bruno/)) | Open Source | ★ 48.9k · MIT | Fast, Git-friendly open-source API client storing collections directly on your filesystem. |
| [Bun](https://bun.sh) ([details](https://vane.toolsaid.com/tool/bun/)) | Open Source | ★ 97.4k · OSS | All-in-one JavaScript runtime, package manager, bundler, and test runner built for speed. |
| [DBeaver](https://dbeaver.io) ([details](https://vane.toolsaid.com/tool/dbeaver/)) | Open Source | ★ 52.7k · Apache-2.0 | Free universal open-source SQL client and database manager for 100+ databases. |
| [Deno](https://deno.com) ([details](https://vane.toolsaid.com/tool/deno/)) | Open Source | ★ 109k · MIT | Secure, modern runtime for JavaScript and TypeScript with built-in tooling and web APIs. |
| [DevToys](https://devtoys.app) ([details](https://vane.toolsaid.com/tool/devtoys/)) | Open Source | ★ 32.4k · MIT | Offline Swiss Army knife for developers featuring formatters, encoders, converters, and testers. |
| [Digital Scholar Schema Generator](https://digitalscholar.in/schema-generator-tools/) ([details](https://vane.toolsaid.com/tool/digital-scholar-schema-generator/)) | Free | — | Generate copyable Schema.org JSON-LD from browser forms for articles and other common page types. |
| [Forgejo](https://forgejo.org) ([details](https://vane.toolsaid.com/tool/forgejo/)) | Open Source | OSS | Community-governed, lightweight self-hosted Git software forge focused on independence. |
| [Ghostty](https://ghostty.org) ([details](https://vane.toolsaid.com/tool/ghostty/)) | Open Source | ★ 65.2k · MIT | Fast, feature-rich, native cross-platform terminal emulator built in Zig. |
| [Gitea](https://about.gitea.com) ([details](https://vane.toolsaid.com/tool/gitea/)) | Open Source | ★ 59.6k · MIT | Lightweight self-hosted Git forge in Go with issues, pull requests, packages, and CI Actions. |
| [Hoppscotch](https://hoppscotch.io) ([details](https://vane.toolsaid.com/tool/hoppscotch/)) | Open Source | ★ 81.1k · MIT | Open-source API development ecosystem for testing REST, GraphQL, WebSocket, and MQTT. |
| [Laravel Go](https://laravel.com/go/) ([details](https://vane.toolsaid.com/tool/laravel-go/)) | Open Source | ★ 2.2k · MIT | Laravel's developer experience meets the speed and concurrency of Go. |
| [Meilisearch](https://www.meilisearch.com) ([details](https://vane.toolsaid.com/tool/meilisearch/)) | Open Source | ★ 60.2k · OSS | Lightning-fast, typo-tolerant open-source search engine written in Rust. |
| [Neovim](https://neovim.io) ([details](https://vane.toolsaid.com/tool/neovim/)) | Open Source | ★ 104k · OSS | Hyperextensible Vim-based modal text editor built for speed, LSP, and Lua plugins. |
| [Playwright](https://playwright.dev) ([details](https://vane.toolsaid.com/tool/playwright/)) | Open Source | ★ 102k · Apache-2.0 | Reliable cross-browser end-to-end testing and automation for Chromium, Firefox, and WebKit. |
| [PocketBase](https://pocketbase.io) ([details](https://vane.toolsaid.com/tool/pocketbase/)) | Open Source | ★ 61.5k · MIT | Open-source Go backend in a single file with embedded SQLite, realtime APIs, and admin UI. |
| [Soloknuckle](https://github.com/z99wE/soloknuckle) ([details](https://vane.toolsaid.com/tool/soloknuckle/)) | Open Source | ISC | Zero-config production hygiene checks before AI coding agents ship. |
| [Supabase](https://supabase.com) ([details](https://vane.toolsaid.com/tool/supabase/)) | Freemium | ★ 116k · Apache-2.0 | Open-source Postgres development platform with auth, instant APIs, storage, and edge functions. |
| [Tauri](https://v2.tauri.app) ([details](https://vane.toolsaid.com/tool/tauri/)) | Open Source | ★ 114k · Apache-2.0 | Build lightweight, secure cross-platform desktop and mobile apps with Rust and web UIs. |
| [ToolsAid](https://toolsaid.com) ([details](https://vane.toolsaid.com/tool/toolsaid-core/)) | Free | — | 85+ free, privacy-focused developer, PDF, image, and SEO tools running locally in your browser. |
| [ToolsAid cURL to Code](https://toolsaid.com/curl-to-code) ([details](https://vane.toolsaid.com/tool/toolsaid-curl-to-code/)) | Free | — | Convert cURL commands to Fetch, Axios, Python, Go, PHP, Rust, Java, and C# privately. |
| [ToolsAid JSON Formatter](https://toolsaid.com/json-formatter) ([details](https://vane.toolsaid.com/tool/toolsaid-json-formatter/)) | Free | — | Beautify, validate, and minify JSON instantly in your browser with 100% client-side privacy. |
| [ToolsAid JWT Decoder](https://toolsaid.com/jwt-decoder) ([details](https://vane.toolsaid.com/tool/toolsaid-jwt-decoder/)) | Free | — | Free JWT decoder and debugger to securely inspect token headers and payload claims locally. |
| [Vite](https://vite.dev) ([details](https://vane.toolsaid.com/tool/vite/)) | Open Source | ★ 84.5k · MIT | Next-generation frontend build tool with instant ESM dev server and Rollup bundling. |
| [VSCodium](https://vscodium.com) ([details](https://vane.toolsaid.com/tool/vscodium/)) | Open Source | ★ 34.5k · MIT | Community-driven, telemetry-free MIT binary builds of Visual Studio Code. |
| [Zed](https://zed.dev) ([details](https://vane.toolsaid.com/tool/zed/)) | Open Source | ★ 96.7k · OSS | High-performance, multiplayer open-source code editor written in Rust. |

### DevOps

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [authentik](https://goauthentik.io) ([details](https://vane.toolsaid.com/tool/authentik/)) | Open Source | ★ 26.7k · OSS | Self-hosted identity provider supporting SSO, OAuth2, OIDC, SAML, LDAP, and passkeys. |
| [Caddy](https://caddyserver.com) ([details](https://vane.toolsaid.com/tool/caddy/)) | Open Source | ★ 80.2k · Apache-2.0 | Fast, extensible Go web server and reverse proxy with automatic HTTPS out of the box. |
| [Coolify](https://coolify.io) ([details](https://vane.toolsaid.com/tool/coolify/)) | Open Source | ★ 68.3k · Apache-2.0 | Self-hostable open-source PaaS alternative to Heroku, Netlify, and Vercel. |
| [Docker Engine](https://www.docker.com) ([details](https://vane.toolsaid.com/tool/docker/)) | Freemium | ★ 72.4k · Apache-2.0 | Industry-standard containerization runtime and CLI for packaging reproducible apps. |
| [Dokploy](https://dokploy.com) ([details](https://vane.toolsaid.com/tool/dokploy/)) | Open Source | ★ 39.1k · OSS | Open-source self-hosted deployment platform for apps, Docker Compose, and databases. |
| [Grafana](https://grafana.com) ([details](https://vane.toolsaid.com/tool/grafana/)) | Open Source | ★ 78.5k · AGPL-3.0 | Open-source observability dashboards for visualizing metrics, logs, and traces. |
| [Headscale](https://headscale.net) ([details](https://vane.toolsaid.com/tool/headscale/)) | Open Source | ★ 46.8k · BSD-3-Clause | Open-source, self-hosted control server implementation for standard Tailscale clients. |
| [Nginx Proxy Manager](https://nginxproxymanager.com) ([details](https://vane.toolsaid.com/tool/nginx-proxy-manager/)) | Open Source | ★ 35.0k · MIT | Simple web UI for managing Nginx reverse proxies and automatic Let's Encrypt SSL certs. |
| [Podman](https://podman.io) ([details](https://vane.toolsaid.com/tool/podman/)) | Open Source | ★ 33.5k · Apache-2.0 | Daemonless, rootless OCI container engine with drop-in Docker CLI compatibility. |
| [Portainer](https://www.portainer.io) ([details](https://vane.toolsaid.com/tool/portainer/)) | Freemium | ★ 39.0k · Zlib | Lightweight container management UI for Docker, Docker Swarm, and Kubernetes. |
| [Prometheus](https://prometheus.io) ([details](https://vane.toolsaid.com/tool/prometheus/)) | Open Source | ★ 68.4k · Apache-2.0 | Cloud-native time-series monitoring system with PromQL querying and pull-based alerts. |
| [Tailscale](https://tailscale.com) ([details](https://vane.toolsaid.com/tool/tailscale/)) | Freemium | ★ 40.8k · BSD-3-Clause | Zero-config WireGuard mesh VPN for connecting devices, homelabs, and private servers. |
| [Traefik](https://traefik.io) ([details](https://vane.toolsaid.com/tool/traefik/)) | Open Source | ★ 66.0k · MIT | Cloud-native open-source reverse proxy and edge router with automatic HTTPS. |
| [Uptime Kuma](https://uptime.kuma.pet) ([details](https://vane.toolsaid.com/tool/uptime-kuma/)) | Open Source | ★ 95.5k · MIT | Fancy self-hosted uptime monitoring tool with status pages and 90+ alert channels. |

### Education

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Parle French Sound Chart](https://getparle.app/french-sound-chart/) ([details](https://vane.toolsaid.com/tool/parle-french-sound-chart/)) | Free | — | Look up 35 French sounds by spelling or IPA and listen to examples in your browser. |

### Productivity

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [AFFiNE](https://affine.pro) ([details](https://vane.toolsaid.com/tool/affine/)) | Freemium | ★ 82.9k · OSS | Open-source workspace combining docs, whiteboards, and databases in a local-first app. |
| [Anytype](https://anytype.io) ([details](https://vane.toolsaid.com/tool/anytype/)) | Free | ★ 9.2k · OSS | Encrypted, peer-to-peer local-first workspace for notes, objects, and personal wikis. |
| [AppFlowy](https://appflowy.io) ([details](https://vane.toolsaid.com/tool/appflowy/)) | Open Source | ★ 80.4k · AGPL-3.0 | Open-source, local-first Notion alternative built with Rust and Flutter. |
| [Baserow](https://baserow.io) ([details](https://vane.toolsaid.com/tool/baserow/)) | Open Source | ★ 6.6k · OSS | Open-source no-code database and application builder you can self-host via Docker. |
| [Cal.com](https://cal.com) ([details](https://vane.toolsaid.com/tool/cal-com/)) | Freemium | ★ 50.8k · MIT | Open-source scheduling infrastructure for individuals, teams, and developer platforms. |
| [Joplin](https://joplinapp.org) ([details](https://vane.toolsaid.com/tool/joplin/)) | Open Source | ★ 57.6k · OSS | Privacy-first open-source Markdown note-taking and to-do app with E2EE sync. |
| [Logseq](https://logseq.com) ([details](https://vane.toolsaid.com/tool/logseq/)) | Open Source | ★ 45.9k · AGPL-3.0 | Privacy-first, open-source outliner and knowledge graph stored in plain-text files. |
| [Mattermost](https://mattermost.com) ([details](https://vane.toolsaid.com/tool/mattermost/)) | Open Source | ★ 39.9k · OSS | Self-hosted, extensible team messaging and incident collaboration hub for engineers. |
| [n8n](https://n8n.io) ([details](https://vane.toolsaid.com/tool/n8n/)) | Freemium | ★ 214k · OSS | Fair-code workflow automation platform with 400+ integrations and native AI nodes. |
| [NocoDB](https://nocodb.com) ([details](https://vane.toolsaid.com/tool/nocodb/)) | Open Source | ★ 65.7k · OSS | Open-source Airtable alternative turning Postgres or MySQL into smart spreadsheets. |
| [Obsidian](https://obsidian.md) ([details](https://vane.toolsaid.com/tool/obsidian/)) | Freemium | — | Private, local-first Markdown knowledge base with graph view, backlinks, and plugins. |
| [Orkas](https://orkas.ai/?source=gh_toolvane) ([details](https://vane.toolsaid.com/tool/orkas/)) | Freemium | ★ 7.4k · MIT | Coordinate an AI team to turn project materials into reports, slides, and media. |
| [Outline](https://www.getoutline.com) ([details](https://vane.toolsaid.com/tool/outline/)) | Open Source | ★ 41.6k · OSS | Fast, collaborative team knowledge base and Markdown wiki with instant search. |
| [Plane](https://plane.so) ([details](https://vane.toolsaid.com/tool/plane/)) | Freemium | ★ 64.2k · AGPL-3.0 | Open-source project management tool for tracking issues, sprints, and product roadmaps. |
| [ToolsAid PDF Merger](https://toolsaid.com/pdf-merger) ([details](https://vane.toolsaid.com/tool/toolsaid-pdf-merger/)) | Free | — | Combine multiple PDF files securely in your browser with drag-and-drop reordering and zero uploads. |
| [ToolsAid Typing](https://typing.toolsaid.com) ([details](https://vane.toolsaid.com/tool/toolsaid-typing/)) | Free | Verified | Free, zero-signup typing tutor with Bangla, Bijoy & Hindi support. |

### Security & Privacy

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [Bitwarden](https://bitwarden.com) ([details](https://vane.toolsaid.com/tool/bitwarden/)) | Freemium | ★ 14.4k · OSS | Audited open-source password and passkey manager with zero-knowledge encryption. |
| [Cryptomator](https://cryptomator.org) ([details](https://vane.toolsaid.com/tool/cryptomator/)) | Open Source | ★ 16.7k · GPL-3.0 | Open-source client-side file encryption for Google Drive, Dropbox, OneDrive, and USBs. |
| [KeePassXC](https://keepassxc.org) ([details](https://vane.toolsaid.com/tool/keepassxc/)) | Open Source | ★ 30.6k · OSS | Cross-platform offline password manager storing AES-encrypted KDBX vaults locally. |
| [Proton Pass](https://proton.me/pass) ([details](https://vane.toolsaid.com/tool/proton-pass/)) | Freemium | OSS | Open-source encrypted password manager with built-in hide-my-email aliases and 2FA. |

### Utilities

| Tool | Pricing | Highlights | Summary |
| --- | --- | --- | --- |
| [CyberChef](https://gchq.github.io/CyberChef) ([details](https://vane.toolsaid.com/tool/cyberchef/)) | Open Source | ★ 36.7k · Apache-2.0 | Browser-based cyber Swiss Army knife for encryption, encoding, compression, and data analysis. |
| [DeedArc Bridging Finance Calculator](https://deedarc.com/quote/) ([details](https://vane.toolsaid.com/tool/deedarc-bridging-finance-calculator/)) | Free | — | Estimate net proceeds, borrowing costs and repayment gaps for UK companies considering short-term property finance. |
| [Digital Scholar Freelance Pricing Calculator](https://digitalscholar.in/blog/freelance-digital-marketing-rates-in-india/#freelance-price-calculator-and-pricing-templates) ([details](https://vane.toolsaid.com/tool/digital-scholar-freelance-pricing-calculator/)) | Free | — | Calculate an INR hourly floor, a project quote with a revision buffer, and an ad management fee. |
| [IT-Tools](https://it-tools.tech) ([details](https://vane.toolsaid.com/tool/it-tools/)) | Open Source | ★ 41.5k · GPL-3.0 | Collection of 70+ handy browser-based utilities for developers and IT professionals. |
| [Klakk](https://tryklakk.com/en/download/) ([details](https://vane.toolsaid.com/tool/klakk/)) | Paid | — | Hear mechanical keyboard sounds as you type on a Mac or Windows PC. |
| [LocalSend](https://localsend.org) ([details](https://vane.toolsaid.com/tool/localsend/)) | Open Source | ★ 104k · Apache-2.0 | Free, open-source cross-platform file sharing over local Wi-Fi—no internet required. |
| [Stirling-PDF](https://www.stirlingpdf.com) ([details](https://vane.toolsaid.com/tool/stirling-pdf/)) | Open Source | ★ 98.8k · OSS | Self-hosted all-in-one local web app for merging, splitting, OCR, and editing PDFs. |
| [Syncthing](https://syncthing.net) ([details](https://vane.toolsaid.com/tool/syncthing/)) | Open Source | ★ 91.7k · MPL-2.0 | Continuous, encrypted peer-to-peer file synchronization across all your devices. |
| [ToolsAid QR Code Generator](https://toolsaid.com/qr-code-generator) ([details](https://vane.toolsaid.com/tool/toolsaid-qr-code-generator/)) | Free | — | Free custom QR code generator with logo support, custom colors, frames, and crisp SVG export. |

<!-- TOOLVANE:CATALOG:END -->
