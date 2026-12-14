package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunBuildEndToEnd(t *testing.T) {
	outDir := t.TempDir()
	rootDir := filepath.Join("..", "..")

	stats, err := runBuild(buildConfig{
		DataDir:      filepath.Join(rootDir, "data", "tools"),
		StatsPath:    filepath.Join(rootDir, "data", "github-stats.json"),
		VerifiedPath: filepath.Join(rootDir, "data", "verified-badges.json"),
		StacksDir:    filepath.Join(rootDir, "data", "stacks"),
		TemplatesDir: filepath.Join(rootDir, "templates"),
		StaticDir:    filepath.Join(rootDir, "static"),
		OutDir:       outDir,
		BaseURL:      "https://toolvane.example.com/",
		IndexNowKey:  defaultIndexNowKey,
	})
	if err != nil {
		t.Fatalf("runBuild failed: %v", err)
	}

	if stats.ToolsCount < 2 {
		t.Fatalf("expected at least 2 tools, got %d", stats.ToolsCount)
	}
	if stats.FeaturedCount < 1 {
		t.Fatalf("expected at least 1 featured tool, got %d", stats.FeaturedCount)
	}

	expectedFiles := []string{
		filepath.Join(outDir, "index.html"),
		filepath.Join(outDir, "page", "2", "index.html"),
		filepath.Join(outDir, "404.html"),
		filepath.Join(outDir, "tool", "toolsaid-typing", "index.html"),
		filepath.Join(outDir, "tool", "toolsaid-core", "index.html"),
		filepath.Join(outDir, "category", "developer-tools", "index.html"),
		filepath.Join(outDir, "alternatives", "postman", "index.html"),
		filepath.Join(outDir, "alternatives", "notion", "index.html"),
		filepath.Join(outDir, "alternatives", "index.html"),
		filepath.Join(outDir, "compare", "index.html"),
		filepath.Join(outDir, "compare", "bruno-vs-hoppscotch", "index.html"),
		filepath.Join(outDir, "stacks", "index.html"),
		filepath.Join(outDir, "stacks", "self-hosted-starter", "index.html"),
		filepath.Join(outDir, "tags", "index.html"),
		filepath.Join(outDir, "tag", "self-hosted", "index.html"),
		filepath.Join(outDir, "open-source", "index.html"),
		filepath.Join(outDir, "free", "index.html"),
		filepath.Join(outDir, "top", "index.html"),
		filepath.Join(outDir, "changelog", "index.html"),
		filepath.Join(outDir, "submit", "index.html"),
		filepath.Join(outDir, "about", "index.html"),
		filepath.Join(outDir, "badges", "index.html"),
		filepath.Join(outDir, "privacy", "index.html"),
		filepath.Join(outDir, "terms", "index.html"),
		filepath.Join(outDir, "contact", "index.html"),
		filepath.Join(outDir, "search-index.json"),
		filepath.Join(outDir, "api", "tools.json"),
		filepath.Join(outDir, "llms.txt"),
		filepath.Join(outDir, "sitemap.xml"),
		filepath.Join(outDir, "rss.xml"),
		filepath.Join(outDir, "manifest.webmanifest"),
		filepath.Join(outDir, "robots.txt"),
		filepath.Join(outDir, defaultIndexNowKey+".txt"),
		filepath.Join(outDir, "_headers"),
		filepath.Join(outDir, "favicon.ico"),
		filepath.Join(outDir, "static", "styles.css"),
		filepath.Join(outDir, "static", "app.js"),
		filepath.Join(outDir, "static", "badge.svg"),
		filepath.Join(outDir, "static", "badge-light.svg"),
		filepath.Join(outDir, "static", "favicon.svg"),
		filepath.Join(outDir, "static", "favicon-48x48.png"),
		filepath.Join(outDir, "static", "favicon-96x96.png"),
		filepath.Join(outDir, "static", "apple-touch-icon.png"),
		filepath.Join(outDir, "static", "icon-192.png"),
		filepath.Join(outDir, "static", "icon-512.png"),
		filepath.Join(outDir, "static", "og-image.png"),
	}
	for _, f := range expectedFiles {
		info, err := os.Stat(f)
		if err != nil {
			t.Errorf("expected generated file %s: %v", f, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("expected non-empty generated file %s", f)
		}
	}

	keyBytes, err := os.ReadFile(filepath.Join(outDir, defaultIndexNowKey+".txt"))
	if err != nil {
		t.Fatalf("read indexnow key file: %v", err)
	}
	if string(keyBytes) != defaultIndexNowKey {
		t.Errorf("indexnow key file = %q, want %q", string(keyBytes), defaultIndexNowKey)
	}

	// Verify search-index.json parses cleanly and uses forward-slash paths.
	searchBytes, err := os.ReadFile(filepath.Join(outDir, "search-index.json"))
	if err != nil {
		t.Fatalf("read search-index.json: %v", err)
	}
	var entries []SearchEntry
	if err := json.Unmarshal(searchBytes, &entries); err != nil {
		t.Fatalf("invalid search-index.json: %v", err)
	}
	if len(entries) != stats.ToolsCount {
		t.Fatalf("expected %d search entries, got %d", stats.ToolsCount, len(entries))
	}
	for _, entry := range entries {
		if strings.Contains(entry.Path, `\`) {
			t.Errorf("search entry path %q contains backslash", entry.Path)
		}
		if !strings.HasPrefix(entry.Path, "/tool/") {
			t.Errorf("unexpected search entry path %q", entry.Path)
		}
		if entry.URL == "" || entry.Initials == "" || entry.AvatarGradient == "" || entry.SubmittedAt == "" {
			t.Errorf("search entry %q missing enriched card fields", entry.Slug)
		}
	}

	// Verify sitemap.xml parses cleanly and contains canonical forward-slash URLs.
	sitemapBytes, err := os.ReadFile(filepath.Join(outDir, "sitemap.xml"))
	if err != nil {
		t.Fatalf("read sitemap.xml: %v", err)
	}
	var urlSet SitemapURLSet
	if err := xml.Unmarshal(sitemapBytes, &urlSet); err != nil {
		t.Fatalf("invalid sitemap.xml: %v", err)
	}
	stackURLs := 0
	if stats.StacksCount > 0 {
		stackURLs = 1 + stats.StacksCount
	}
	if len(urlSet.URLs) != 14+stats.CategoriesCount+stats.IndexableAlternativesCount+stats.ComparisonsCount+stackURLs+stats.TagsCount+stats.ToolsCount {
		t.Fatalf("unexpected sitemap URL count: got %d", len(urlSet.URLs))
	}
	sitemapStr := string(sitemapBytes)
	if !strings.Contains(sitemapStr, "https://toolvane.example.com/alternatives/postman/") {
		t.Errorf("sitemap.xml missing multi-tool alternatives/postman/")
	}
	if strings.Contains(sitemapStr, "https://toolvane.example.com/alternatives/airdrop/") {
		t.Errorf("sitemap.xml should omit 1-tool thin alternatives/airdrop/")
	}
	for _, u := range urlSet.URLs {
		if strings.Contains(u.Loc, `\`) {
			t.Errorf("sitemap loc %q contains backslash", u.Loc)
		}
		if !strings.HasPrefix(u.Loc, "https://toolvane.example.com/") {
			t.Errorf("unexpected sitemap loc %q", u.Loc)
		}
	}

	// Verify index.html references cache-busted /static/app.js?v= and rel="next" pagination
	indexHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	indexHTML := string(indexHTMLBytes)
	if !strings.Contains(indexHTML, `/static/app.js?v=`) {
		t.Errorf("index.html missing cache-busted /static/app.js?v= script reference")
	}
	if !strings.Contains(indexHTML, `/static/styles.css?v=`) {
		t.Errorf("index.html missing cache-busted /static/styles.css?v= stylesheet link")
	}
	if strings.Contains(indexHTML, `cdn.tailwindcss.com`) {
		t.Errorf("index.html should not reference Tailwind Play CDN")
	}
	if !strings.Contains(indexHTML, `<link rel="next" href="https://toolvane.example.com/page/2/">`) {
		t.Errorf("index.html missing rel=next pagination link")
	}
	if !strings.Contains(indexHTML, `id="export-shelf-md-btn"`) || !strings.Contains(indexHTML, `id="export-shelf-json-btn"`) {
		t.Errorf("index.html missing My Shelf export buttons")
	}

	// Verify hub index and SEO collection pages
	hubChecks := []struct {
		rel  string
		want string
	}{
		{filepath.Join("alternatives", "index.html"), "Alternatives Directory"},
		{filepath.Join("compare", "index.html"), `id="interactive-compare"`},
		{filepath.Join("tags", "index.html"), "Browse Tools by Tag"},
		{filepath.Join("open-source", "index.html"), "Best Open-Source Developer"},
		{filepath.Join("free", "index.html"), "Best Free &amp; Zero-Cost Tools"},
		{filepath.Join("top", "index.html"), "Top Open-Source Tools Leaderboard"},
		{filepath.Join("about", "index.html"), "About ToolVane"},
		{filepath.Join("badges", "index.html"), `id="badges-generator"`},
		{filepath.Join("privacy", "index.html"), "Privacy Policy"},
		{filepath.Join("terms", "index.html"), "Terms of Use"},
		{filepath.Join("contact", "index.html"), "Contact &amp; Listing Support"},
	}
	for _, hc := range hubChecks {
		b, err := os.ReadFile(filepath.Join(outDir, hc.rel))
		if err != nil {
			t.Errorf("read %s: %v", hc.rel, err)
			continue
		}
		if !strings.Contains(string(b), hc.want) {
			t.Errorf("%s missing expected %q", hc.rel, hc.want)
		}
	}

	// Verify curated stack page contains stack title, CollectionPage JSON-LD, and Save Stack button
	stackHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "stacks", "self-hosted-starter", "index.html"))
	if err != nil {
		t.Fatalf("read stacks/self-hosted-starter/index.html: %v", err)
	}
	stackHTML := string(stackHTMLBytes)
	for _, want := range []string{`Self-Hosted DevOps Starter Stack`, `"CollectionPage"`, `data-save-stack=`} {
		if !strings.Contains(stackHTML, want) {
			t.Errorf("stack page missing %q", want)
		}
	}

	page2HTMLBytes, err := os.ReadFile(filepath.Join(outDir, "page", "2", "index.html"))
	if err != nil {
		t.Fatalf("read page/2/index.html: %v", err)
	}
	page2HTML := string(page2HTMLBytes)
	if !strings.Contains(page2HTML, `<link rel="canonical" href="https://toolvane.example.com/page/2/">`) {
		t.Errorf("page 2 missing canonical link")
	}
	if !strings.Contains(page2HTML, `<link rel="prev" href="https://toolvane.example.com/">`) {
		t.Errorf("page 2 missing rel=prev pagination link")
	}

	// Verify alternatives page contains BreadcrumbList and CollectionPage JSON-LD
	altHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "alternatives", "postman", "index.html"))
	if err != nil {
		t.Fatalf("read alternatives/postman/index.html: %v", err)
	}
	altHTML := string(altHTMLBytes)
	for _, want := range []string{`"BreadcrumbList"`, `"CollectionPage"`, `Bruno`, `Hoppscotch`, `name="robots" content="index, follow`} {
		if !strings.Contains(altHTML, want) {
			t.Errorf("alternatives page missing %q", want)
		}
	}

	thinAltBytes, err := os.ReadFile(filepath.Join(outDir, "alternatives", "airdrop", "index.html"))
	if err != nil {
		t.Fatalf("read alternatives/airdrop/index.html: %v", err)
	}
	if !strings.Contains(string(thinAltBytes), `<meta name="robots" content="noindex, follow">`) {
		t.Errorf("thin 1-tool alternatives page missing noindex, follow directive")
	}

	// Verify GitHub stars on bruno tool page dynamically from data/github-stats.json
	statsRaw, err := os.ReadFile(filepath.Join(rootDir, "data", "github-stats.json"))
	if err != nil {
		t.Fatalf("read data/github-stats.json: %v", err)
	}
	var ghStats map[string]GitHubStat
	if err := json.Unmarshal(statsRaw, &ghStats); err != nil {
		t.Fatalf("decode data/github-stats.json: %v", err)
	}
	wantStars := formatStars(ghStats["bruno"].Stars)
	if wantStars == "" {
		t.Fatalf("expected non-empty star count for bruno in data/github-stats.json")
	}

	brunoHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "tool", "bruno", "index.html"))
	if err != nil {
		t.Fatalf("read tool/bruno/index.html: %v", err)
	}
	brunoHTML := string(brunoHTMLBytes)
	if !strings.Contains(brunoHTML, wantStars) {
		t.Errorf("tool/bruno/index.html missing formatted GitHub stars count %q", wantStars)
	}

	// Verify tag, changelog, and submit pages render cleanly
	submitHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "submit", "index.html"))
	if err != nil {
		t.Fatalf("read submit/index.html: %v", err)
	}
	if !strings.Contains(string(submitHTMLBytes), `id="submit-builder"`) || !strings.Contains(string(submitHTMLBytes), `id="sf-verify"`) {
		t.Errorf("submit/index.html missing #submit-builder or #sf-verify")
	}

	changelogHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "changelog", "index.html"))
	if err != nil {
		t.Fatalf("read changelog/index.html: %v", err)
	}
	if !strings.Contains(string(changelogHTMLBytes), "ToolVane Changelog") {
		t.Errorf("changelog/index.html missing expected heading")
	}

	tagHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "tag", "self-hosted", "index.html"))
	if err != nil {
		t.Fatalf("read tag/self-hosted/index.html: %v", err)
	}
	if !strings.Contains(string(tagHTMLBytes), "#self-hosted") {
		t.Errorf("tag/self-hosted/index.html missing #self-hosted heading")
	}

	// Verify comparison page renders side-by-side matrix and FAQPage JSON-LD
	cmpHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "compare", "bruno-vs-hoppscotch", "index.html"))
	if err != nil {
		t.Fatalf("read compare/bruno-vs-hoppscotch/index.html: %v", err)
	}
	cmpHTML := string(cmpHTMLBytes)
	for _, want := range []string{`Bruno`, `Hoppscotch`, `"FAQPage"`, `"BreadcrumbList"`} {
		if !strings.Contains(cmpHTML, want) {
			t.Errorf("compare page missing %q", want)
		}
	}

	// Verify llms.txt and api/tools.json outputs
	llmsBytes, err := os.ReadFile(filepath.Join(outDir, "llms.txt"))
	if err != nil {
		t.Fatalf("read llms.txt: %v", err)
	}
	llmsText := string(llmsBytes)
	if !strings.Contains(llmsText, "# ToolVane") || !strings.Contains(llmsText, "/api/tools.json") {
		t.Errorf("llms.txt missing expected heading or API endpoint")
	}

	apiBytes, err := os.ReadFile(filepath.Join(outDir, "api", "tools.json"))
	if err != nil {
		t.Fatalf("read api/tools.json: %v", err)
	}
	var apiCatalog APICatalog
	if err := json.Unmarshal(apiBytes, &apiCatalog); err != nil {
		t.Fatalf("invalid api/tools.json: %v", err)
	}
	if apiCatalog.TotalTools != stats.ToolsCount || len(apiCatalog.Tools) != stats.ToolsCount {
		t.Fatalf("api/tools.json tool count mismatch: total=%d len=%d want=%d", apiCatalog.TotalTools, len(apiCatalog.Tools), stats.ToolsCount)
	}

	// Verify rss.xml parses cleanly.
	rssBytes, err := os.ReadFile(filepath.Join(outDir, "rss.xml"))
	if err != nil {
		t.Fatalf("read rss.xml: %v", err)
	}
	var rss RSSFeed
	if err := xml.Unmarshal(rssBytes, &rss); err != nil {
		t.Fatalf("invalid rss.xml: %v", err)
	}
	if len(rss.Channel.Items) != stats.ToolsCount {
		t.Fatalf("expected %d RSS items, got %d", stats.ToolsCount, len(rss.Channel.Items))
	}

	// Verify tool HTML has rich @graph JSON-LD, og:image, and uncorrupted ToolVane badge snippet.
	toolHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "tool", "toolsaid-typing", "index.html"))
	if err != nil {
		t.Fatalf("read tool page: %v", err)
	}
	toolHTML := string(toolHTMLBytes)
	for _, want := range []string{
		`<script type="application/ld+json">`,
		`"BreadcrumbList"`,
		`"SoftwareApplication"`,
		`"FAQPage"`,
		`https://toolvane.example.com/static/og-image.png`,
		`[![Featured on ToolVane](https://toolvane.example.com/static/badge.svg)](https://toolvane.example.com/tool/toolsaid-typing/)`,
	} {
		if !strings.Contains(toolHTML, want) {
			t.Errorf("tool page missing %q", want)
		}
	}

	brunoAutoLogoHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "tool", "bruno", "index.html"))
	if err != nil {
		t.Fatalf("read bruno tool page: %v", err)
	}
	if !strings.Contains(string(brunoAutoLogoHTMLBytes), "https://avatars.githubusercontent.com/usebruno?s=96") {
		t.Errorf("tool/bruno/index.html missing automatic GitHub org avatar logo")
	}

	manifestBytes, err := os.ReadFile(filepath.Join(outDir, "manifest.webmanifest"))
	if err != nil {
		t.Fatalf("read manifest.webmanifest: %v", err)
	}
	manifestStr := string(manifestBytes)
	for _, wantIcon := range []string{"/static/favicon.svg", "/static/icon-192.png", "/static/icon-512.png"} {
		if !strings.Contains(manifestStr, wantIcon) {
			t.Errorf("manifest.webmanifest missing %q icon", wantIcon)
		}
	}
}

func TestValidationRejectsInvalidInputs(t *testing.T) {
	validTool := func(slug, category string) string {
		return `{
  "name": "Sample Tool",
  "slug": "` + slug + `",
  "url": "https://` + strings.ToLower(slug) + `.example.com",
  "tagline": "Fast utility for developers.",
  "description": "A clean developer utility with zero setup.",
  "category": "` + category + `",
  "pricing": "Free",
  "open_source": true,
  "repo_url": "",
  "tags": ["cli", "dev"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`
	}

	tests := []struct {
		name      string
		files     map[string]string
		wantError string
	}{
		{
			name: "unknown JSON field",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["cli"],
  "featured": false,
  "submitted_at": "2026-12-03",
  "extra": "not-allowed"
}`,
			},
			wantError: "invalid JSON",
		},
		{
			name: "slug mismatch with filename",
			files: map[string]string{
				"wrong-name.json": validTool("sample-tool", "Developer Tools"),
			},
			wantError: "must match filename",
		},
		{
			name: "invalid slug format",
			files: map[string]string{
				"Bad_Slug.json": validTool("Bad_Slug", "Developer Tools"),
			},
			wantError: "slug must match",
		},
		{
			name: "invalid url scheme",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "javascript:alert(1)",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["cli"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "must use https:// scheme",
		},
		{
			name: "invalid repo_url scheme",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": true,
  "repo_url": "ftp://example.com/repo",
  "tags": ["cli"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "repo_url must use https:// scheme",
		},
		{
			name: "duplicate url across files",
			files: map[string]string{
				"tool-one.json": validTool("tool-one", "Developer Tools"),
				"tool-two.json": `{
  "name": "Tool Two",
  "slug": "tool-two",
  "url": "https://tool-one.example.com/",
  "tagline": "Second tool with duplicate URL.",
  "description": "Duplicate URL test.",
  "category": "Productivity",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["dev"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "duplicate url",
		},
		{
			name: "duplicate url with www and query string",
			files: map[string]string{
				"tool-one.json": `{
  "name": "Tool One",
  "slug": "tool-one",
  "url": "https://example.com/",
  "tagline": "First tool.",
  "description": "First tool description.",
  "category": "Productivity",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["dev"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
				"tool-two.json": `{
  "name": "Tool Two",
  "slug": "tool-two",
  "url": "https://www.example.com/?source=ref",
  "tagline": "Duplicate URL with www and query.",
  "description": "Duplicate URL test.",
  "category": "Productivity",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["dev"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "duplicate url",
		},
		{
			name: "duplicate repo_url across files",
			files: map[string]string{
				"tool-one.json": `{
  "name": "Tool One",
  "slug": "tool-one",
  "url": "https://app-one.example.com",
  "tagline": "First OSS tool.",
  "description": "First OSS description.",
  "category": "Developer Tools",
  "pricing": "Open Source",
  "open_source": true,
  "repo_url": "https://github.com/example/app",
  "tags": ["oss"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
				"tool-two.json": `{
  "name": "Tool Two",
  "slug": "tool-two",
  "url": "https://app-two.example.com",
  "tagline": "Duplicate repo_url with .git suffix.",
  "description": "Duplicate repo_url test.",
  "category": "Developer Tools",
  "pricing": "Open Source",
  "open_source": true,
  "repo_url": "https://github.com/example/app.git",
  "tags": ["oss"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "duplicate repo_url",
		},
		{
			name: "invalid pricing value",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Enterprise",
  "open_source": false,
  "repo_url": "",
  "tags": ["cli"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "pricing must be one of",
		},
		{
			name: "invalid submitted_at date",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["cli"],
  "featured": false,
  "submitted_at": "12/03/2026"
}`,
			},
			wantError: "submitted_at must be a valid YYYY-MM-DD date",
		},
		{
			name: "empty tags slice",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": [],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "tags must contain between 1 and 6 items",
		},
		{
			name: "category slug collision",
			files: map[string]string{
				"tool-one.json": validTool("tool-one", "Dev Tools"),
				"tool-two.json": validTool("tool-two", "Dev-Tools"),
			},
			wantError: "collides on slug",
		},
		{
			name: "too many alternatives_to items",
			files: map[string]string{
				"sample-tool.json": `{
  "name": "Sample Tool",
  "slug": "sample-tool",
  "url": "https://example.com",
  "tagline": "Fast utility.",
  "description": "Longer description here.",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": false,
  "repo_url": "",
  "tags": ["cli"],
  "alternatives_to": ["A", "B", "C", "D", "E", "F", "G"],
  "featured": false,
  "submitted_at": "2026-12-03"
}`,
			},
			wantError: "alternatives_to must contain at most 6 items",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for fname, content := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, fname), []byte(content), 0644); err != nil {
					t.Fatalf("write test file %s: %v", fname, err)
				}
			}

			_, _, err := loadAndValidateTools(dir, "https://toolvane.example.com")
			if err == nil {
				t.Fatalf("expected validation error containing %q, got nil", tc.wantError)
			}
			if !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected error containing %q, got %q", tc.wantError, err.Error())
			}
		})
	}
}

func TestVerifiedBadgeRendering(t *testing.T) {
	outDir := t.TempDir()
	verifiedFile := filepath.Join(t.TempDir(), "verified-badges.json")
	if err := os.WriteFile(verifiedFile, []byte(`{"toolsaid-typing":{"verified":true,"source":"website","checked_at":"2026-12-04"}}`), 0644); err != nil {
		t.Fatalf("write verified file: %v", err)
	}

	rootDir := filepath.Join("..", "..")
	if _, err := runBuild(buildConfig{
		DataDir:      filepath.Join(rootDir, "data", "tools"),
		StatsPath:    filepath.Join(rootDir, "data", "github-stats.json"),
		VerifiedPath: verifiedFile,
		StacksDir:    filepath.Join(rootDir, "data", "stacks"),
		TemplatesDir: filepath.Join(rootDir, "templates"),
		StaticDir:    filepath.Join(rootDir, "static"),
		OutDir:       outDir,
		BaseURL:      "https://toolvane.example.com",
		IndexNowKey:  defaultIndexNowKey,
	}); err != nil {
		t.Fatalf("runBuild with verified file failed: %v", err)
	}

	toolHTMLBytes, err := os.ReadFile(filepath.Join(outDir, "tool", "toolsaid-typing", "index.html"))
	if err != nil {
		t.Fatalf("read verified tool html: %v", err)
	}
	if !strings.Contains(string(toolHTMLBytes), "Verified Listing") {
		t.Errorf("expected toolsaid-typing page to contain Verified Listing banner")
	}

	searchBytes, err := os.ReadFile(filepath.Join(outDir, "search-index.json"))
	if err != nil {
		t.Fatalf("read search-index.json: %v", err)
	}
	var entries []SearchEntry
	if err := json.Unmarshal(searchBytes, &entries); err != nil {
		t.Fatalf("decode search-index.json: %v", err)
	}
	foundVerified := false
	for _, entry := range entries {
		if entry.Slug == "toolsaid-typing" {
			foundVerified = entry.Verified
			break
		}
	}
	if !foundVerified {
		t.Errorf("expected search-index.json entry for toolsaid-typing to have verified=true")
	}
}

func TestGitHubHealthSignals(t *testing.T) {
	outDir := t.TempDir()
	statsFile := filepath.Join(t.TempDir(), "github-stats.json")
	recentPush := time.Now().UTC().AddDate(0, 0, -5).Format("2006-01-02")
	statsJSON := `{"bruno":{"stars":48731,"license":"MIT","updated_at":"` + recentPush + `","pushed_at":"` + recentPush + `","archived":false},"caddy":{"stars":79970,"license":"Apache-2.0","updated_at":"` + recentPush + `","pushed_at":"2020-01-01","archived":true}}`
	if err := os.WriteFile(statsFile, []byte(statsJSON), 0644); err != nil {
		t.Fatalf("write stats file: %v", err)
	}

	rootDir := filepath.Join("..", "..")
	if _, err := runBuild(buildConfig{
		DataDir:      filepath.Join(rootDir, "data", "tools"),
		StatsPath:    statsFile,
		VerifiedPath: filepath.Join(rootDir, "data", "verified-badges.json"),
		StacksDir:    filepath.Join(rootDir, "data", "stacks"),
		TemplatesDir: filepath.Join(rootDir, "templates"),
		StaticDir:    filepath.Join(rootDir, "static"),
		OutDir:       outDir,
		BaseURL:      "https://toolvane.example.com",
		IndexNowKey:  defaultIndexNowKey,
	}); err != nil {
		t.Fatalf("runBuild with health stats failed: %v", err)
	}

	brunoHTML, err := os.ReadFile(filepath.Join(outDir, "tool", "bruno", "index.html"))
	if err != nil {
		t.Fatalf("read bruno html: %v", err)
	}
	if !strings.Contains(string(brunoHTML), "Active &middot; "+recentPush) {
		t.Errorf("expected active repo badge with pushed date on bruno page")
	}

	caddyHTML, err := os.ReadFile(filepath.Join(outDir, "tool", "caddy", "index.html"))
	if err != nil {
		t.Fatalf("read caddy html: %v", err)
	}
	if !strings.Contains(string(caddyHTML), "Archived") {
		t.Errorf("expected Archived badge on caddy page")
	}
}

func TestUpdateReadmeCatalog(t *testing.T) {
	tempDir := t.TempDir()
	outDir := t.TempDir()
	readmePath := filepath.Join(tempDir, "README.md")
	initial := "# ToolVane\n\nIntro paragraph.\n\n## Catalog\n\n<!-- TOOLVANE:CATALOG:START -->\nold placeholder\n<!-- TOOLVANE:CATALOG:END -->\n\nFooter notes.\n"
	if err := os.WriteFile(readmePath, []byte(initial), 0644); err != nil {
		t.Fatalf("write temp README: %v", err)
	}

	rootDir := filepath.Join("..", "..")
	if _, err := runBuild(buildConfig{
		DataDir:      filepath.Join(rootDir, "data", "tools"),
		StatsPath:    filepath.Join(rootDir, "data", "github-stats.json"),
		VerifiedPath: filepath.Join(rootDir, "data", "verified-badges.json"),
		StacksDir:    filepath.Join(rootDir, "data", "stacks"),
		TemplatesDir: filepath.Join(rootDir, "templates"),
		StaticDir:    filepath.Join(rootDir, "static"),
		OutDir:       outDir,
		BaseURL:      "https://toolvane.example.com",
		IndexNowKey:  defaultIndexNowKey,
		UpdateReadme: true,
		ReadmePath:   readmePath,
	}); err != nil {
		t.Fatalf("runBuild with UpdateReadme failed: %v", err)
	}

	updatedBytes, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("read updated README: %v", err)
	}
	updated := string(updatedBytes)
	for _, want := range []string{
		"Intro paragraph.",
		"Footer notes.",
		"curated tools** across",
		"<details>",
		"<summary>",
		"[Bruno](https://www.usebruno.com)",
	} {
		if !strings.Contains(updated, want) {
			t.Errorf("updated README missing %q", want)
		}
	}
	if strings.Contains(updated, "old placeholder") {
		t.Errorf("updated README still contains old placeholder text")
	}
}

func TestResolveDefaultLogo(t *testing.T) {
	if got := resolveDefaultLogo("https://github.com/usebruno/bruno", "usebruno.com"); got != "https://avatars.githubusercontent.com/usebruno?s=96" {
		t.Errorf("github repo logo = %q, want usebruno GitHub avatar", got)
	}
	if got := resolveDefaultLogo("", "toolsaid.com"); got != "https://www.google.com/s2/favicons?sz=64&domain=toolsaid.com" {
		t.Errorf("website favicon logo = %q, want google s2 favicon", got)
	}
	if got := resolveDefaultLogo("https://gitlab.com/inkscape/inkscape", "inkscape.org"); got != "https://www.google.com/s2/favicons?sz=64&domain=inkscape.org" {
		t.Errorf("non-github repo logo = %q, want domain favicon", got)
	}
}
