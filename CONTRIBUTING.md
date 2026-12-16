# Contributing to ToolVane

ToolVane is a Git-based, zero-database tool directory. Every tool lives as its own JSON file inside `data/tools/` so Pull Requests never conflict.

## Editorial Policy & Eligibility

All submissions are screened automatically and reviewed by maintainers against our editorial scope:

### Accepted
- **Directory Categories:** Developer Tools, AI & ML, DevOps, Design, Productivity, Analytics & SEO, Security & Privacy utilities (password managers, local encryption, browser privacy tools), Education, and general Web Utilities.
- **Live Product:** Must have an accessible, working `https://` website or open-source repository (not a waitlist, placeholder, or blog-post anchor).
- **Accurate Metadata:** Honest `pricing` (`Free`, `Freemium`, `Open Source`, `Paid`) and a public `repo_url` whenever `open_source: true`.

### Not Accepted
- **Consumer Crypto & Web3 Apps:** Cryptocurrency wallets, exchanges, token swap/staking/energy rental platforms, or NFT marketplaces *(exceptions only for open-source developer SDKs/CLIs)*.
- **YMYL Finance & Gambling:** Loans, mortgages, bridging finance calculators, forex/binary signals, casinos, sports betting, or medical diagnosis apps.
- **Abuse, Adult & Spam:** NSFW/adult sites, piracy/cracks, engagement-buying or sponsored-post marketplaces, affiliate wrappers, or blog-post anchor links (`/blog/...#...`).

## Option A: No-Code Submission (GitHub Issue Form)

Don't want to edit JSON manually? Open the [Submit a Tool Issue Form](https://github.com/raihaninfo/toolvane/issues/new?template=submit-tool.yml), fill in the fields, and submit. GitHub Actions will automatically validate your submission and open a Pull Request for you.

## Option B: 3-Step PR Submission Guide

### Step 1: Create Your Tool JSON File
Fork this repository and create a new file at `data/tools/<your-slug>.json` (for example, `data/tools/my-awesome-tool.json`).

Use this template:

```json
{
  "name": "My Awesome Tool",
  "slug": "my-awesome-tool",
  "url": "https://example.com",
  "tagline": "One-sentence summary of what your tool does (max 160 chars).",
  "description": "A clear description of the tool, key features, and who it is built for (max 1000 chars).",
  "category": "Developer Tools",
  "pricing": "Free",
  "open_source": true,
  "repo_url": "https://github.com/username/my-awesome-tool",
  "tags": ["cli", "productivity", "utility"],
  "featured": false,
  "submitted_at": "2026-12-03"
}
```

### Step 2: Validate Locally
Make sure Go 1.22+ is installed and run:

```bash
go test ./...
go run ./cmd/build
```

If any field violates the schema, the build prints the exact filename and validation error.

### Step 3: Open a Pull Request
Commit only your new JSON file inside `data/tools/` (do **not** commit the generated `dist/` folder) and open a Pull Request against `main`. GitHub Actions will automatically validate the schema, slug uniqueness, and full static build.

---

## JSON Schema Reference

| Field | Required | Type | Validation Rules |
| :--- | :--- | :--- | :--- |
| `name` | Yes | `string` | 1–80 characters |
| `slug` | Yes | `string` | Lowercase kebab-case (`^[a-z0-9]+(?:-[a-z0-9]+)*$`), must match `<filename>.json` and be unique |
| `url` | Yes | `string` | Valid unique `https://` URL with host (duplicate URLs across tools are rejected) |
| `tagline` | Yes | `string` | 1–160 characters |
| `description` | Yes | `string` | 1–1000 characters |
| `category` | Yes | `string` | Non-empty category name (e.g. `Developer Tools`, `Productivity`, `Design`) |
| `pricing` | Yes | `string` | One of `"Free"`, `"Freemium"`, `"Open Source"`, `"Paid"` |
| `open_source` | No | `boolean` | `true` or `false` (defaults to `false`) |
| `repo_url` | No | `string` | Repository URL (empty string `""` allowed, or valid `https://` URL) |
| `tags` | Yes | `string[]` | 1–6 unique non-empty tags, each max 30 characters |
| `alternatives_to` | No | `string[]` | Optional list of up to 6 commercial/popular tools this replaces (builds `/alternatives/<slug>/` SEO pages) |
| `featured` | No | `boolean` | Maintainer-curated; leave `false` in new submissions |
| `verified` | No | `boolean` | Automatically populated when your site or README links back to ToolVane |
| `logo` | No | `string` | Valid `https://` image URL if provided |
| `submitted_at` | Yes | `string` | Valid `YYYY-MM-DD` date |

Unknown JSON fields are rejected automatically during validation.
