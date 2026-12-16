package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	toolsPerPage                 = 18
	defaultIndexNowKey           = "d14b7ea84424455a8f006e42eb6e6dec"
	ahrefsIndexNowKey            = "r854tqda5dn4z6x4c4pbckchmw7eqs1y"
	minIndexableAlternativeTools = 2
)

var (
	slugRegex        = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	indexNowKeyRegex = regexp.MustCompile(`^[a-zA-Z0-9-]{8,128}$`)
	validPricing     = map[string]bool{
		"Free":        true,
		"Freemium":    true,
		"Open Source": true,
		"Paid":        true,
	}
)

// Tool represents a single tool entry stored in data/tools/<slug>.json
// along with computed fields used during rendering.
type Tool struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	URL         string   `json:"url"`
	Tagline     string   `json:"tagline"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Pricing     string   `json:"pricing"`
	OpenSource  bool     `json:"open_source"`
	RepoURL     string   `json:"repo_url"`
	Tags           []string `json:"tags"`
	AlternativesTo []string `json:"alternatives_to,omitempty"`
	Featured       bool     `json:"featured"`
	Verified       bool     `json:"verified,omitempty"`
	Logo           string   `json:"logo,omitempty"`
	SubmittedAt    string   `json:"submitted_at"`

	// Derived fields populated at build time (ignored during JSON decoding).
	CategorySlug     string            `json:"-"`
	Domain           string            `json:"-"`
	Initials         string            `json:"-"`
	AvatarGradient   string            `json:"-"`
	Path             string            `json:"-"`
	CanonicalURL     string            `json:"-"`
	SearchText       string            `json:"-"`
	AlternativeLinks []AlternativeLink `json:"-"`
	CompareLinks     []CompareLink     `json:"-"`
	TagLinks         []TagLink         `json:"-"`
	Stars            int               `json:"-"`
	StarsFormatted   string            `json:"-"`
	License          string            `json:"-"`
	PushedAt         string            `json:"-"`
	Archived         bool              `json:"-"`
	ActiveRepo       bool              `json:"-"`
}

// GitHubStat stores cached repository metrics from data/github-stats.json.
type GitHubStat struct {
	Stars     int    `json:"stars"`
	License   string `json:"license"`
	UpdatedAt string `json:"updated_at"`
	PushedAt  string `json:"pushed_at,omitempty"`
	Archived  bool   `json:"archived,omitempty"`
}

// VerifiedBadge records an automatically verified ToolVane backlink from data/verified-badges.json.
type VerifiedBadge struct {
	Verified  bool   `json:"verified"`
	Source    string `json:"source,omitempty"`
	CheckedAt string `json:"checked_at,omitempty"`
}

// AlternativeLink links a tool to an "/alternatives/<slug>/" SEO page.
type AlternativeLink struct {
	Name string
	Slug string
	Path string
}

// TagLink links a tool tag either to its "/tag/<slug>/" page or homepage search.
type TagLink struct {
	Name    string
	Slug    string
	Path    string
	HasPage bool
}

// TagGroup represents a programmatic "/tag/<slug>/" landing page.
type TagGroup struct {
	Name         string
	Slug         string
	Description  string
	Count        int
	Path         string
	CanonicalURL string
	Tools        []Tool
}

// ChangelogGroup groups newly submitted tools by submission date.
type ChangelogGroup struct {
	Date  string
	Tools []Tool
}

// CompareLink links a tool or alternative page to a "/compare/<slug>/" head-to-head page.
type CompareLink struct {
	Title     string
	OtherName string
	Slug      string
	Path      string
}

// Comparison represents a generated "Tool A vs Tool B" SEO page.
type Comparison struct {
	Slug               string
	Title              string
	Description        string
	Path               string
	CanonicalURL       string
	ToolA              Tool
	ToolB              Tool
	SharedAlternatives []string
}

// AlternativeGroup represents a programmatic "Alternatives To <Name>" page.
type AlternativeGroup struct {
	Name         string
	Slug         string
	Description  string
	Count        int
	Path         string
	CanonicalURL string
	Tools        []Tool
	Comparisons  []CompareLink
}

// Category groups tools belonging to a shared category.
type Category struct {
	Name         string
	Slug         string
	Description  string
	Count        int
	Path         string
	CanonicalURL string
	Tools        []Tool
}

// SearchEntry is the compact payload serialized into dist/search-index.json.
type SearchEntry struct {
	Name           string   `json:"name"`
	Slug           string   `json:"slug"`
	URL            string   `json:"url"`
	Tagline        string   `json:"tagline"`
	Category       string   `json:"category"`
	CategorySlug   string   `json:"category_slug"`
	Tags           []string `json:"tags"`
	Pricing        string   `json:"pricing"`
	OpenSource     bool     `json:"open_source"`
	Featured       bool     `json:"featured"`
	Verified       bool     `json:"verified,omitempty"`
	Logo           string   `json:"logo,omitempty"`
	Initials       string   `json:"initials"`
	AvatarGradient string   `json:"avatar_gradient"`
	Domain         string   `json:"domain"`
	Path           string   `json:"path"`
	SubmittedAt    string   `json:"submitted_at"`
	Stars          int      `json:"stars,omitempty"`
	StarsFormatted string   `json:"stars_formatted,omitempty"`
	License        string   `json:"license,omitempty"`
	PushedAt       string   `json:"pushed_at,omitempty"`
	Archived       bool     `json:"archived,omitempty"`
	ActiveRepo     bool     `json:"active_repo,omitempty"`
}

// APICategory summarizes a category for dist/api/tools.json.
type APICategory struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Count       int    `json:"count"`
	URL         string `json:"url"`
}

// APICatalog is the public read-only JSON catalog written to dist/api/tools.json.
type APICatalog struct {
	Name        string        `json:"name"`
	URL         string        `json:"url"`
	GeneratedAt string        `json:"generated_at"`
	TotalTools  int           `json:"total_tools"`
	Categories  []APICategory `json:"categories"`
	Tools       []SearchEntry `json:"tools"`
}

// SiteConfig holds global site metadata shared across templates.
type SiteConfig struct {
	Name          string
	Tagline       string
	Description   string
	BaseURL       string
	RepoURL       string
	AssetVersion  string
	StylesVersion string
	Year          int
}

// Stack represents a curated tool collection from data/stacks/<slug>.json.
type Stack struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Badge       string   `json:"badge"`
	Tagline     string   `json:"tagline"`
	Description string   `json:"description"`
	Tools       []string `json:"tools"`

	Path          string `json:"-"`
	CanonicalURL  string `json:"-"`
	Count         int    `json:"-"`
	ResolvedTools []Tool `json:"-"`
}

// PageMeta holds per-page SEO metadata.
type PageMeta struct {
	Title        string
	Description  string
	CanonicalURL string
	PrevURL      string
	NextURL      string
	OGType       string
	OGImage      string
	OGImageAlt   string
	Robots       string
}

// PageLink represents a single numbered page button in pagination navigation.
type PageLink struct {
	Number  int
	URL     string
	Current bool
}

// Pagination describes page state for static directory pages.
type Pagination struct {
	CurrentPage int
	TotalPages  int
	PerPage     int
	TotalItems  int
	StartItem   int
	EndItem     int
	HasPrev     bool
	HasNext     bool
	PrevURL     string
	NextURL     string
	Pages       []PageLink
}

// IndexPageData feeds templates/index.html + base.html.
type IndexPageData struct {
	Site            SiteConfig
	Meta            PageMeta
	JSONLD          template.HTML
	FeaturedTools   []Tool
	Tools           []Tool
	Categories      []Category
	Alternatives    []AlternativeGroup
	Comparisons     []Comparison
	Stacks          []Stack
	Pagination        Pagination
	TotalCount        int
	OpenSourceCount   int
	TotalAlternatives int
	TotalComparisons  int
	TotalStacks       int
}

// StacksIndexPageData feeds templates/stacks.html + base.html.
type StacksIndexPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Stacks     []Stack
	Categories []Category
}

// TagPageData feeds templates/tag.html + base.html.
type TagPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Tag        TagGroup
	Tags       []TagGroup
	Categories []Category
}

// ChangelogPageData feeds templates/changelog.html + base.html.
type ChangelogPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Groups     []ChangelogGroup
	TotalTools int
	Categories []Category
}

// SubmitPageData feeds templates/submit.html + base.html.
type SubmitPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Categories []Category
}

// AlternativesIndexPageData feeds templates/alternatives-index.html + base.html.
type AlternativesIndexPageData struct {
	Site         SiteConfig
	Meta         PageMeta
	JSONLD       template.HTML
	Alternatives []AlternativeGroup
	Categories   []Category
}

// CompareIndexPageData feeds templates/compare-index.html + base.html.
type CompareIndexPageData struct {
	Site        SiteConfig
	Meta        PageMeta
	JSONLD      template.HTML
	Comparisons []Comparison
	TotalTools  int
	Categories  []Category
}

// TagsIndexPageData feeds templates/tags-index.html + base.html.
type TagsIndexPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Tags       []TagGroup
	Categories []Category
}

// CollectionPageData feeds templates/collection.html (/open-source/, /free/) + base.html.
type CollectionPageData struct {
	Site        SiteConfig
	Meta        PageMeta
	JSONLD      template.HTML
	Slug        string
	Breadcrumb  string
	Badge       string
	Heading     string
	Description string
	TotalCount  int
	Tools       []Tool
	Categories  []Category
}

// AboutPageData feeds templates/about.html + base.html.
type AboutPageData struct {
	Site            SiteConfig
	Meta            PageMeta
	JSONLD          template.HTML
	TotalTools      int
	CategoriesCount int
	StacksCount     int
	OpenSourceCount int
	VerifiedCount   int
	Categories      []Category
}

// StaticPageData feeds informational pages (/badges/, /privacy/, /terms/, /contact/) + base.html.
type StaticPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Categories []Category
}

// TopToolEntry represents one ranked item on the /top/ leaderboard.
type TopToolEntry struct {
	Rank int
	Tool
}

// TopPageData feeds templates/top.html + base.html.
type TopPageData struct {
	Site         SiteConfig
	Meta         PageMeta
	JSONLD       template.HTML
	Entries      []TopToolEntry
	TotalStarred int
	Categories   []Category
}

// StackPageData feeds templates/stack.html + base.html.
type StackPageData struct {
	Site          SiteConfig
	Meta          PageMeta
	JSONLD        template.HTML
	Stack         Stack
	Stacks        []Stack
	Categories    []Category
	ShareShelfURL string
	SlugCSV       string
}

// AlternativePageData feeds templates/alternative.html + base.html.
type AlternativePageData struct {
	Site         SiteConfig
	Meta         PageMeta
	JSONLD       template.HTML
	Alternative  AlternativeGroup
	Alternatives []AlternativeGroup
	Categories   []Category
}

// ComparePageData feeds templates/compare.html + base.html.
type ComparePageData struct {
	Site        SiteConfig
	Meta        PageMeta
	JSONLD      template.HTML
	Comparison  Comparison
	Comparisons []Comparison
	Categories  []Category
}

// ToolPageData feeds templates/tool.html + base.html.
type ToolPageData struct {
	Site          SiteConfig
	Meta          PageMeta
	JSONLD        template.HTML
	Tool          Tool
	Categories    []Category
	RelatedTools  []Tool
	BadgeMarkdown string
	BadgeHTML     string
}

// CategoryPageData feeds templates/category.html + base.html.
type CategoryPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Category   Category
	Categories []Category
}

// NotFoundPageData feeds templates/404.html + base.html.
type NotFoundPageData struct {
	Site       SiteConfig
	Meta       PageMeta
	JSONLD     template.HTML
	Categories []Category
}

// RSSFeed represents an RSS 2.0 XML document.
type RSSFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel RSSChannel `xml:"channel"`
}

// RSSChannel holds metadata and items for the RSS 2.0 feed.
type RSSChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	Items         []RSSItem `xml:"item"`
}

// RSSItem represents a single tool entry in rss.xml.
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Category    string `xml:"category"`
	PubDate     string `xml:"pubDate"`
}

// SitemapURLSet represents the root <urlset> element in sitemap.xml.
type SitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []SitemapURL `xml:"url"`
}

// SitemapURL represents a single <url> entry in sitemap.xml.
type SitemapURL struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

type buildConfig struct {
	DataDir      string
	StatsPath    string
	VerifiedPath string
	StacksDir    string
	TemplatesDir string
	StaticDir    string
	OutDir       string
	BaseURL      string
	RepoURL      string
	IndexNowKey  string
	ValidateOnly bool
	UpdateReadme bool
	ReadmePath   string
}

type pageTemplates struct {
	Index             *template.Template
	Tool              *template.Template
	Category          *template.Template
	Alternative       *template.Template
	AlternativesIndex *template.Template
	Compare           *template.Template
	CompareIndex      *template.Template
	StacksIndex       *template.Template
	Stack             *template.Template
	TagsIndex         *template.Template
	Tag               *template.Template
	Collection        *template.Template
	Top               *template.Template
	Changelog         *template.Template
	Submit            *template.Template
	About             *template.Template
	Badges            *template.Template
	Privacy           *template.Template
	Terms             *template.Template
	Contact           *template.Template
	NotFound          *template.Template
}

type buildStats struct {
	ToolsCount                 int
	FeaturedCount              int
	CategoriesCount            int
	AlternativesCount          int
	IndexableAlternativesCount int
	ComparisonsCount           int
	StacksCount                int
	TagsCount                  int
	Elapsed                    time.Duration
}

func main() {
	defaultBaseURL := strings.TrimSpace(os.Getenv("SITE_URL"))
	if defaultBaseURL == "" {
		defaultBaseURL = "https://vane.toolsaid.com"
	}
	defaultIndexNow := strings.TrimSpace(os.Getenv("INDEXNOW_KEY"))
	if defaultIndexNow == "" {
		defaultIndexNow = defaultIndexNowKey
	}

	var cfg buildConfig
	flag.StringVar(&cfg.DataDir, "data", "data/tools", "Directory containing tool JSON files")
	flag.StringVar(&cfg.StatsPath, "stats", "data/github-stats.json", "Optional JSON file with cached GitHub star counts")
	flag.StringVar(&cfg.VerifiedPath, "verified", "data/verified-badges.json", "Optional JSON file with verified backlink statuses")
	flag.StringVar(&cfg.StacksDir, "stacks", "data/stacks", "Optional directory containing curated stack JSON files")
	flag.StringVar(&cfg.TemplatesDir, "templates", "templates", "Directory containing HTML templates")
	flag.StringVar(&cfg.StaticDir, "static", "static", "Directory containing static assets")
	flag.StringVar(&cfg.OutDir, "out", "dist", "Output directory for generated static site")
	flag.StringVar(&cfg.BaseURL, "base-url", defaultBaseURL, "Canonical base URL for sitemap and meta tags")
	flag.StringVar(&cfg.IndexNowKey, "indexnow-key", defaultIndexNow, "IndexNow API key written to <out>/<key>.txt (empty to skip)")
	flag.BoolVar(&cfg.ValidateOnly, "validate-only", false, "Validate tool JSON files without writing output")
	flag.BoolVar(&cfg.UpdateReadme, "update-readme", false, "Regenerate curated tool catalog inside README.md")
	flag.StringVar(&cfg.ReadmePath, "readme", "README.md", "Path to README.md when -update-readme is enabled")
	flag.Parse()

	cfg.RepoURL = "https://github.com/raihaninfo/toolvane"

	stats, err := runBuild(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Build failed:\n%v\n", err)
		os.Exit(1)
	}

	if cfg.ValidateOnly {
		fmt.Printf("Validation succeeded: %d tools (%d featured) across %d categories (%d alternative guides, %d comparisons, %d stacks, %d tags) in %dms\n",
			stats.ToolsCount, stats.FeaturedCount, stats.CategoriesCount, stats.AlternativesCount, stats.ComparisonsCount, stats.StacksCount, stats.TagsCount, stats.Elapsed.Milliseconds())
		return
	}

	fmt.Printf("ToolVane build complete: %d tools (%d featured), %d categories, %d alternative pages, %d comparisons, %d stacks, %d tag pages -> %s (%dms)\n",
		stats.ToolsCount, stats.FeaturedCount, stats.CategoriesCount, stats.AlternativesCount, stats.ComparisonsCount, stats.StacksCount, stats.TagsCount, cfg.OutDir, stats.Elapsed.Milliseconds())
}

func runBuild(cfg buildConfig) (buildStats, error) {
	start := time.Now()
	var stats buildStats

	baseURL, err := normalizeBaseURL(cfg.BaseURL)
	if err != nil {
		return stats, fmt.Errorf("invalid base-url %q: %w", cfg.BaseURL, err)
	}
	cfg.BaseURL = baseURL

	if cfg.RepoURL == "" {
		cfg.RepoURL = "https://github.com/raihaninfo/toolvane"
	}

	tools, categories, err := loadAndValidateTools(cfg.DataDir, cfg.BaseURL)
	if err != nil {
		return stats, err
	}

	if err := applyGitHubStats(cfg.StatsPath, tools, categories); err != nil {
		return stats, err
	}

	if err := applyVerifiedBadges(cfg.VerifiedPath, tools, categories); err != nil {
		return stats, err
	}

	alternatives, err := buildAlternativeGroups(tools, cfg.BaseURL)
	if err != nil {
		return stats, err
	}

	comparisons := buildComparisons(alternatives, tools, cfg.BaseURL)
	tags := buildTagGroups(tools, cfg.BaseURL, 3)

	stacks, err := loadAndValidateStacks(cfg.StacksDir, cfg.BaseURL, tools)
	if err != nil {
		return stats, err
	}

	featuredTools := make([]Tool, 0)
	openSourceCount := 0
	for _, t := range tools {
		if t.Featured {
			featuredTools = append(featuredTools, t)
		}
		if t.OpenSource {
			openSourceCount++
		}
	}

	stats.ToolsCount = len(tools)
	stats.FeaturedCount = len(featuredTools)
	stats.CategoriesCount = len(categories)
	stats.AlternativesCount = len(alternatives)
	for _, alt := range alternatives {
		if alt.Count >= minIndexableAlternativeTools {
			stats.IndexableAlternativesCount++
		}
	}
	stats.ComparisonsCount = len(comparisons)
	stats.StacksCount = len(stacks)
	stats.TagsCount = len(tags)

	if cfg.ValidateOnly {
		stats.Elapsed = time.Since(start)
		return stats, nil
	}

	tmpls, err := parseTemplates(cfg.TemplatesDir)
	if err != nil {
		return stats, err
	}

	if err := prepareOutDir(cfg.OutDir); err != nil {
		return stats, err
	}

	if err := copyStaticAssets(cfg.StaticDir, filepath.Join(cfg.OutDir, "static")); err != nil {
		return stats, err
	}
	if icoData, err := os.ReadFile(filepath.Join(cfg.StaticDir, "favicon.ico")); err == nil {
		if err := os.WriteFile(filepath.Join(cfg.OutDir, "favicon.ico"), icoData, 0644); err != nil {
			return stats, fmt.Errorf("write root favicon.ico: %w", err)
		}
	}

	site := SiteConfig{
		Name:          "ToolVane",
		Tagline:       "Git-Based Open-Source Tool Directory",
		Description:   "Discover curated free, open-source, and privacy-first developer, AI, DevOps, and design tools submitted and vetted via GitHub Pull Requests.",
		BaseURL:       cfg.BaseURL,
		RepoURL:       cfg.RepoURL,
		AssetVersion:  computeFileVersion(filepath.Join(cfg.StaticDir, "app.js")),
		StylesVersion: computeFileVersion(filepath.Join(cfg.StaticDir, "styles.css")),
		Year:          time.Now().UTC().Year(),
	}

	defaultRobots := "index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1"
	ogImageURL := site.BaseURL + "/static/og-image.png"

	// Render paginated directory pages: dist/index.html and dist/page/<n>/index.html
	indexJSONLD, err := buildIndexJSONLD(site, tools)
	if err != nil {
		return stats, fmt.Errorf("build index JSON-LD: %w", err)
	}

	totalPages := (len(tools) + toolsPerPage - 1) / toolsPerPage
	if totalPages < 1 {
		totalPages = 1
	}

	for page := 1; page <= totalPages; page++ {
		startIdx := (page - 1) * toolsPerPage
		endIdx := startIdx + toolsPerPage
		if endIdx > len(tools) {
			endIdx = len(tools)
		}
		pageTools := tools[startIdx:endIdx]
		pagination := buildPagination(len(tools), toolsPerPage, page)

		pageTitle := "ToolVane — Free & Open-Source Developer Tools Directory"
		pageDesc := site.Description
		var pageFeatured []Tool
		outPath := filepath.Join(cfg.OutDir, "index.html")
		if page == 1 {
			pageFeatured = featuredTools
		} else {
			pageTitle = fitTitle(
				fmt.Sprintf("ToolVane — Developer Tools Directory (Page %d of %d)", page, totalPages),
				fmt.Sprintf("Developer Tools Directory (Page %d of %d) | ToolVane", page, totalPages),
			)
			pageDesc = fmt.Sprintf("Browse page %d of %d in the ToolVane directory of curated free, open-source, and privacy-first developer tools with GitHub stats and alternatives.", page, totalPages)
			outPath = filepath.Join(cfg.OutDir, "page", fmt.Sprintf("%d", page), "index.html")
		}

		var prevAbs, nextAbs string
		if pagination.HasPrev {
			prevAbs = site.BaseURL + pagination.PrevURL
		}
		if pagination.HasNext {
			nextAbs = site.BaseURL + pagination.NextURL
		}

		featuredStacks := stacks
		if len(featuredStacks) > 6 {
			featuredStacks = featuredStacks[:6]
		}
		featuredAlternatives := alternatives
		if len(featuredAlternatives) > 12 {
			featuredAlternatives = featuredAlternatives[:12]
		}
		featuredComparisons := comparisons
		if len(featuredComparisons) > 8 {
			featuredComparisons = featuredComparisons[:8]
		}

		indexData := IndexPageData{
			Site: site,
			Meta: PageMeta{
				Title:        pageTitle,
				Description:  pageDesc,
				CanonicalURL: site.BaseURL + pageRelURL(page),
				PrevURL:      prevAbs,
				NextURL:      nextAbs,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   "ToolVane — Curated Free and Open-Source Developer Tools",
				Robots:       defaultRobots,
			},
			JSONLD:            indexJSONLD,
			FeaturedTools:     pageFeatured,
			Tools:             pageTools,
			Categories:        categories,
			Alternatives:      featuredAlternatives,
			Comparisons:       featuredComparisons,
			Stacks:            featuredStacks,
			Pagination:        pagination,
			TotalCount:        len(tools),
			OpenSourceCount:   openSourceCount,
			TotalAlternatives: len(alternatives),
			TotalComparisons:  len(comparisons),
			TotalStacks:       len(stacks),
		}
		if err := renderPage(tmpls.Index, outPath, indexData); err != nil {
			return stats, err
		}
	}

	// Render individual tool pages: dist/tool/<slug>/index.html
	for _, tool := range tools {
		toolJSONLD, err := buildToolJSONLD(site, tool)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for %s: %w", tool.Slug, err)
		}

		badgeImgURL := site.BaseURL + "/static/badge.svg"
		badgeMarkdown := fmt.Sprintf("[![Featured on ToolVane](%s)](%s)", badgeImgURL, tool.CanonicalURL)
		badgeHTML := fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer"><img src="%s" alt="Featured on ToolVane" width="220" height="50" /></a>`, tool.CanonicalURL, badgeImgURL)

		toolData := ToolPageData{
			Site: site,
			Meta: PageMeta{
				Title: fitTitle(
					fmt.Sprintf("%s — %s %s Tool | ToolVane", tool.Name, tool.Pricing, tool.Category),
					fmt.Sprintf("%s — %s Tool | ToolVane", tool.Name, tool.Pricing),
					fmt.Sprintf("%s | ToolVane", tool.Name),
				),
				Description:  fitToolMetaDesc(tool),
				CanonicalURL: tool.CanonicalURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   fmt.Sprintf("%s on ToolVane", tool.Name),
				Robots:       defaultRobots,
			},
			JSONLD:        toolJSONLD,
			Tool:          tool,
			Categories:    categories,
			RelatedTools:  pickRelatedTools(tool, tools, 3),
			BadgeMarkdown: badgeMarkdown,
			BadgeHTML:     badgeHTML,
		}

		outFile := filepath.Join(cfg.OutDir, "tool", tool.Slug, "index.html")
		if err := renderPage(tmpls.Tool, outFile, toolData); err != nil {
			return stats, err
		}
	}

	// Render category pages: dist/category/<slug>/index.html
	for _, cat := range categories {
		catJSONLD, err := buildCategoryJSONLD(site, cat)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for category %s: %w", cat.Slug, err)
		}

		catData := CategoryPageData{
			Site: site,
			Meta: PageMeta{
				Title: fitTitle(
					fmt.Sprintf("Best %s Tools (%d Curated Picks) | ToolVane", cat.Name, cat.Count),
					fmt.Sprintf("Best %s Tools (%d Picks) | ToolVane", cat.Name, cat.Count),
					fmt.Sprintf("Best %s Tools | ToolVane", cat.Name),
				),
				Description:  cat.Description,
				CanonicalURL: cat.CanonicalURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   fmt.Sprintf("%s Tools on ToolVane", cat.Name),
				Robots:       defaultRobots,
			},
			JSONLD:     catJSONLD,
			Category:   cat,
			Categories: categories,
		}

		outFile := filepath.Join(cfg.OutDir, "category", cat.Slug, "index.html")
		if err := renderPage(tmpls.Category, outFile, catData); err != nil {
			return stats, err
		}
	}

	// Render programmatic "Alternatives To ..." pages: dist/alternatives/<slug>/index.html
	for _, alt := range alternatives {
		altJSONLD, err := buildAlternativeJSONLD(site, alt)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for alternative %s: %w", alt.Slug, err)
		}

		altUnit := pluralize(alt.Count, "Tool", "Tools")
		altRobots := defaultRobots
		if alt.Count < minIndexableAlternativeTools {
			altRobots = "noindex, follow"
		}
		altData := AlternativePageData{
			Site: site,
			Meta: PageMeta{
				Title: fitTitle(
					fmt.Sprintf("Best %s Alternatives (%d Free %s) | ToolVane", alt.Name, alt.Count, altUnit),
					fmt.Sprintf("Best %s Alternatives (%d %s) | ToolVane", alt.Name, alt.Count, altUnit),
					fmt.Sprintf("%s Alternatives (%d %s) | ToolVane", alt.Name, alt.Count, altUnit),
					fmt.Sprintf("%s Alternatives | ToolVane", alt.Name),
				),
				Description:  alt.Description,
				CanonicalURL: alt.CanonicalURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   fmt.Sprintf("Best %s Alternatives on ToolVane", alt.Name),
				Robots:       altRobots,
			},
			JSONLD:       altJSONLD,
			Alternative:  alt,
			Alternatives: pickTopAlternatives(alternatives, alt, 12),
			Categories:   categories,
		}

		outFile := filepath.Join(cfg.OutDir, "alternatives", alt.Slug, "index.html")
		if err := renderPage(tmpls.Alternative, outFile, altData); err != nil {
			return stats, err
		}
	}

	// Render programmatic head-to-head comparison pages: dist/compare/<slug>/index.html
	for _, cmp := range comparisons {
		cmpJSONLD, err := buildCompareJSONLD(site, cmp)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for compare %s: %w", cmp.Slug, err)
		}

		cmpData := ComparePageData{
			Site: site,
			Meta: PageMeta{
				Title: fitTitle(
					fmt.Sprintf("%s vs %s — Tool Comparison | ToolVane", cmp.ToolA.Name, cmp.ToolB.Name),
					fmt.Sprintf("%s vs %s Comparison | ToolVane", cmp.ToolA.Name, cmp.ToolB.Name),
					fmt.Sprintf("%s vs %s | ToolVane", cmp.ToolA.Name, cmp.ToolB.Name),
				),
				Description:  cmp.Description,
				CanonicalURL: cmp.CanonicalURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   fmt.Sprintf("%s vs %s on ToolVane", cmp.ToolA.Name, cmp.ToolB.Name),
				Robots:       defaultRobots,
			},
			JSONLD:      cmpJSONLD,
			Comparison:  cmp,
			Comparisons: pickMoreComparisons(cmp, comparisons, 8),
			Categories:  categories,
		}

		outFile := filepath.Join(cfg.OutDir, "compare", cmp.Slug, "index.html")
		if err := renderPage(tmpls.Compare, outFile, cmpData); err != nil {
			return stats, err
		}
	}

	// Render curated stacks index and detail pages: dist/stacks/index.html and dist/stacks/<slug>/index.html
	if len(stacks) > 0 {
		stacksIndexJSONLD, err := buildStacksIndexJSONLD(site, stacks)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for stacks index: %w", err)
		}
		stacksIndexData := StacksIndexPageData{
			Site: site,
			Meta: PageMeta{
				Title:        fmt.Sprintf("Curated Developer Tool Stacks (%d Collections) | ToolVane", len(stacks)),
				Description:  "Hand-picked open-source and free tool stacks for self-hosting, local AI, indie hacking, design, and full-stack development.",
				CanonicalURL: site.BaseURL + "/stacks/",
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   "Curated Tool Stacks on ToolVane",
				Robots:       defaultRobots,
			},
			JSONLD:     stacksIndexJSONLD,
			Stacks:     stacks,
			Categories: categories,
		}
		if err := renderPage(tmpls.StacksIndex, filepath.Join(cfg.OutDir, "stacks", "index.html"), stacksIndexData); err != nil {
			return stats, err
		}

		for _, s := range stacks {
			stackJSONLD, err := buildStackJSONLD(site, s)
			if err != nil {
				return stats, fmt.Errorf("build JSON-LD for stack %s: %w", s.Slug, err)
			}
			slugCSV := strings.Join(s.Tools, ",")
			stackData := StackPageData{
				Site: site,
				Meta: PageMeta{
					Title: fitTitle(
						fmt.Sprintf("%s (%d Tools) | ToolVane", s.Name, s.Count),
						fmt.Sprintf("%s | ToolVane", s.Name),
					),
					Description:  ensureMinMetaDesc(s.Description, " Save or share this complete developer stack on ToolVane."),
					CanonicalURL: s.CanonicalURL,
					OGType:       "website",
					OGImage:      ogImageURL,
					OGImageAlt:   fmt.Sprintf("%s on ToolVane", s.Name),
					Robots:       defaultRobots,
				},
				JSONLD:        stackJSONLD,
				Stack:         s,
				Stacks:        stacks,
				Categories:    categories,
				ShareShelfURL: "/?shelf=" + slugCSV,
				SlugCSV:       slugCSV,
			}
			outFile := filepath.Join(cfg.OutDir, "stacks", s.Slug, "index.html")
			if err := renderPage(tmpls.Stack, outFile, stackData); err != nil {
				return stats, err
			}
		}
	}

	// Render programmatic tag landing pages: dist/tag/<slug>/index.html
	for _, tg := range tags {
		tagJSONLD, err := buildTagJSONLD(site, tg)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for tag %s: %w", tg.Slug, err)
		}
		tagData := TagPageData{
			Site: site,
			Meta: PageMeta{
				Title: fitTitle(
					fmt.Sprintf("Best #%s Tools (%d Curated Picks) | ToolVane", tg.Name, tg.Count),
					fmt.Sprintf("Best #%s Tools (%d Picks) | ToolVane", tg.Name, tg.Count),
					fmt.Sprintf("#%s Tools | ToolVane", tg.Name),
				),
				Description: tg.Description,
				CanonicalURL: tg.CanonicalURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   fmt.Sprintf("Best %s Tools on ToolVane", tg.Name),
				Robots:       defaultRobots,
			},
			JSONLD:     tagJSONLD,
			Tag:        tg,
			Tags:       pickTopTags(tags, tg, 12),
			Categories: categories,
		}
		if err := renderPage(tmpls.Tag, filepath.Join(cfg.OutDir, "tag", tg.Slug, "index.html"), tagData); err != nil {
			return stats, err
		}
	}

	// Render chronological changelog page: dist/changelog/index.html
	changelogGroups := buildChangelogGroups(tools)
	changelogJSONLD, err := buildChangelogJSONLD(site, tools)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for changelog: %w", err)
	}
	changelogData := ChangelogPageData{
		Site: site,
		Meta: PageMeta{
			Title: fitTitle(
				fmt.Sprintf("Changelog — New Tools Timeline (%d Listed) | ToolVane", len(tools)),
				fmt.Sprintf("Changelog — New Tools (%d Listed) | ToolVane", len(tools)),
				"Changelog — New Tools Timeline | ToolVane",
			),
			Description:  "Chronological timeline of all developer, AI, DevOps, security, design, and productivity tools recently added and verified on ToolVane.",
			CanonicalURL: site.BaseURL + "/changelog/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "ToolVane Changelog",
			Robots:       defaultRobots,
		},
		JSONLD:     changelogJSONLD,
		Groups:     changelogGroups,
		TotalTools: len(tools),
		Categories: categories,
	}
	if err := renderPage(tmpls.Changelog, filepath.Join(cfg.OutDir, "changelog", "index.html"), changelogData); err != nil {
		return stats, err
	}

	// Render interactive /submit/ builder page: dist/submit/index.html
	submitJSONLD, err := buildSubmitJSONLD(site)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for submit: %w", err)
	}
	submitData := SubmitPageData{
		Site: site,
		Meta: PageMeta{
			Title:        "Submit a Tool — Interactive JSON & PR Generator | ToolVane",
			Description:  "Submit a free, open-source, or privacy-first developer tool to ToolVane via interactive GitHub Issue or Pull Request.",
			CanonicalURL: site.BaseURL + "/submit/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "Submit a Tool on ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:     submitJSONLD,
		Categories: categories,
	}
	if err := renderPage(tmpls.Submit, filepath.Join(cfg.OutDir, "submit", "index.html"), submitData); err != nil {
		return stats, err
	}

	// Render hub index pages: /alternatives/, /compare/, /tags/
	altIndexJSONLD, err := buildAlternativesIndexJSONLD(site, alternatives)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for alternatives index: %w", err)
	}
	if err := renderPage(tmpls.AlternativesIndex, filepath.Join(cfg.OutDir, "alternatives", "index.html"), AlternativesIndexPageData{
		Site: site,
		Meta: PageMeta{
			Title: fitTitle(
				fmt.Sprintf("Free & Open-Source Alternatives (%d Guides) | ToolVane", len(alternatives)),
				fmt.Sprintf("Open-Source Alternatives (%d Guides) | ToolVane", len(alternatives)),
				"Open-Source Alternatives Directory | ToolVane",
			),
			Description: "Browse free, open-source, and self-hosted alternatives to commercial developer, design, AI, and productivity software.",
			CanonicalURL: site.BaseURL + "/alternatives/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "Alternatives Directory on ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:       altIndexJSONLD,
		Alternatives: alternatives,
		Categories:   categories,
	}); err != nil {
		return stats, err
	}

	cmpIndexJSONLD, err := buildCompareIndexJSONLD(site, comparisons)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for compare index: %w", err)
	}
	if err := renderPage(tmpls.CompareIndex, filepath.Join(cfg.OutDir, "compare", "index.html"), CompareIndexPageData{
		Site: site,
		Meta: PageMeta{
			Title: fitTitle(
				fmt.Sprintf("Compare Developer Tools (%d Guides) | ToolVane", len(comparisons)),
				"Compare Developer Tools Side-by-Side | ToolVane",
			),
			Description: "Compare any two curated developer, AI, DevOps, or design tools side-by-side by pricing, license, GitHub stars, and repo health.",
			CanonicalURL: site.BaseURL + "/compare/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "Compare Tools on ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:      cmpIndexJSONLD,
		Comparisons: comparisons,
		TotalTools:  len(tools),
		Categories:  categories,
	}); err != nil {
		return stats, err
	}

	tagsIndexJSONLD, err := buildTagsIndexJSONLD(site, tags)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for tags index: %w", err)
	}
	if err := renderPage(tmpls.TagsIndex, filepath.Join(cfg.OutDir, "tags", "index.html"), TagsIndexPageData{
		Site: site,
		Meta: PageMeta{
			Title:        fmt.Sprintf("Browse Tools by Tag (%d Topic Tags) | ToolVane", len(tags)),
			Description:  "Discover curated free and open-source developer tools grouped by technology, self-hosting, workflow, privacy, and architecture topic tags.",
			CanonicalURL: site.BaseURL + "/tags/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "Browse Tags on ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:     tagsIndexJSONLD,
		Tags:       tags,
		Categories: categories,
	}); err != nil {
		return stats, err
	}

	// Render dedicated SEO collection pages: /open-source/ and /free/
	openSourceTools := make([]Tool, 0, openSourceCount)
	freeTools := make([]Tool, 0, len(tools))
	for _, t := range tools {
		if t.OpenSource {
			openSourceTools = append(openSourceTools, t)
		}
		if t.Pricing == "Free" || t.Pricing == "Open Source" {
			freeTools = append(freeTools, t)
		}
	}

	collections := []struct {
		slug        string
		breadcrumb  string
		badge       string
		heading     string
		title       string
		description string
		items       []Tool
	}{
		{
			slug:        "open-source",
			breadcrumb:  "Open Source",
			badge:       fmt.Sprintf("%d Open-Source Projects", len(openSourceTools)),
			heading:     "Best Open-Source Developer & Privacy Tools",
			title:       fitTitle(fmt.Sprintf("Best Open-Source Developer Tools (%d) | ToolVane", len(openSourceTools)), "Best Open-Source Developer Tools | ToolVane"),
			description: "Curated open-source developer tools, DevOps platforms, AI utilities, and privacy software with transparent GitHub/GitLab repositories.",
			items:       openSourceTools,
		},
		{
			slug:        "free",
			breadcrumb:  "Free Tools",
			badge:       fmt.Sprintf("%d Free & Open-Source Picks", len(freeTools)),
			heading:     "Best Free & Zero-Cost Tools",
			title:       fitTitle(fmt.Sprintf("Best Free & Zero-Cost Dev Tools (%d) | ToolVane", len(freeTools)), "Best Free Developer Tools | ToolVane"),
			description: "Zero-cost web utilities, open-source software, and privacy-first developer tools you can run instantly without paid subscriptions.",
			items:       freeTools,
		},
	}

	for _, col := range collections {
		colURL := fmt.Sprintf("%s/%s/", site.BaseURL, col.slug)
		colJSONLD, err := buildCollectionJSONLD(site, col.breadcrumb, col.heading, col.description, colURL, col.items)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for %s: %w", col.slug, err)
		}
		if err := renderPage(tmpls.Collection, filepath.Join(cfg.OutDir, col.slug, "index.html"), CollectionPageData{
			Site: site,
			Meta: PageMeta{
				Title:        col.title,
				Description:  col.description,
				CanonicalURL: colURL,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   col.heading,
				Robots:       defaultRobots,
			},
			JSONLD:      colJSONLD,
			Slug:        col.slug,
			Breadcrumb:  col.breadcrumb,
			Badge:       col.badge,
			Heading:     col.heading,
			Description: col.description,
			TotalCount:  len(col.items),
			Tools:       col.items,
			Categories:  categories,
		}); err != nil {
			return stats, err
		}
	}

	// Render styled 404 page: dist/404.html
	notFoundData := NotFoundPageData{
		Site: site,
		Meta: PageMeta{
			Title:        "Page Not Found | ToolVane",
			Description:  "The page you requested could not be found on ToolVane.",
			CanonicalURL: site.BaseURL + "/404.html",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "ToolVane",
			Robots:       "noindex, follow",
		},
		Categories: categories,
	}
	if err := renderPage(tmpls.NotFound, filepath.Join(cfg.OutDir, "404.html"), notFoundData); err != nil {
		return stats, err
	}

	// Render essential site pages: /about/, /badges/, /privacy/, /terms/, /contact/
	verifiedCount := 0
	for _, t := range tools {
		if t.Verified {
			verifiedCount++
		}
	}

	aboutDesc := "Learn about ToolVane, our zero-database Git-based curation model, Go static site generator, and automatic badge verification."
	aboutJSONLD, err := buildStaticPageJSONLD(site, "AboutPage", "About ToolVane", aboutDesc, "/about/")
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for about: %w", err)
	}
	if err := renderPage(tmpls.About, filepath.Join(cfg.OutDir, "about", "index.html"), AboutPageData{
		Site: site,
		Meta: PageMeta{
			Title:        "About ToolVane — Git-Based Open-Source Directory",
			Description:  aboutDesc,
			CanonicalURL: site.BaseURL + "/about/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "About ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:          aboutJSONLD,
		TotalTools:      len(tools),
		CategoriesCount: len(categories),
		StacksCount:     len(stacks),
		OpenSourceCount: openSourceCount,
		VerifiedCount:   verifiedCount,
		Categories:      categories,
	}); err != nil {
		return stats, err
	}

	staticPages := []struct {
		tmpl        *template.Template
		slug        string
		schemaType  string
		breadcrumb  string
		title       string
		description string
	}{
		{
			tmpl:        tmpls.Badges,
			slug:        "badges",
			schemaType:  "WebPage",
			breadcrumb:  "Badges & Verification",
			title:       "Badges & Verification Guide — Get Verified | ToolVane",
			description: "Generate Dark, Light, or Auto ToolVane SVG badges and earn a green Verified checkmark automatically on your listing.",
		},
		{
			tmpl:        tmpls.Privacy,
			slug:        "privacy",
			schemaType:  "WebPage",
			breadcrumb:  "Privacy Policy",
			title:       "Privacy Policy — Static Zero-Account Directory | ToolVane",
			description: "How ToolVane handles zero-account static browsing, local browser storage preferences, and infrastructure privacy.",
		},
		{
			tmpl:        tmpls.Terms,
			slug:        "terms",
			schemaType:  "WebPage",
			breadcrumb:  "Terms of Use",
			title:       "Terms of Use & Open-Source Guidelines | ToolVane",
			description: "Terms of use, MIT open-source license scope, directory submission rules, verification policy, and trademark guidelines for ToolVane.",
		},
		{
			tmpl:        tmpls.Contact,
			slug:        "contact",
			schemaType:  "ContactPage",
			breadcrumb:  "Contact",
			title:       "Contact & Listing Support | ToolVane",
			description: "Submit a new developer tool, update or remove an existing directory listing, request badge verification help, or report bugs on ToolVane.",
		},
	}

	for _, sp := range staticPages {
		relPath := "/" + sp.slug + "/"
		spJSONLD, err := buildStaticPageJSONLD(site, sp.schemaType, sp.breadcrumb, sp.description, relPath)
		if err != nil {
			return stats, fmt.Errorf("build JSON-LD for %s: %w", sp.slug, err)
		}
		if err := renderPage(sp.tmpl, filepath.Join(cfg.OutDir, sp.slug, "index.html"), StaticPageData{
			Site: site,
			Meta: PageMeta{
				Title:        sp.title,
				Description:  sp.description,
				CanonicalURL: site.BaseURL + relPath,
				OGType:       "website",
				OGImage:      ogImageURL,
				OGImageAlt:   sp.breadcrumb + " on ToolVane",
				Robots:       defaultRobots,
			},
			JSONLD:     spJSONLD,
			Categories: categories,
		}); err != nil {
			return stats, err
		}
	}

	// Render Top Open-Source Leaderboard: /top/
	starredTools := make([]Tool, 0, openSourceCount)
	for _, t := range tools {
		if t.Stars > 0 {
			starredTools = append(starredTools, t)
		}
	}
	sort.Slice(starredTools, func(i, j int) bool {
		if starredTools[i].Stars != starredTools[j].Stars {
			return starredTools[i].Stars > starredTools[j].Stars
		}
		return strings.ToLower(starredTools[i].Name) < strings.ToLower(starredTools[j].Name)
	})
	topEntries := make([]TopToolEntry, len(starredTools))
	for i, t := range starredTools {
		topEntries[i] = TopToolEntry{Rank: i + 1, Tool: t}
	}
	topDesc := fmt.Sprintf("Leaderboard of the top %d open-source developer, AI, DevOps, design, and security tools ranked by GitHub stars.", len(topEntries))
	topJSONLD, err := buildCollectionJSONLD(site, "Top Open-Source", "Top Open-Source Tools Leaderboard", topDesc, site.BaseURL+"/top/", starredTools)
	if err != nil {
		return stats, fmt.Errorf("build JSON-LD for top page: %w", err)
	}
	if err := renderPage(tmpls.Top, filepath.Join(cfg.OutDir, "top", "index.html"), TopPageData{
		Site: site,
		Meta: PageMeta{
			Title: fitTitle(
				fmt.Sprintf("Top Open-Source Tools by GitHub Stars (%d) | ToolVane", len(topEntries)),
				"Top Open-Source Tools by GitHub Stars | ToolVane",
			),
			Description:  topDesc,
			CanonicalURL: site.BaseURL + "/top/",
			OGType:       "website",
			OGImage:      ogImageURL,
			OGImageAlt:   "Top Open-Source Tools Leaderboard on ToolVane",
			Robots:       defaultRobots,
		},
		JSONLD:       topJSONLD,
		Entries:      topEntries,
		TotalStarred: len(topEntries),
		Categories:   categories,
	}); err != nil {
		return stats, err
	}

	// Write dist/search-index.json
	if err := writeSearchIndex(filepath.Join(cfg.OutDir, "search-index.json"), tools); err != nil {
		return stats, err
	}

	// Write dist/api/tools.json
	if err := writeAPICatalog(filepath.Join(cfg.OutDir, "api", "tools.json"), site, tools, categories); err != nil {
		return stats, err
	}

	// Write dist/llms.txt
	if err := writeLLMsTxt(filepath.Join(cfg.OutDir, "llms.txt"), site, tools, categories, alternatives, comparisons, stacks, tags); err != nil {
		return stats, err
	}

	// Write dist/sitemap.xml
	if err := writeSitemap(filepath.Join(cfg.OutDir, "sitemap.xml"), site.BaseURL, tools, categories, alternatives, comparisons, stacks, tags); err != nil {
		return stats, err
	}

	// Write dist/rss.xml
	if err := writeRSSFeed(filepath.Join(cfg.OutDir, "rss.xml"), site, tools); err != nil {
		return stats, err
	}

	// Write dist/manifest.webmanifest
	if err := writeManifest(filepath.Join(cfg.OutDir, "manifest.webmanifest"), site); err != nil {
		return stats, err
	}

	// Write dist/robots.txt
	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", site.BaseURL)
	if err := os.WriteFile(filepath.Join(cfg.OutDir, "robots.txt"), []byte(robots), 0644); err != nil {
		return stats, fmt.Errorf("write robots.txt: %w", err)
	}

	// Write IndexNow key verification file: dist/<key>.txt
	if key := strings.TrimSpace(cfg.IndexNowKey); key != "" {
		if !indexNowKeyRegex.MatchString(key) {
			return stats, fmt.Errorf("invalid indexnow key %q: must be 8-128 alphanumeric or hyphen characters", key)
		}
		if err := os.WriteFile(filepath.Join(cfg.OutDir, key+".txt"), []byte(key), 0644); err != nil {
			return stats, fmt.Errorf("write indexnow key file: %w", err)
		}
		if key != ahrefsIndexNowKey {
			if err := os.WriteFile(filepath.Join(cfg.OutDir, ahrefsIndexNowKey+".txt"), []byte(ahrefsIndexNowKey), 0644); err != nil {
				return stats, fmt.Errorf("write ahrefs indexnow key file: %w", err)
			}
		}
	}

	// Write dist/_headers for Cloudflare Workers / Pages
	headers := `/*
  X-Content-Type-Options: nosniff
  X-Frame-Options: SAMEORIGIN
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: camera=(), microphone=(), geolocation=()

/static/*
  Cache-Control: public, max-age=86400

/favicon.ico
  Cache-Control: public, max-age=86400

/search-index.json
  Cache-Control: public, max-age=300

/api/*
  Cache-Control: public, max-age=300
  Access-Control-Allow-Origin: *

/llms.txt
  Cache-Control: public, max-age=3600
  Content-Type: text/plain; charset=utf-8

/rss.xml
  Cache-Control: public, max-age=3600

/manifest.webmanifest
  Cache-Control: public, max-age=86400
`
	if err := os.WriteFile(filepath.Join(cfg.OutDir, "_headers"), []byte(headers), 0644); err != nil {
		return stats, fmt.Errorf("write _headers: %w", err)
	}

	if cfg.UpdateReadme {
		readmePath := strings.TrimSpace(cfg.ReadmePath)
		if readmePath == "" {
			readmePath = "README.md"
		}
		if err := updateReadmeCatalog(readmePath, site, tools, categories, stacks); err != nil {
			return stats, err
		}
	}

	stats.Elapsed = time.Since(start)
	return stats, nil
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if err := validateHTTPURL(trimmed); err != nil {
		return "", err
	}
	return trimmed, nil
}

func loadAndValidateTools(dataDir, baseURL string) ([]Tool, []Category, error) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, nil, fmt.Errorf("read data directory %q: %w", dataDir, err)
	}

	var validationErrs []string
	tools := make([]Tool, 0, len(entries))
	seenSlugs := make(map[string]string)
	seenURLs := make(map[string]string)
	seenRepoURLs := make(map[string]string)
	categoryNamesBySlug := make(map[string]string)

	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(dataDir, name)

		if entry.IsDir() {
			validationErrs = append(validationErrs, fmt.Sprintf("%s: subdirectories are not allowed inside %s", name, dataDir))
			continue
		}
		if name == ".gitkeep" {
			continue
		}
		if filepath.Ext(name) != ".json" {
			validationErrs = append(validationErrs, fmt.Sprintf("%s: expected a .json file", name))
			continue
		}

		tool, errs := decodeAndValidateToolFile(fullPath, name, baseURL)
		if len(errs) > 0 {
			for _, e := range errs {
				validationErrs = append(validationErrs, fmt.Sprintf("%s: %s", name, e))
			}
			continue
		}

		if prevFile, exists := seenSlugs[tool.Slug]; exists {
			validationErrs = append(validationErrs, fmt.Sprintf("%s: duplicate slug %q (already used in %s)", name, tool.Slug, prevFile))
			continue
		}
		seenSlugs[tool.Slug] = name

		normURL := normalizeComparableURL(tool.URL)
		if prevFile, exists := seenURLs[normURL]; exists {
			validationErrs = append(validationErrs, fmt.Sprintf("%s: duplicate url %q (already used in %s)", name, tool.URL, prevFile))
			continue
		}
		seenURLs[normURL] = name

		if tool.RepoURL != "" {
			normRepo := normalizeComparableRepoURL(tool.RepoURL)
			if prevFile, exists := seenRepoURLs[normRepo]; exists {
				validationErrs = append(validationErrs, fmt.Sprintf("%s: duplicate repo_url %q (already used in %s)", name, tool.RepoURL, prevFile))
				continue
			}
			seenRepoURLs[normRepo] = name
		}

		if prevCat, exists := categoryNamesBySlug[tool.CategorySlug]; exists && prevCat != tool.Category {
			validationErrs = append(validationErrs, fmt.Sprintf("%s: category %q collides on slug %q with existing category %q", name, tool.Category, tool.CategorySlug, prevCat))
			continue
		}
		categoryNamesBySlug[tool.CategorySlug] = tool.Category

		tools = append(tools, tool)
	}

	if len(validationErrs) > 0 {
		return nil, nil, errors.New(strings.Join(validationErrs, "\n"))
	}

	if len(tools) == 0 {
		return nil, nil, fmt.Errorf("no tool JSON files found in %s", dataDir)
	}

	// Deterministic sort: SubmittedAt desc, Name asc (newest submissions first).
	sort.Slice(tools, func(i, j int) bool {
		if tools[i].SubmittedAt != tools[j].SubmittedAt {
			return tools[i].SubmittedAt > tools[j].SubmittedAt
		}
		return strings.ToLower(tools[i].Name) < strings.ToLower(tools[j].Name)
	})

	catMap := make(map[string]*Category)
	for _, t := range tools {
		cat, exists := catMap[t.CategorySlug]
		if !exists {
			catPath := "/category/" + t.CategorySlug + "/"
			cat = &Category{
				Name:         t.Category,
				Slug:         t.CategorySlug,
				Path:         catPath,
				CanonicalURL: baseURL + catPath,
			}
			catMap[t.CategorySlug] = cat
		}
		cat.Tools = append(cat.Tools, t)
		cat.Count = len(cat.Tools)
	}

	categories := make([]Category, 0, len(catMap))
	for _, cat := range catMap {
		cat.Description = categoryDescription(cat.Name, cat.Count)
		categories = append(categories, *cat)
	}
	sort.Slice(categories, func(i, j int) bool {
		return strings.ToLower(categories[i].Name) < strings.ToLower(categories[j].Name)
	})

	return tools, categories, nil
}

func decodeAndValidateToolFile(path, filename, baseURL string) (Tool, []string) {
	var errs []string
	var tool Tool

	raw, err := os.ReadFile(path)
	if err != nil {
		return tool, []string{fmt.Sprintf("read file: %v", err)}
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&tool); err != nil {
		return tool, []string{fmt.Sprintf("invalid JSON: %v", err)}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return tool, []string{"unexpected trailing JSON data"}
	}

	tool.Name = strings.TrimSpace(tool.Name)
	tool.Slug = strings.TrimSpace(tool.Slug)
	tool.Tagline = strings.TrimSpace(tool.Tagline)
	tool.Description = strings.TrimSpace(tool.Description)
	tool.URL = strings.TrimSpace(tool.URL)
	tool.RepoURL = strings.TrimSpace(tool.RepoURL)
	tool.Category = strings.TrimSpace(tool.Category)
	tool.Pricing = strings.TrimSpace(tool.Pricing)
	tool.Logo = strings.TrimSpace(tool.Logo)
	tool.SubmittedAt = strings.TrimSpace(tool.SubmittedAt)

	if nameLen := utf8.RuneCountInString(tool.Name); nameLen < 1 || nameLen > 80 {
		errs = append(errs, "name must be between 1 and 80 characters")
	}

	expectedSlug := strings.TrimSuffix(filename, ".json")
	if !slugRegex.MatchString(tool.Slug) {
		errs = append(errs, "slug must match ^[a-z0-9]+(?:-[a-z0-9]+)*$")
	} else if tool.Slug != expectedSlug {
		errs = append(errs, fmt.Sprintf("slug %q must match filename %q", tool.Slug, expectedSlug))
	}

	if tagLen := utf8.RuneCountInString(tool.Tagline); tagLen < 1 || tagLen > 160 {
		errs = append(errs, "tagline must be between 1 and 160 characters")
	}

	if descLen := utf8.RuneCountInString(tool.Description); descLen < 1 || descLen > 1000 {
		errs = append(errs, "description must be between 1 and 1000 characters")
	}

	if err := validateHTTPSURL(tool.URL); err != nil {
		errs = append(errs, fmt.Sprintf("url %v", err))
	}

	if tool.RepoURL != "" {
		if err := validateHTTPSURL(tool.RepoURL); err != nil {
			errs = append(errs, fmt.Sprintf("repo_url %v", err))
		}
	}

	if tool.Logo != "" {
		if err := validateHTTPSURL(tool.Logo); err != nil {
			errs = append(errs, fmt.Sprintf("logo %v", err))
		}
	}

	catSlug := slugify(tool.Category)
	if tool.Category == "" || catSlug == "" {
		errs = append(errs, "category must be a non-empty string with alphanumeric characters")
	}

	if len(tool.Tags) < 1 || len(tool.Tags) > 6 {
		errs = append(errs, "tags must contain between 1 and 6 items")
	} else {
		seenTags := make(map[string]bool)
		cleaned := make([]string, 0, len(tool.Tags))
		for _, tag := range tool.Tags {
			t := strings.TrimSpace(tag)
			tLen := utf8.RuneCountInString(t)
			if tLen < 1 || tLen > 30 {
				errs = append(errs, fmt.Sprintf("tag %q must be between 1 and 30 characters", tag))
				continue
			}
			lower := strings.ToLower(t)
			if seenTags[lower] {
				errs = append(errs, fmt.Sprintf("duplicate tag %q", t))
				continue
			}
			seenTags[lower] = true
			cleaned = append(cleaned, t)
		}
		tool.Tags = cleaned
	}

	if !validPricing[tool.Pricing] {
		errs = append(errs, `pricing must be one of "Free", "Freemium", "Open Source", "Paid"`)
	}

	if _, err := time.Parse("2006-01-02", tool.SubmittedAt); err != nil {
		errs = append(errs, "submitted_at must be a valid YYYY-MM-DD date")
	}

	var altLinks []AlternativeLink
	if len(tool.AlternativesTo) > 6 {
		errs = append(errs, "alternatives_to must contain at most 6 items")
	} else if len(tool.AlternativesTo) > 0 {
		seenAlts := make(map[string]bool)
		cleanedAlts := make([]string, 0, len(tool.AlternativesTo))
		altLinks = make([]AlternativeLink, 0, len(tool.AlternativesTo))
		for _, alt := range tool.AlternativesTo {
			a := strings.TrimSpace(alt)
			aLen := utf8.RuneCountInString(a)
			aSlug := slugify(a)
			if aLen < 1 || aLen > 40 || aSlug == "" {
				errs = append(errs, fmt.Sprintf("alternatives_to item %q must be 1-40 alphanumeric characters", alt))
				continue
			}
			if seenAlts[aSlug] {
				errs = append(errs, fmt.Sprintf("duplicate alternatives_to item %q", a))
				continue
			}
			seenAlts[aSlug] = true
			cleanedAlts = append(cleanedAlts, a)
			altLinks = append(altLinks, AlternativeLink{
				Name: a,
				Slug: aSlug,
				Path: "/alternatives/" + aSlug + "/",
			})
		}
		tool.AlternativesTo = cleanedAlts
	}

	if len(errs) > 0 {
		return tool, errs
	}

	// Populate derived fields using forward slashes only.
	tool.CategorySlug = catSlug
	tool.Domain = extractDomain(tool.URL)
	if tool.Logo == "" {
		tool.Logo = resolveDefaultLogo(tool.RepoURL, tool.Domain)
	}
	tool.Initials = computeInitials(tool.Name)
	tool.AvatarGradient = categoryGradient(catSlug)
	tool.Path = "/tool/" + tool.Slug + "/"
	tool.CanonicalURL = baseURL + tool.Path
	tool.AlternativeLinks = altLinks
	tool.SearchText = strings.ToLower(strings.Join([]string{
		tool.Name,
		tool.Tagline,
		tool.Category,
		tool.Domain,
		tool.Pricing,
		strings.Join(tool.Tags, " "),
		strings.Join(tool.AlternativesTo, " "),
	}, " "))

	return tool, nil
}

func validateHTTPSURL(raw string) error {
	if raw == "" {
		return errors.New("must not be empty")
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("is not a valid URL: %w", err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("must use https:// scheme, got %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("must include a host")
	}
	return nil
}

func normalizeComparableURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return strings.ToLower(strings.TrimRight(strings.TrimSpace(raw), "/"))
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func normalizeComparableRepoURL(raw string) string {
	norm := normalizeComparableURL(raw)
	if strings.HasSuffix(strings.ToLower(norm), ".git") {
		norm = strings.TrimRight(norm[:len(norm)-4], "/")
	}
	return norm
}

func validateHTTPURL(raw string) error {
	if raw == "" {
		return errors.New("must not be empty")
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("is not a valid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("must use http or https scheme, got %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("must include a host")
	}
	return nil
}

func extractDomain(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func resolveDefaultLogo(repoURL, domain string) string {
	if strings.TrimSpace(repoURL) != "" {
		if u, err := url.Parse(strings.TrimSpace(repoURL)); err == nil {
			host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
			if host == "github.com" {
				parts := strings.Split(strings.Trim(u.Path, "/"), "/")
				if len(parts) >= 1 && parts[0] != "" {
					return fmt.Sprintf("https://avatars.githubusercontent.com/%s?s=96", url.PathEscape(parts[0]))
				}
			}
		}
	}
	if domain != "" {
		return fmt.Sprintf("https://www.google.com/s2/favicons?sz=64&domain=%s", url.QueryEscape(domain))
	}
	return ""
}

func pickTopWithActive[T any](items []T, active T, max int, slugOf func(T) string) []T {
	if len(items) <= max {
		return items
	}
	out := make([]T, 0, max+1)
	activeSlug := slugOf(active)
	found := false
	for _, it := range items[:max] {
		out = append(out, it)
		if slugOf(it) == activeSlug {
			found = true
		}
	}
	if !found {
		out = append(out, active)
	}
	return out
}

func pickTopAlternatives(items []AlternativeGroup, active AlternativeGroup, max int) []AlternativeGroup {
	return pickTopWithActive(items, active, max, func(a AlternativeGroup) string { return a.Slug })
}

func pickTopTags(items []TagGroup, active TagGroup, max int) []TagGroup {
	return pickTopWithActive(items, active, max, func(t TagGroup) string { return t.Slug })
}

func pickMoreComparisons(current Comparison, all []Comparison, max int) []Comparison {
	related := make([]Comparison, 0, max)
	other := make([]Comparison, 0, max)
	for _, c := range all {
		if c.Slug == current.Slug {
			continue
		}
		sameTool := c.ToolA.Slug == current.ToolA.Slug || c.ToolA.Slug == current.ToolB.Slug ||
			c.ToolB.Slug == current.ToolA.Slug || c.ToolB.Slug == current.ToolB.Slug
		sameCat := c.ToolA.CategorySlug == current.ToolA.CategorySlug
		if sameTool || sameCat {
			if len(related) < max {
				related = append(related, c)
			}
		} else if len(other) < max {
			other = append(other, c)
		}
	}
	out := append(related, other...)
	if len(out) > max {
		out = out[:max]
	}
	return out
}

func slugify(s string) string {
	var b strings.Builder
	prevHyphen := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevHyphen = false
		} else if !prevHyphen {
			b.WriteByte('-')
			prevHyphen = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func computeInitials(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return "TV"
	}
	if len(words) == 1 {
		runes := []rune(strings.ToUpper(words[0]))
		if len(runes) >= 2 {
			return string(runes[:2])
		}
		return string(runes[0])
	}
	first := []rune(strings.ToUpper(words[0]))[0]
	second := []rune(strings.ToUpper(words[1]))[0]
	return string([]rune{first, second})
}

func parseTemplates(templatesDir string) (pageTemplates, error) {
	var pt pageTemplates
	basePath := filepath.Join(templatesDir, "base.html")

	var err error
	pt.Index, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "index.html"))
	if err != nil {
		return pt, fmt.Errorf("parse index template: %w", err)
	}

	pt.Tool, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "tool.html"))
	if err != nil {
		return pt, fmt.Errorf("parse tool template: %w", err)
	}

	pt.Category, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "category.html"))
	if err != nil {
		return pt, fmt.Errorf("parse category template: %w", err)
	}

	pt.Alternative, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "alternative.html"))
	if err != nil {
		return pt, fmt.Errorf("parse alternative template: %w", err)
	}

	pt.AlternativesIndex, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "alternatives-index.html"))
	if err != nil {
		return pt, fmt.Errorf("parse alternatives-index template: %w", err)
	}

	pt.Compare, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "compare.html"))
	if err != nil {
		return pt, fmt.Errorf("parse compare template: %w", err)
	}

	pt.CompareIndex, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "compare-index.html"))
	if err != nil {
		return pt, fmt.Errorf("parse compare-index template: %w", err)
	}

	pt.StacksIndex, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "stacks.html"))
	if err != nil {
		return pt, fmt.Errorf("parse stacks template: %w", err)
	}

	pt.Stack, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "stack.html"))
	if err != nil {
		return pt, fmt.Errorf("parse stack template: %w", err)
	}

	pt.TagsIndex, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "tags-index.html"))
	if err != nil {
		return pt, fmt.Errorf("parse tags-index template: %w", err)
	}

	pt.Tag, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "tag.html"))
	if err != nil {
		return pt, fmt.Errorf("parse tag template: %w", err)
	}

	pt.Collection, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "collection.html"))
	if err != nil {
		return pt, fmt.Errorf("parse collection template: %w", err)
	}

	pt.Top, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "top.html"))
	if err != nil {
		return pt, fmt.Errorf("parse top template: %w", err)
	}

	pt.Changelog, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "changelog.html"))
	if err != nil {
		return pt, fmt.Errorf("parse changelog template: %w", err)
	}

	pt.Submit, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "submit.html"))
	if err != nil {
		return pt, fmt.Errorf("parse submit template: %w", err)
	}

	pt.About, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "about.html"))
	if err != nil {
		return pt, fmt.Errorf("parse about template: %w", err)
	}

	pt.Badges, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "badges.html"))
	if err != nil {
		return pt, fmt.Errorf("parse badges template: %w", err)
	}

	pt.Privacy, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "privacy.html"))
	if err != nil {
		return pt, fmt.Errorf("parse privacy template: %w", err)
	}

	pt.Terms, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "terms.html"))
	if err != nil {
		return pt, fmt.Errorf("parse terms template: %w", err)
	}

	pt.Contact, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "contact.html"))
	if err != nil {
		return pt, fmt.Errorf("parse contact template: %w", err)
	}

	pt.NotFound, err = template.ParseFiles(basePath, filepath.Join(templatesDir, "404.html"))
	if err != nil {
		return pt, fmt.Errorf("parse 404 template: %w", err)
	}

	return pt, nil
}

func renderPage(tmpl *template.Template, outPath string, data any) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("create output directory for %s: %w", outPath, err)
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		return fmt.Errorf("render %s: %w", outPath, err)
	}

	if err := os.WriteFile(outPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

func categoryGradient(catSlug string) string {
	switch catSlug {
	case "developer-tools":
		return "from-indigo-600 to-blue-500"
	case "productivity":
		return "from-emerald-600 to-teal-500"
	case "design":
		return "from-violet-600 to-fuchsia-500"
	case "analytics":
		return "from-amber-500 to-orange-500"
	case "utilities":
		return "from-cyan-600 to-sky-500"
	case "ai-ml":
		return "from-rose-600 to-pink-500"
	case "devops":
		return "from-slate-700 to-indigo-600"
	case "security-privacy":
		return "from-emerald-700 to-cyan-600"
	default:
		return "from-indigo-600 to-cyan-500"
	}
}

func categoryDescription(name string, count int) string {
	switch slugify(name) {
	case "developer-tools":
		return fmt.Sprintf("Explore %d curated developer tools including formatters, API clients, token debuggers, and code generators built for speed and privacy.", count)
	case "productivity":
		return fmt.Sprintf("Discover %d privacy-first productivity tools for typing mastery, PDF workflows, notes, and distraction-free daily work.", count)
	case "design":
		return fmt.Sprintf("Browse %d visual design, CSS layout, diagramming, image editing, and vector tools built to speed up your frontend workflow.", count)
	case "analytics":
		return fmt.Sprintf("Compare %d SEO audit and privacy-first web analytics utilities to inspect metadata, structured data, and site performance.", count)
	case "utilities":
		return fmt.Sprintf("Access %d lightweight browser utilities for instant QR generation, file conversion, encoding, and fast everyday web tasks.", count)
	case "ai-ml":
		return fmt.Sprintf("Run %d local AI and machine learning tools to host open-weight LLMs, RAG workspaces, and chat interfaces with full privacy.", count)
	case "devops":
		return fmt.Sprintf("Deploy and manage infrastructure with %d open-source DevOps platforms, reverse proxies, and self-hosting tools.", count)
	case "security-privacy":
		return fmt.Sprintf("Protect credentials, password vaults, photos, and encrypted files with %d privacy-first security tools audited on ToolVane.", count)
	default:
		unit := pluralize(count, "tool", "tools")
		return trimMetaDesc(fmt.Sprintf("Browse %d curated free and open-source %s %s vetted for privacy, pricing, and alternatives on ToolVane.", count, name, unit), 158)
	}
}

func buildIndexJSONLD(site SiteConfig, tools []Tool) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(tools))
	for i, t := range tools {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}

	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type":         "WebSite",
				"@id":           site.BaseURL + "/#website",
				"name":          site.Name,
				"alternateName": "vane.toolsaid.com",
				"description":   site.Description,
				"url":           site.BaseURL + "/",
				"publisher": map[string]any{
					"@id": site.BaseURL + "/#organization",
				},
			},
			{
				"@type": "Organization",
				"@id":   site.BaseURL + "/#organization",
				"name":  site.Name,
				"url":   site.BaseURL + "/",
				"logo": map[string]any{
					"@type":  "ImageObject",
					"url":    site.BaseURL + "/static/icon-512.png",
					"width":  512,
					"height": 512,
				},
				"sameAs": []string{site.RepoURL},
			},
			{
				"@type":           "ItemList",
				"name":            "ToolVane Tool Directory",
				"numberOfItems":   len(tools),
				"itemListElement": itemList,
			},
		},
	}
	return buildJSONLDScript(graph)
}

func formatStars(stars int) string {
	if stars >= 100000 {
		return fmt.Sprintf("%.0fk", float64(stars)/1000.0)
	}
	if stars >= 1000 {
		return fmt.Sprintf("%.1fk", float64(stars)/1000.0)
	}
	if stars > 0 {
		return fmt.Sprintf("%d", stars)
	}
	return ""
}

func applyStatToTool(t *Tool, st GitHubStat, now time.Time) {
	t.Stars = st.Stars
	t.StarsFormatted = formatStars(st.Stars)
	t.License = strings.TrimSpace(st.License)
	t.PushedAt = strings.TrimSpace(st.PushedAt)
	t.Archived = st.Archived
	t.ActiveRepo = !st.Archived && isRecentPush(t.PushedAt, st.UpdatedAt, 180, now)
}

func isRecentPush(pushedAt, updatedAt string, maxDays int, now time.Time) bool {
	dateStr := strings.TrimSpace(pushedAt)
	if dateStr == "" {
		return false
	}
	pushedTime, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false
	}
	ref := now
	if u := strings.TrimSpace(updatedAt); u != "" {
		if parsed, uErr := time.Parse("2006-01-02", u); uErr == nil && parsed.After(ref) {
			ref = parsed
		}
	}
	return ref.Sub(pushedTime) <= time.Duration(maxDays)*24*time.Hour
}

func applyGitHubStats(statsPath string, tools []Tool, categories []Category) error {
	if strings.TrimSpace(statsPath) == "" {
		return nil
	}
	raw, err := os.ReadFile(statsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read github stats %q: %w", statsPath, err)
	}
	var statsMap map[string]GitHubStat
	if err := json.Unmarshal(raw, &statsMap); err != nil {
		return fmt.Errorf("parse github stats %q: %w", statsPath, err)
	}
	now := time.Now().UTC()
	for i := range tools {
		if st, ok := statsMap[tools[i].Slug]; ok {
			applyStatToTool(&tools[i], st, now)
		}
	}
	for ci := range categories {
		for ti := range categories[ci].Tools {
			slug := categories[ci].Tools[ti].Slug
			if st, ok := statsMap[slug]; ok {
				applyStatToTool(&categories[ci].Tools[ti], st, now)
			}
		}
	}
	return nil
}

func applyVerifiedBadges(verifiedPath string, tools []Tool, categories []Category) error {
	if strings.TrimSpace(verifiedPath) == "" {
		return nil
	}
	raw, err := os.ReadFile(verifiedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read verified badges %q: %w", verifiedPath, err)
	}
	var verifiedMap map[string]VerifiedBadge
	if err := json.Unmarshal(raw, &verifiedMap); err != nil {
		return fmt.Errorf("parse verified badges %q: %w", verifiedPath, err)
	}
	for i := range tools {
		if vb, ok := verifiedMap[tools[i].Slug]; ok && vb.Verified {
			tools[i].Verified = true
		}
	}
	for ci := range categories {
		for ti := range categories[ci].Tools {
			slug := categories[ci].Tools[ti].Slug
			if vb, ok := verifiedMap[slug]; ok && vb.Verified {
				categories[ci].Tools[ti].Verified = true
			}
		}
	}
	return nil
}

func buildAlternativeGroups(tools []Tool, baseURL string) ([]AlternativeGroup, error) {
	altMap := make(map[string]*AlternativeGroup)
	for _, t := range tools {
		for _, link := range t.AlternativeLinks {
			grp, exists := altMap[link.Slug]
			if !exists {
				altPath := "/alternatives/" + link.Slug + "/"
				grp = &AlternativeGroup{
					Name:         link.Name,
					Slug:         link.Slug,
					Path:         altPath,
					CanonicalURL: baseURL + altPath,
				}
				altMap[link.Slug] = grp
			} else if grp.Name != link.Name {
				return nil, fmt.Errorf("alternative %q collides on slug %q with %q", link.Name, link.Slug, grp.Name)
			}
			grp.Tools = append(grp.Tools, t)
			grp.Count = len(grp.Tools)
		}
	}

	groups := make([]AlternativeGroup, 0, len(altMap))
	for _, g := range altMap {
		if g.Count == 1 {
			g.Description = trimMetaDesc(fmt.Sprintf("Explore 1 curated free and open-source %s alternative on ToolVane—vetted via GitHub PRs with pricing and features.", g.Name), 158)
		} else {
			g.Description = trimMetaDesc(fmt.Sprintf("Compare %d curated free and open-source %s alternatives on ToolVane—privacy-first tools vetted via GitHub PRs.", g.Count, g.Name), 158)
		}
		groups = append(groups, *g)
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})
	return groups, nil
}

func buildComparisons(alternatives []AlternativeGroup, tools []Tool, baseURL string) []Comparison {
	toolBySlug := make(map[string]int, len(tools))
	for i, t := range tools {
		toolBySlug[t.Slug] = i
	}

	pairMap := make(map[string]*Comparison)
	pairSharedSet := make(map[string]map[string]bool)

	for ai := range alternatives {
		alt := &alternatives[ai]
		if len(alt.Tools) < 2 {
			continue
		}
		seenAltComp := make(map[string]bool)
		for i := 0; i < len(alt.Tools); i++ {
			for j := i + 1; j < len(alt.Tools); j++ {
				a := alt.Tools[i]
				b := alt.Tools[j]
				if a.Slug == b.Slug {
					continue
				}
				if a.Slug > b.Slug {
					a, b = b, a
				}
				cmpSlug := a.Slug + "-vs-" + b.Slug
				cmpPath := "/compare/" + cmpSlug + "/"

				cmp, exists := pairMap[cmpSlug]
				if !exists {
					if idxA, ok := toolBySlug[a.Slug]; ok {
						a = tools[idxA]
					}
					if idxB, ok := toolBySlug[b.Slug]; ok {
						b = tools[idxB]
					}
					cmp = &Comparison{
						Slug:         cmpSlug,
						Title:        fmt.Sprintf("%s vs %s", a.Name, b.Name),
						Path:         cmpPath,
						CanonicalURL: baseURL + cmpPath,
						ToolA:        a,
						ToolB:        b,
					}
					pairMap[cmpSlug] = cmp
					pairSharedSet[cmpSlug] = make(map[string]bool)
				}
				if !pairSharedSet[cmpSlug][alt.Name] {
					pairSharedSet[cmpSlug][alt.Name] = true
					cmp.SharedAlternatives = append(cmp.SharedAlternatives, alt.Name)
				}
				if !seenAltComp[cmpSlug] {
					seenAltComp[cmpSlug] = true
					alt.Comparisons = append(alt.Comparisons, CompareLink{
						Title: cmp.Title,
						Slug:  cmpSlug,
						Path:  cmpPath,
					})
				}
			}
		}
	}

	comparisons := make([]Comparison, 0, len(pairMap))
	for _, cmp := range pairMap {
		sort.Strings(cmp.SharedAlternatives)
		sharedLabel := strings.Join(cmp.SharedAlternatives, ", ")
		fullDesc := fmt.Sprintf(
			"Compare %s vs %s side-by-side (%s alternatives): pricing, open-source status, GitHub stars, license, and key features on ToolVane.",
			cmp.ToolA.Name, cmp.ToolB.Name, sharedLabel,
		)
		if utf8.RuneCountInString(fullDesc) <= 158 {
			cmp.Description = fullDesc
		} else if len(cmp.SharedAlternatives) > 0 {
			oneAltDesc := fmt.Sprintf(
				"Compare %s vs %s side-by-side (%s alternative): pricing, open-source status, GitHub stars, license, and key features on ToolVane.",
				cmp.ToolA.Name, cmp.ToolB.Name, cmp.SharedAlternatives[0],
			)
			if utf8.RuneCountInString(oneAltDesc) <= 158 {
				cmp.Description = oneAltDesc
			} else {
				cmp.Description = trimMetaDesc(fmt.Sprintf(
					"Compare %s vs %s side-by-side: pricing, open-source license, GitHub stars, and key features on ToolVane.",
					cmp.ToolA.Name, cmp.ToolB.Name,
				), 158)
			}
		} else {
			cmp.Description = trimMetaDesc(fmt.Sprintf(
				"Compare %s vs %s side-by-side: pricing, open-source license, GitHub stars, and key features on ToolVane.",
				cmp.ToolA.Name, cmp.ToolB.Name,
			), 158)
		}
		comparisons = append(comparisons, *cmp)
	}

	sort.Slice(comparisons, func(i, j int) bool {
		if len(comparisons[i].SharedAlternatives) != len(comparisons[j].SharedAlternatives) {
			return len(comparisons[i].SharedAlternatives) > len(comparisons[j].SharedAlternatives)
		}
		starsI := comparisons[i].ToolA.Stars + comparisons[i].ToolB.Stars
		starsJ := comparisons[j].ToolA.Stars + comparisons[j].ToolB.Stars
		if starsI != starsJ {
			return starsI > starsJ
		}
		return comparisons[i].Slug < comparisons[j].Slug
	})

	for _, cmp := range comparisons {
		if idxA, ok := toolBySlug[cmp.ToolA.Slug]; ok {
			tools[idxA].CompareLinks = append(tools[idxA].CompareLinks, CompareLink{
				Title:     cmp.Title,
				OtherName: cmp.ToolB.Name,
				Slug:      cmp.Slug,
				Path:      cmp.Path,
			})
		}
		if idxB, ok := toolBySlug[cmp.ToolB.Slug]; ok {
			tools[idxB].CompareLinks = append(tools[idxB].CompareLinks, CompareLink{
				Title:     cmp.Title,
				OtherName: cmp.ToolA.Name,
				Slug:      cmp.Slug,
				Path:      cmp.Path,
			})
		}
	}

	return comparisons
}

func buildCompareJSONLD(site SiteConfig, cmp Comparison) (template.HTML, error) {
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": cmp.Title, "item": cmp.CanonicalURL},
				},
			},
			{
				"@type":       "WebPage",
				"name":        cmp.Title + " Comparison",
				"description": cmp.Description,
				"url":         cmp.CanonicalURL,
			},
			{
				"@type": "FAQPage",
				"mainEntity": []map[string]any{
					{
						"@type": "Question",
						"name":  fmt.Sprintf("How does pricing compare between %s and %s?", cmp.ToolA.Name, cmp.ToolB.Name),
						"acceptedAnswer": map[string]any{
							"@type": "Answer",
							"text":  fmt.Sprintf("%s uses a %s pricing model, while %s uses a %s pricing model.", cmp.ToolA.Name, cmp.ToolA.Pricing, cmp.ToolB.Name, cmp.ToolB.Pricing),
						},
					},
					{
						"@type": "Question",
						"name":  fmt.Sprintf("Are %s and %s open source?", cmp.ToolA.Name, cmp.ToolB.Name),
						"acceptedAnswer": map[string]any{
							"@type": "Answer",
							"text": fmt.Sprintf("%s open source: %t. %s open source: %t.",
								cmp.ToolA.Name, cmp.ToolA.OpenSource, cmp.ToolB.Name, cmp.ToolB.OpenSource),
						},
					},
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func loadAndValidateStacks(stacksDir, baseURL string, tools []Tool) ([]Stack, error) {
	if strings.TrimSpace(stacksDir) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(stacksDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read stacks directory %q: %w", stacksDir, err)
	}

	toolMap := make(map[string]Tool, len(tools))
	for _, t := range tools {
		toolMap[t.Slug] = t
	}

	var stackErrs []string
	seenSlugs := make(map[string]string)
	stacks := make([]Stack, 0, len(entries))

	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(stacksDir, name)
		if entry.IsDir() || name == ".gitkeep" {
			continue
		}
		if filepath.Ext(name) != ".json" {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: expected a .json file", name))
			continue
		}

		raw, err := os.ReadFile(fullPath)
		if err != nil {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: read error: %v", name, err))
			continue
		}

		var s Stack
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s); err != nil {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: invalid JSON: %v", name, err))
			continue
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: unexpected trailing JSON data", name))
			continue
		}

		s.Name = strings.TrimSpace(s.Name)
		s.Slug = strings.TrimSpace(s.Slug)
		s.Badge = strings.TrimSpace(s.Badge)
		s.Tagline = strings.TrimSpace(s.Tagline)
		s.Description = strings.TrimSpace(s.Description)

		expectedSlug := strings.TrimSuffix(name, ".json")
		if nLen := utf8.RuneCountInString(s.Name); nLen < 1 || nLen > 80 {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: name must be 1-80 chars", name))
		}
		if !slugRegex.MatchString(s.Slug) || s.Slug != expectedSlug {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: slug %q must match filename and kebab-case rules", name, s.Slug))
		} else if prev, dup := seenSlugs[s.Slug]; dup {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: duplicate slug %q (used in %s)", name, s.Slug, prev))
		} else {
			seenSlugs[s.Slug] = name
		}
		if tLen := utf8.RuneCountInString(s.Tagline); tLen < 1 || tLen > 160 {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: tagline must be 1-160 chars", name))
		}
		if dLen := utf8.RuneCountInString(s.Description); dLen < 1 || dLen > 600 {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: description must be 1-600 chars", name))
		}

		if len(s.Tools) < 2 || len(s.Tools) > 12 {
			stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: tools must contain between 2 and 12 items", name))
		} else {
			seenTools := make(map[string]bool)
			cleaned := make([]string, 0, len(s.Tools))
			resolved := make([]Tool, 0, len(s.Tools))
			for _, ref := range s.Tools {
				slug := strings.TrimSpace(ref)
				if slug == "" || seenTools[slug] {
					stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: invalid or duplicate tool slug %q", name, ref))
					continue
				}
				seenTools[slug] = true
				t, ok := toolMap[slug]
				if !ok {
					stackErrs = append(stackErrs, fmt.Sprintf("stacks/%s: references unknown tool slug %q", name, slug))
					continue
				}
				cleaned = append(cleaned, slug)
				resolved = append(resolved, t)
			}
			s.Tools = cleaned
			s.ResolvedTools = resolved
			s.Count = len(resolved)
		}

		s.Path = "/stacks/" + s.Slug + "/"
		s.CanonicalURL = baseURL + s.Path
		stacks = append(stacks, s)
	}

	if len(stackErrs) > 0 {
		return nil, errors.New(strings.Join(stackErrs, "\n"))
	}

	sort.Slice(stacks, func(i, j int) bool {
		return strings.ToLower(stacks[i].Name) < strings.ToLower(stacks[j].Name)
	})
	return stacks, nil
}

func buildStacksIndexJSONLD(site SiteConfig, stacks []Stack) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(stacks))
	for i, s := range stacks {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     s.Name,
			"url":      s.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Stacks", "item": site.BaseURL + "/stacks/"},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        "Curated Tool Stacks | ToolVane",
				"description": "Hand-picked collections of free and open-source tools on ToolVane.",
				"url":         site.BaseURL + "/stacks/",
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   len(stacks),
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildStackJSONLD(site SiteConfig, s Stack) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(s.ResolvedTools))
	for i, t := range s.ResolvedTools {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Stacks", "item": site.BaseURL + "/stacks/"},
					{"@type": "ListItem", "position": 3, "name": s.Name, "item": s.CanonicalURL},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        s.Name,
				"description": s.Description,
				"url":         s.CanonicalURL,
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   len(s.ResolvedTools),
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildAlternativeJSONLD(site SiteConfig, alt AlternativeGroup) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(alt.Tools))
	for i, t := range alt.Tools {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}

	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": alt.Name + " Alternatives", "item": alt.CanonicalURL},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        fmt.Sprintf("Best %s Alternatives — ToolVane", alt.Name),
				"description": alt.Description,
				"url":         alt.CanonicalURL,
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   alt.Count,
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildCategoryJSONLD(site SiteConfig, cat Category) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(cat.Tools))
	for i, t := range cat.Tools {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}

	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": cat.Name, "item": cat.CanonicalURL},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        fmt.Sprintf("Best %s Tools — ToolVane", cat.Name),
				"description": cat.Description,
				"url":         cat.CanonicalURL,
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   cat.Count,
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func pluralize(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func fitTitle(candidates ...string) string {
	const maxLen = 60
	const brandSuffix = " | ToolVane"
	for _, c := range candidates {
		if utf8.RuneCountInString(c) <= maxLen {
			return c
		}
	}
	if len(candidates) == 0 {
		return "ToolVane"
	}
	last := candidates[len(candidates)-1]
	hasSuffix := strings.HasSuffix(last, brandSuffix)
	if hasSuffix {
		base := strings.TrimSuffix(last, brandSuffix)
		limit := maxLen - utf8.RuneCountInString(brandSuffix)
		if limit > 0 {
			trimmed := trimWordBoundary(base, limit)
			if trimmed != "" {
				return trimmed + brandSuffix
			}
		}
	}
	return trimWordBoundary(last, maxLen)
}

func trimWordBoundary(s string, max int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	cut := string(runes[:max])
	if idx := strings.LastIndexAny(cut, " -/"); idx > max/2 {
		cut = strings.TrimRight(cut[:idx], " -/,:")
	}
	return strings.TrimSpace(cut)
}

func trimMetaDesc(s string, max int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	trimmed := trimWordBoundary(s, max-1)
	trimmed = strings.TrimRight(trimmed, ".,;:- ")
	return trimmed + "…"
}

func fitToolMetaDesc(tool Tool) string {
	tagline := strings.TrimSpace(tool.Tagline)
	n := utf8.RuneCountInString(tagline)
	if n >= 110 && n <= 160 {
		return tagline
	}
	if n < 110 {
		expanded := fmt.Sprintf("%s Explore %s (%s) pricing, features, and alternatives on ToolVane.", tagline, tool.Name, tool.Pricing)
		if utf8.RuneCountInString(expanded) < 110 {
			expanded = fmt.Sprintf("%s Explore %s (%s %s tool) pricing, alternatives, and reviews on ToolVane.", tagline, tool.Name, tool.Pricing, tool.Category)
		}
		return trimMetaDesc(expanded, 158)
	}
	return trimMetaDesc(tagline, 158)
}

func ensureMinMetaDesc(desc, extra string) string {
	d := strings.TrimSpace(desc)
	if utf8.RuneCountInString(d) >= 110 {
		return trimMetaDesc(d, 158)
	}
	return trimMetaDesc(d+extra, 158)
}

func schemaApplicationCategory(category string) string {
	switch category {
	case "Developer Tools", "DevOps", "AI & ML":
		return "DeveloperApplication"
	case "Design":
		return "DesignApplication"
	case "Security & Privacy":
		return "SecurityApplication"
	case "Analytics", "Productivity":
		return "BusinessApplication"
	case "Education":
		return "EducationalApplication"
	default:
		return "UtilitiesApplication"
	}
}

func schemaOperatingSystem(tool Tool) string {
	haystack := strings.ToLower(strings.Join([]string{
		tool.Tagline,
		tool.Description,
		strings.Join(tool.Tags, " "),
	}, " "))

	localSignals := []string{"cli", "terminal", "desktop", "self-hosted", "docker", "kubernetes", "linux", "macos", "windows", "editor", "ide", "3d", "native"}
	webSignals := []string{"web", "browser", "saas", "online", "cloud"}

	hasLocal := false
	for _, kw := range localSignals {
		if strings.Contains(haystack, kw) {
			hasLocal = true
			break
		}
	}
	hasWeb := false
	for _, kw := range webSignals {
		if strings.Contains(haystack, kw) {
			hasWeb = true
			break
		}
	}
	if hasLocal && hasWeb {
		return "Web, Windows, macOS, Linux"
	}
	if hasLocal {
		return "Windows, macOS, Linux"
	}
	return "Web"
}

func buildToolJSONLD(site SiteConfig, tool Tool) (template.HTML, error) {
	var sameAs any = tool.URL
	if tool.RepoURL != "" {
		sameAs = []string{tool.URL, tool.RepoURL}
	}

	app := map[string]any{
		"@type":               "SoftwareApplication",
		"@id":                 tool.CanonicalURL + "#software",
		"name":                tool.Name,
		"description":         tool.Description,
		"url":                 tool.CanonicalURL,
		"applicationCategory": schemaApplicationCategory(tool.Category),
		"operatingSystem":     schemaOperatingSystem(tool),
		"datePublished":       tool.SubmittedAt,
		"sameAs":              sameAs,
		"keywords":            strings.Join(tool.Tags, ", "),
		"isAccessibleForFree": tool.Pricing == "Free" || tool.Pricing == "Open Source" || tool.Pricing == "Freemium",
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  site.Name,
			"url":   site.BaseURL + "/",
		},
	}
	if tool.Pricing == "Free" || tool.Pricing == "Open Source" || tool.Pricing == "Freemium" {
		app["offers"] = map[string]any{
			"@type":         "Offer",
			"price":         "0",
			"priceCurrency": "USD",
		}
	}

	freeAnswer := fmt.Sprintf("%s uses a %s pricing model and can be accessed at %s.", tool.Name, tool.Pricing, tool.Domain)
	if tool.Pricing == "Free" || tool.Pricing == "Open Source" {
		freeAnswer = fmt.Sprintf("Yes, %s is %s and available at %s.", tool.Name, strings.ToLower(tool.Pricing), tool.Domain)
	}
	ossAnswer := fmt.Sprintf("%s is currently not listed with a public open-source repository.", tool.Name)
	if tool.OpenSource && tool.RepoURL != "" {
		ossAnswer = fmt.Sprintf("Yes, %s is open source and its repository is available at %s.", tool.Name, tool.RepoURL)
	} else if tool.OpenSource {
		ossAnswer = fmt.Sprintf("Yes, %s is open source.", tool.Name)
	}

	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": tool.Category, "item": site.BaseURL + "/category/" + tool.CategorySlug + "/"},
					{"@type": "ListItem", "position": 3, "name": tool.Name, "item": tool.CanonicalURL},
				},
			},
			app,
			{
				"@type": "FAQPage",
				"mainEntity": []map[string]any{
					{
						"@type": "Question",
						"name":  fmt.Sprintf("Is %s free to use?", tool.Name),
						"acceptedAnswer": map[string]any{
							"@type": "Answer",
							"text":  freeAnswer,
						},
					},
					{
						"@type": "Question",
						"name":  fmt.Sprintf("Is %s open source?", tool.Name),
						"acceptedAnswer": map[string]any{
							"@type": "Answer",
							"text":  ossAnswer,
						},
					},
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildJSONLDScript(v any) (template.HTML, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	// Prevent premature </script> closing inside JSON string literals.
	safe := strings.ReplaceAll(string(raw), "</", `<\/`)
	return template.HTML(`<script type="application/ld+json">` + safe + `</script>`), nil
}

func pickRelatedTools(current Tool, all []Tool, limit int) []Tool {
	sameCat := make([]Tool, 0, limit)
	others := make([]Tool, 0, limit)
	for _, candidate := range all {
		if candidate.Slug == current.Slug {
			continue
		}
		if candidate.CategorySlug == current.CategorySlug {
			sameCat = append(sameCat, candidate)
		} else {
			others = append(others, candidate)
		}
	}

	related := make([]Tool, 0, limit)
	for _, t := range sameCat {
		if len(related) >= limit {
			break
		}
		related = append(related, t)
	}
	for _, t := range others {
		if len(related) >= limit {
			break
		}
		related = append(related, t)
	}
	return related
}

func buildTagGroups(tools []Tool, baseURL string, minCount int) []TagGroup {
	bySlug := make(map[string]*TagGroup)
	for _, t := range tools {
		seenInTool := make(map[string]bool)
		for _, rawTag := range t.Tags {
			tagSlug := slugify(rawTag)
			if tagSlug == "" || seenInTool[tagSlug] {
				continue
			}
			seenInTool[tagSlug] = true
			grp, exists := bySlug[tagSlug]
			if !exists {
				tagPath := "/tag/" + tagSlug + "/"
				grp = &TagGroup{
					Name:         rawTag,
					Slug:         tagSlug,
					Path:         tagPath,
					CanonicalURL: baseURL + tagPath,
				}
				bySlug[tagSlug] = grp
			}
			grp.Tools = append(grp.Tools, t)
			grp.Count = len(grp.Tools)
		}
	}

	qualifying := make(map[string]bool)
	groups := make([]TagGroup, 0, len(bySlug))
	for _, grp := range bySlug {
		if grp.Count < minCount {
			continue
		}
		qualifying[grp.Slug] = true
		grp.Description = trimMetaDesc(fmt.Sprintf("Explore %d curated free and open-source #%s tools on ToolVane—compare pricing, GitHub stars, licenses, and self-hosted options.", grp.Count, grp.Name), 158)
		groups = append(groups, *grp)
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})

	for i := range tools {
		links := make([]TagLink, 0, len(tools[i].Tags))
		for _, rawTag := range tools[i].Tags {
			tagSlug := slugify(rawTag)
			if qualifying[tagSlug] {
				links = append(links, TagLink{
					Name:    rawTag,
					Slug:    tagSlug,
					Path:    "/tag/" + tagSlug + "/",
					HasPage: true,
				})
			} else {
				links = append(links, TagLink{
					Name:    rawTag,
					Slug:    tagSlug,
					Path:    "/?q=" + url.QueryEscape(rawTag),
					HasPage: false,
				})
			}
		}
		tools[i].TagLinks = links
	}

	return groups
}

func buildTagJSONLD(site SiteConfig, tg TagGroup) (template.HTML, error) {
	itemList := make([]map[string]any, 0, len(tg.Tools))
	for i, t := range tg.Tools {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "#" + tg.Name, "item": tg.CanonicalURL},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        fmt.Sprintf("Best #%s Tools — ToolVane", tg.Name),
				"description": tg.Description,
				"url":         tg.CanonicalURL,
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   len(tg.Tools),
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildChangelogGroups(tools []Tool) []ChangelogGroup {
	byDate := make(map[string][]Tool)
	dates := make([]string, 0)
	for _, t := range tools {
		if _, exists := byDate[t.SubmittedAt]; !exists {
			dates = append(dates, t.SubmittedAt)
		}
		byDate[t.SubmittedAt] = append(byDate[t.SubmittedAt], t)
	}
	sort.Slice(dates, func(i, j int) bool {
		return dates[i] > dates[j]
	})
	groups := make([]ChangelogGroup, 0, len(dates))
	for _, d := range dates {
		groups = append(groups, ChangelogGroup{
			Date:  d,
			Tools: byDate[d],
		})
	}
	return groups
}

func buildChangelogJSONLD(site SiteConfig, tools []Tool) (template.HTML, error) {
	limit := len(tools)
	if limit > 25 {
		limit = 25
	}
	itemList := make([]map[string]any, 0, limit)
	for i := 0; i < limit; i++ {
		itemList = append(itemList, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     tools[i].Name,
			"url":      tools[i].CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Changelog", "item": site.BaseURL + "/changelog/"},
				},
			},
			{
				"@type":       "CollectionPage",
				"name":        "ToolVane Changelog",
				"description": "Chronological timeline of newly listed tools on ToolVane.",
				"url":         site.BaseURL + "/changelog/",
				"mainEntity": map[string]any{
					"@type":           "ItemList",
					"numberOfItems":   limit,
					"itemListElement": itemList,
				},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildSubmitJSONLD(site SiteConfig) (template.HTML, error) {
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Submit a Tool", "item": site.BaseURL + "/submit/"},
				},
			},
			{
				"@type":       "WebPage",
				"name":        "Submit a Tool — ToolVane",
				"description": "Interactive tool JSON & GitHub PR generator for ToolVane.",
				"url":         site.BaseURL + "/submit/",
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildAlternativesIndexJSONLD(site SiteConfig, alternatives []AlternativeGroup) (template.HTML, error) {
	items := make([]map[string]any, 0, len(alternatives))
	for i, alt := range alternatives {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     alt.Name + " Alternatives",
			"url":      alt.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Alternatives", "item": site.BaseURL + "/alternatives/"},
				},
			},
			{
				"@type":           "CollectionPage",
				"name":            "Open-Source & Free Alternatives Directory",
				"url":             site.BaseURL + "/alternatives/",
				"numberOfItems":   len(alternatives),
				"mainEntity":      map[string]any{"@type": "ItemList", "itemListElement": items},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildCompareIndexJSONLD(site SiteConfig, comparisons []Comparison) (template.HTML, error) {
	items := make([]map[string]any, 0, len(comparisons))
	for i, cmp := range comparisons {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     cmp.Title,
			"url":      cmp.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Compare", "item": site.BaseURL + "/compare/"},
				},
			},
			{
				"@type":         "CollectionPage",
				"name":          "Compare Developer & Open-Source Tools",
				"url":           site.BaseURL + "/compare/",
				"numberOfItems": len(comparisons),
				"mainEntity":    map[string]any{"@type": "ItemList", "itemListElement": items},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildTagsIndexJSONLD(site SiteConfig, tags []TagGroup) (template.HTML, error) {
	items := make([]map[string]any, 0, len(tags))
	for i, tg := range tags {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     "#" + tg.Name,
			"url":      tg.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": "Tags", "item": site.BaseURL + "/tags/"},
				},
			},
			{
				"@type":         "CollectionPage",
				"name":          "Browse Tools by Tag",
				"url":           site.BaseURL + "/tags/",
				"numberOfItems": len(tags),
				"mainEntity":    map[string]any{"@type": "ItemList", "itemListElement": items},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildCollectionJSONLD(site SiteConfig, breadcrumb, heading, description, pageURL string, tools []Tool) (template.HTML, error) {
	items := make([]map[string]any, 0, len(tools))
	for i, t := range tools {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      t.CanonicalURL,
		})
	}
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": breadcrumb, "item": pageURL},
				},
			},
			{
				"@type":         "CollectionPage",
				"name":          heading,
				"description":   description,
				"url":           pageURL,
				"numberOfItems": len(tools),
				"mainEntity":    map[string]any{"@type": "ItemList", "itemListElement": items},
			},
		},
	}
	return buildJSONLDScript(graph)
}

func buildStaticPageJSONLD(site SiteConfig, schemaType, name, description, relPath string) (template.HTML, error) {
	pageURL := site.BaseURL + relPath
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]any{
					{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"},
					{"@type": "ListItem", "position": 2, "name": name, "item": pageURL},
				},
			},
			{
				"@type":       schemaType,
				"name":        name + " — ToolVane",
				"description": description,
				"url":         pageURL,
			},
		},
	}
	return buildJSONLDScript(graph)
}

func pageRelURL(page int) string {
	if page <= 1 {
		return "/"
	}
	return fmt.Sprintf("/page/%d/", page)
}

func buildPagination(totalItems, perPage, currentPage int) Pagination {
	totalPages := (totalItems + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}
	if currentPage < 1 {
		currentPage = 1
	}
	if currentPage > totalPages {
		currentPage = totalPages
	}

	startItem := 0
	endItem := 0
	if totalItems > 0 {
		startItem = (currentPage-1)*perPage + 1
		endItem = currentPage * perPage
		if endItem > totalItems {
			endItem = totalItems
		}
	}

	pages := make([]PageLink, 0, totalPages)
	for p := 1; p <= totalPages; p++ {
		pages = append(pages, PageLink{
			Number:  p,
			URL:     pageRelURL(p),
			Current: p == currentPage,
		})
	}

	p := Pagination{
		CurrentPage: currentPage,
		TotalPages:  totalPages,
		PerPage:     perPage,
		TotalItems:  totalItems,
		StartItem:   startItem,
		EndItem:     endItem,
		HasPrev:     currentPage > 1,
		HasNext:     currentPage < totalPages,
		Pages:       pages,
	}
	if p.HasPrev {
		p.PrevURL = pageRelURL(currentPage - 1)
	}
	if p.HasNext {
		p.NextURL = pageRelURL(currentPage + 1)
	}
	return p
}

func buildSearchEntries(tools []Tool) []SearchEntry {
	entries := make([]SearchEntry, 0, len(tools))
	for _, t := range tools {
		entries = append(entries, SearchEntry{
			Name:           t.Name,
			Slug:           t.Slug,
			URL:            t.URL,
			Tagline:        t.Tagline,
			Category:       t.Category,
			CategorySlug:   t.CategorySlug,
			Tags:           t.Tags,
			Pricing:        t.Pricing,
			OpenSource:     t.OpenSource,
			Featured:       t.Featured,
			Verified:       t.Verified,
			Logo:           t.Logo,
			Initials:       t.Initials,
			AvatarGradient: t.AvatarGradient,
			Domain:         t.Domain,
			Path:           t.Path,
			SubmittedAt:    t.SubmittedAt,
			Stars:          t.Stars,
			StarsFormatted: t.StarsFormatted,
			License:        t.License,
			PushedAt:       t.PushedAt,
			Archived:       t.Archived,
			ActiveRepo:     t.ActiveRepo,
		})
	}
	return entries
}

func writeSearchIndex(outPath string, tools []Tool) error {
	entries := buildSearchEntries(tools)

	data, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("marshal search index: %w", err)
	}
	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return fmt.Errorf("write search index: %w", err)
	}
	return nil
}

func writeAPICatalog(outPath string, site SiteConfig, tools []Tool, categories []Category) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("create api directory: %w", err)
	}

	apiCats := make([]APICategory, 0, len(categories))
	for _, c := range categories {
		apiCats = append(apiCats, APICategory{
			Name:        c.Name,
			Slug:        c.Slug,
			Description: c.Description,
			Count:       c.Count,
			URL:         c.CanonicalURL,
		})
	}

	payload := APICatalog{
		Name:        site.Name,
		URL:         site.BaseURL + "/",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		TotalTools:  len(tools),
		Categories:  apiCats,
		Tools:       buildSearchEntries(tools),
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal api/tools.json: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(outPath, raw, 0644); err != nil {
		return fmt.Errorf("write api/tools.json: %w", err)
	}
	return nil
}

func writeLLMsTxt(outPath string, site SiteConfig, tools []Tool, categories []Category, alternatives []AlternativeGroup, comparisons []Comparison, stacks []Stack, tags []TagGroup) error {
	var b strings.Builder
	b.WriteString("# " + site.Name + "\n\n")
	b.WriteString("> " + site.Description + "\n\n")
	b.WriteString("## Machine-Readable Endpoints & Utilities\n\n")
	fmt.Fprintf(&b, "- [Full JSON API Catalog](%s/api/tools.json): All %d curated tools and categories in structured JSON.\n", site.BaseURL, len(tools))
	fmt.Fprintf(&b, "- [Search Index JSON](%s/search-index.json): Compact client search index.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Open Source Tools](%s/open-source/): Curated open-source projects.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Top Open-Source Leaderboard](%s/top/): Most starred projects ranked by GitHub stars.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Free Tools](%s/free/): Zero-cost and open-source tools.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Alternatives Directory](%s/alternatives/): Free replacements for commercial tools.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Compare Tools](%s/compare/): Interactive side-by-side matrix and guides.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Browse Tags](%s/tags/): Topic archives across the directory.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Submit a Tool](%s/submit/): Interactive tool submission builder.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Badges & Verification](%s/badges/): Embeddable SVG badges and automatic verification.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [About](%s/about/): Directory mission, stats, and Git architecture.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Contact](%s/contact/): Updates, removal requests, and support.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Privacy Policy](%s/privacy/): Zero-account static architecture & storage policy.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Terms of Use](%s/terms/): Directory guidelines and MIT license scope.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Changelog](%s/changelog/): Chronological additions timeline.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [RSS Feed](%s/rss.xml): Latest curated tool additions.\n", site.BaseURL)
	fmt.Fprintf(&b, "- [Sitemap XML](%s/sitemap.xml): Canonical URL index.\n\n", site.BaseURL)

	b.WriteString("## Categories\n\n")
	for _, c := range categories {
		fmt.Fprintf(&b, "- [%s](%s): %d tools — %s\n", c.Name, c.CanonicalURL, c.Count, c.Description)
	}

	if len(tags) > 0 {
		b.WriteString("\n## Popular Tags\n\n")
		for _, tg := range tags {
			fmt.Fprintf(&b, "- [#%s](%s): %d tools\n", tg.Name, tg.CanonicalURL, tg.Count)
		}
	}

	if len(stacks) > 0 {
		b.WriteString("\n## Curated Stacks\n\n")
		for _, s := range stacks {
			fmt.Fprintf(&b, "- [%s](%s): %d tools — %s\n", s.Name, s.CanonicalURL, s.Count, s.Tagline)
		}
	}

	if len(alternatives) > 0 {
		b.WriteString("\n## Alternatives Guides\n\n")
		for _, a := range alternatives {
			fmt.Fprintf(&b, "- [%s Alternatives](%s): %d curated options\n", a.Name, a.CanonicalURL, a.Count)
		}
	}

	if len(comparisons) > 0 {
		b.WriteString("\n## Comparisons\n\n")
		for _, cmp := range comparisons {
			fmt.Fprintf(&b, "- [%s](%s): %s vs %s comparison\n", cmp.Title, cmp.CanonicalURL, cmp.ToolA.Name, cmp.ToolB.Name)
		}
	}

	b.WriteString("\n## Curated Tools\n\n")
	for _, t := range tools {
		meta := fmt.Sprintf("%s, %s", t.Category, t.Pricing)
		if t.OpenSource {
			meta += ", Open Source"
		}
		if t.Verified {
			meta += ", Verified"
		}
		fmt.Fprintf(&b, "- [%s](%s) (%s): %s\n", t.Name, t.CanonicalURL, meta, t.Tagline)
	}

	if err := os.WriteFile(outPath, []byte(b.String()), 0644); err != nil {
		return fmt.Errorf("write llms.txt: %w", err)
	}
	return nil
}

func writeSitemap(outPath, baseURL string, tools []Tool, categories []Category, alternatives []AlternativeGroup, comparisons []Comparison, stacks []Stack, tags []TagGroup) error {
	latestDate := ""
	stackURLs := 0
	if len(stacks) > 0 {
		stackURLs = 1 + len(stacks)
	}
	urls := make([]SitemapURL, 0, 14+len(categories)+len(alternatives)+len(comparisons)+stackURLs+len(tags)+len(tools))

	for _, t := range tools {
		if t.SubmittedAt > latestDate {
			latestDate = t.SubmittedAt
		}
	}

	urls = append(urls,
		SitemapURL{
			Loc:        baseURL + "/",
			LastMod:    latestDate,
			ChangeFreq: "daily",
			Priority:   "1.0",
		},
		SitemapURL{
			Loc:        baseURL + "/top/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.9",
		},
		SitemapURL{
			Loc:        baseURL + "/open-source/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.9",
		},
		SitemapURL{
			Loc:        baseURL + "/free/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.9",
		},
		SitemapURL{
			Loc:        baseURL + "/alternatives/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.85",
		},
		SitemapURL{
			Loc:        baseURL + "/compare/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.85",
		},
		SitemapURL{
			Loc:        baseURL + "/tags/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.8",
		},
		SitemapURL{
			Loc:        baseURL + "/changelog/",
			LastMod:    latestDate,
			ChangeFreq: "daily",
			Priority:   "0.75",
		},
		SitemapURL{
			Loc:        baseURL + "/submit/",
			LastMod:    latestDate,
			ChangeFreq: "monthly",
			Priority:   "0.7",
		},
		SitemapURL{
			Loc:        baseURL + "/badges/",
			LastMod:    latestDate,
			ChangeFreq: "monthly",
			Priority:   "0.7",
		},
		SitemapURL{
			Loc:        baseURL + "/about/",
			LastMod:    latestDate,
			ChangeFreq: "monthly",
			Priority:   "0.6",
		},
		SitemapURL{
			Loc:        baseURL + "/contact/",
			LastMod:    latestDate,
			ChangeFreq: "monthly",
			Priority:   "0.5",
		},
		SitemapURL{
			Loc:        baseURL + "/privacy/",
			LastMod:    latestDate,
			ChangeFreq: "yearly",
			Priority:   "0.4",
		},
		SitemapURL{
			Loc:        baseURL + "/terms/",
			LastMod:    latestDate,
			ChangeFreq: "yearly",
			Priority:   "0.4",
		},
	)

	for _, c := range categories {
		catLastMod := latestDate
		if len(c.Tools) > 0 {
			catLastMod = c.Tools[0].SubmittedAt
			for _, ct := range c.Tools {
				if ct.SubmittedAt > catLastMod {
					catLastMod = ct.SubmittedAt
				}
			}
		}
		urls = append(urls, SitemapURL{
			Loc:        c.CanonicalURL,
			LastMod:    catLastMod,
			ChangeFreq: "weekly",
			Priority:   "0.8",
		})
	}

	for _, alt := range alternatives {
		if alt.Count < minIndexableAlternativeTools {
			continue
		}
		altLastMod := latestDate
		if len(alt.Tools) > 0 {
			altLastMod = alt.Tools[0].SubmittedAt
			for _, at := range alt.Tools {
				if at.SubmittedAt > altLastMod {
					altLastMod = at.SubmittedAt
				}
			}
		}
		urls = append(urls, SitemapURL{
			Loc:        alt.CanonicalURL,
			LastMod:    altLastMod,
			ChangeFreq: "weekly",
			Priority:   "0.8",
		})
	}

	for _, cmp := range comparisons {
		cmpLastMod := cmp.ToolA.SubmittedAt
		if cmp.ToolB.SubmittedAt > cmpLastMod {
			cmpLastMod = cmp.ToolB.SubmittedAt
		}
		urls = append(urls, SitemapURL{
			Loc:        cmp.CanonicalURL,
			LastMod:    cmpLastMod,
			ChangeFreq: "weekly",
			Priority:   "0.75",
		})
	}

	if len(stacks) > 0 {
		urls = append(urls, SitemapURL{
			Loc:        baseURL + "/stacks/",
			LastMod:    latestDate,
			ChangeFreq: "weekly",
			Priority:   "0.85",
		})
		for _, s := range stacks {
			urls = append(urls, SitemapURL{
				Loc:        s.CanonicalURL,
				LastMod:    latestDate,
				ChangeFreq: "weekly",
				Priority:   "0.8",
			})
		}
	}

	for _, tg := range tags {
		tagLastMod := latestDate
		if len(tg.Tools) > 0 {
			tagLastMod = tg.Tools[0].SubmittedAt
			for _, tt := range tg.Tools {
				if tt.SubmittedAt > tagLastMod {
					tagLastMod = tt.SubmittedAt
				}
			}
		}
		urls = append(urls, SitemapURL{
			Loc:        tg.CanonicalURL,
			LastMod:    tagLastMod,
			ChangeFreq: "weekly",
			Priority:   "0.75",
		})
	}

	for _, t := range tools {
		urls = append(urls, SitemapURL{
			Loc:        t.CanonicalURL,
			LastMod:    t.SubmittedAt,
			ChangeFreq: "monthly",
			Priority:   "0.7",
		})
	}

	urlSet := SitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}

	body, err := xml.MarshalIndent(urlSet, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal sitemap: %w", err)
	}

	content := append([]byte(xml.Header), body...)
	content = append(content, '\n')
	if err := os.WriteFile(outPath, content, 0644); err != nil {
		return fmt.Errorf("write sitemap.xml: %w", err)
	}
	return nil
}

func writeRSSFeed(outPath string, site SiteConfig, tools []Tool) error {
	sorted := make([]Tool, len(tools))
	copy(sorted, tools)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].SubmittedAt != sorted[j].SubmittedAt {
			return sorted[i].SubmittedAt > sorted[j].SubmittedAt
		}
		return strings.ToLower(sorted[i].Name) < strings.ToLower(sorted[j].Name)
	})

	items := make([]RSSItem, 0, len(sorted))
	var latestPubDate string
	for _, t := range sorted {
		pubTime, err := time.Parse("2006-01-02", t.SubmittedAt)
		if err != nil {
			pubTime = time.Now().UTC()
		}
		rfc := pubTime.UTC().Format(time.RFC1123Z)
		if latestPubDate == "" {
			latestPubDate = rfc
		}
		items = append(items, RSSItem{
			Title:       t.Name,
			Link:        t.CanonicalURL,
			GUID:        t.CanonicalURL,
			Description: t.Tagline,
			Category:    t.Category,
			PubDate:     rfc,
		})
	}

	feed := RSSFeed{
		Version: "2.0",
		Channel: RSSChannel{
			Title:         site.Name + " — Latest Developer Tools",
			Link:          site.BaseURL + "/",
			Description:   site.Description,
			Language:      "en-us",
			LastBuildDate: latestPubDate,
			Items:         items,
		},
	}

	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal rss.xml: %w", err)
	}

	content := append([]byte(xml.Header), body...)
	content = append(content, '\n')
	if err := os.WriteFile(outPath, content, 0644); err != nil {
		return fmt.Errorf("write rss.xml: %w", err)
	}
	return nil
}

func writeManifest(outPath string, site SiteConfig) error {
	manifest := map[string]any{
		"name":             site.Name,
		"short_name":       site.Name,
		"description":      site.Description,
		"start_url":        "/",
		"display":          "standalone",
		"background_color": "#0F172A",
		"theme_color":      "#4F46E5",
		"icons": []map[string]any{
			{
				"src":     "/static/favicon.svg",
				"sizes":   "any",
				"type":    "image/svg+xml",
				"purpose": "any maskable",
			},
			{
				"src":     "/static/icon-192.png",
				"sizes":   "192x192",
				"type":    "image/png",
				"purpose": "any",
			},
			{
				"src":     "/static/icon-512.png",
				"sizes":   "512x512",
				"type":    "image/png",
				"purpose": "any maskable",
			},
		},
	}

	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest.webmanifest: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(outPath, raw, 0644); err != nil {
		return fmt.Errorf("write manifest.webmanifest: %w", err)
	}
	return nil
}

func computeFileVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "1"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:10]
}

func prepareOutDir(outDir string) error {
	if err := os.RemoveAll(outDir); err != nil {
		return fmt.Errorf("clean output directory %q: %w", outDir, err)
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("create output directory %q: %w", outDir, err)
	}
	return nil
}

func copyStaticAssets(srcDir, dstDir string) error {
	info, err := os.Stat(srcDir)
	if err != nil {
		return fmt.Errorf("stat static directory %q: %w", srcDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("static path %q is not a directory", srcDir)
	}

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}

const (
	readmeCatalogStart = "<!-- TOOLVANE:CATALOG:START -->"
	readmeCatalogEnd   = "<!-- TOOLVANE:CATALOG:END -->"
)

func updateReadmeCatalog(readmePath string, site SiteConfig, tools []Tool, categories []Category, stacks []Stack) error {
	raw, err := os.ReadFile(readmePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", readmePath, err)
	}
	content := string(raw)
	startIdx := strings.Index(content, readmeCatalogStart)
	endIdx := strings.Index(content, readmeCatalogEnd)
	if startIdx == -1 || endIdx == -1 || endIdx <= startIdx {
		return fmt.Errorf("%s missing valid %s / %s markers", readmePath, readmeCatalogStart, readmeCatalogEnd)
	}

	var b strings.Builder
	b.WriteString(readmeCatalogStart)
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "**%d curated tools** across **%d categories** and **%d curated stacks** — explore interactively at [%s](%s).\n\n",
		len(tools), len(categories), len(stacks), strings.TrimPrefix(strings.TrimPrefix(site.BaseURL, "https://"), "http://"), site.BaseURL)
	fmt.Fprintf(&b, "Quick links: [Open Source](%s/open-source/) · [Free Tools](%s/free/) · [Stacks](%s/stacks/) · [Alternatives](%s/alternatives/) · [Compare](%s/compare/) · [Tags](%s/tags/) · [Changelog](%s/changelog/) · [Submit a Tool](%s/submit/)\n\n",
		site.BaseURL, site.BaseURL, site.BaseURL, site.BaseURL, site.BaseURL, site.BaseURL, site.BaseURL, site.BaseURL)

	b.WriteString("_Click any category below to expand its tools._\n")

	for _, c := range categories {
		fmt.Fprintf(&b, "\n<details>\n<summary><strong>%s</strong> (%d %s) &middot; <a href=\"%s\">Browse on ToolVane</a></summary>\n\n",
			template.HTMLEscapeString(c.Name), c.Count, pluralize(c.Count, "tool", "tools"), template.HTMLEscapeString(c.CanonicalURL))

		sortedTools := make([]Tool, len(c.Tools))
		copy(sortedTools, c.Tools)
		sort.Slice(sortedTools, func(i, j int) bool {
			return strings.ToLower(sortedTools[i].Name) < strings.ToLower(sortedTools[j].Name)
		})

		for _, t := range sortedTools {
			meta := make([]string, 0, 4)
			if t.Pricing != "" {
				meta = append(meta, t.Pricing)
			}
			if t.StarsFormatted != "" {
				meta = append(meta, "★ "+t.StarsFormatted)
			}
			if t.License != "" {
				meta = append(meta, t.License)
			} else if t.OpenSource && t.Pricing != "Open Source" {
				meta = append(meta, "OSS")
			}
			if t.Verified {
				meta = append(meta, "Verified")
			}
			metaText := strings.Join(meta, " · ")
			fmt.Fprintf(&b, "- **[%s](%s)** — %s (%s) · [details](%s)\n",
				strings.Join(strings.Fields(t.Name), " "),
				t.URL,
				strings.Join(strings.Fields(t.Tagline), " "),
				metaText,
				t.CanonicalURL,
			)
		}
		b.WriteString("\n</details>\n")
	}

	b.WriteString("\n")
	updated := content[:startIdx] + b.String() + content[endIdx:]
	if err := os.WriteFile(readmePath, []byte(updated), 0644); err != nil {
		return fmt.Errorf("write %s: %w", readmePath, err)
	}
	return nil
}
