# rustatian.me

Personal website, engineering blog, profile, and downloadable ATS PDF resume for Valery Piashchynski. Built with a Go static site generator and served from a distroless Go container on Google Cloud Run with Google Cloud DNS and DNSSEC.

## Quick Start

### 1. Build and preview locally on `127.0.0.1:4173`

```sh
go run ./cmd/sitegen -serve 127.0.0.1:4173
```

### 2. Build static output and run the production HTTP server

```sh
go run ./cmd/sitegen -out dist
env PORT=8080 SITE_DIR=dist PUBLIC_ORIGIN=http://localhost:8080 go run ./cmd/server
```

Output lands in `dist/`:

- `/` (Writing blog index with color-coded tags)
- `/about/` (profile, production experience, open source, certifications, skills, and contact)
- `/blog/<slug>/` (article pages; `/blog` and `/blog/` redirect to `/` with HTTP `301` via `internal/httpserver`)
- `/resume.pdf` (deterministic pure-Go PDF generated from `internal/profile/profile.go`)
- `/404/` (custom 404 page)
- `/feed.xml` (RSS 2.0 feed)
- `/sitemap.xml` (lists `/`, `/about/`, and each `/blog/<slug>/`)
- `/assets/` (self-hosted `OpenMono` WOFF2 fonts under SIL OFL 1.1 and content-hashed CSS, JS, and SVG)
- Static files copied from `public/` (`robots.txt`, `og_default.png`)

### 3. Run checks

```sh
go vet ./...
go test -race ./...
node --test internal/site/app_test.mjs
terraform -chdir=infra/terraform fmt -check -recursive
```

## Project Structure

```text
cmd/server/          # Cloud Run HTTP server (/live, www redirect, serves dist/ via internal/httpserver)
cmd/sitegen/         # Static site build and local preview CLI
internal/blog/       # Embedded Markdown posts, frontmatter validation, and goldmark/v2 + chroma/v2 renderer
internal/httpserver/ # Stdlib-only static file server, /blog/ 301 redirect, PDF headers, and strict 'self' CSP
internal/profile/    # Single data source for profile copy, timeline, certifications, skills, and socials
internal/resume/     # Pure-Go PDF resume generator (fpdf + embedded OpenMono TTF fonts)
internal/site/       # Embedded HTML templates, self-hosted OpenMono fonts, CSS, JS, site builder
infra/terraform/   # GCP infrastructure (Cloud Run, Cloud DNS with DNSSEC, Artifact Registry, WIF, budget)
public/            # Static root files (robots.txt, og_default.png)
```

## Deploy

`.github/workflows/deploy.yml` runs on every push to `main` and on manual dispatch. It runs `go vet`, `go test -race`, and `app_test.mjs`, builds `dist/` (including `dist/resume.pdf`), authenticates to Google Cloud via Workload Identity Federation, pushes the distroless image to Artifact Registry, updates the `rustatian-site` Cloud Run service by digest, and verifies `/live`.

- Trigger a manual deploy with `gh workflow run deploy.yml --repo rustatian/rustatian.me --ref main`.
- Roll back by deploying a prior image digest on Cloud Run or reverting the commit on `main`.

## Infrastructure

`infra/terraform/` defines the Google Cloud infrastructure in project `rustatian-me` (`europe-west4`) with Terraform remote state stored in `gs://rustatian-me-tfstate`. CI validates formatting and syntax via `.github/workflows/terraform.yml`, while infrastructure changes apply manually:

```sh
terraform -chdir=infra/terraform init
terraform -chdir=infra/terraform plan -out=tfplan
terraform -chdir=infra/terraform apply tfplan
```

## License

See [LICENSE](./LICENSE).
