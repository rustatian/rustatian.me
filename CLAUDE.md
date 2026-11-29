# CLAUDE.md

This file provides guidance to coding agents working in this repository.

## Project Overview

Personal landing page, resume, and contacts for `rustatian.me` with a classic Windows 95 desktop UI. A single standard-library Go program generates the static HTML, hashed CSS and JS assets, and `sitemap.xml` into `dist/`. Amazon S3 and CloudFront serve `dist/`. There are zero frontend frameworks and zero npm dependencies.

## Commands

- Build without GitHub data: `go run ./cmd/sitegen -out dist`
- Build with live GitHub data: `GITHUB_TOKEN=$(gh auth token) go run ./cmd/sitegen -fetch-github -out dist`
- Build and preview locally on `0.0.0.0:4173`: `go run ./cmd/sitegen -serve 0.0.0.0:4173` (add `-fetch-github` with `GITHUB_TOKEN` to include GitHub activity)
- Run Go checks: `go vet ./... && go test -race ./...`
- Run CloudFront Function check: `node --test infra/index_function_test.mjs`

## Architecture

- `cmd/sitegen/`: CLI entry point that fetches optional GitHub data, renders `dist/`, and can serve `dist/` locally.
- `internal/profile/`: All page copy, featured systems, career timeline, skills, and social links.
- `internal/ghdata/`: GitHub REST and GraphQL client with strict field projection plus contribution calendar and streak math.
- `internal/site/`: Embedded HTML templates (`templates/`), static CSS/JS/SVG assets (`assets/`), SHA-256 asset hashing, and `sitemap.xml` generation.
- `public/`: Copied verbatim into `dist/` (`robots.txt`, `og_default.png`).
- `infra/template.yaml`: CloudFormation stack `rustatian-me` in `us-east-1` managing Route 53, DNSSEC, ACM, S3, CloudFront, security headers, and GitHub OIDC deploy role.

Load-bearing constraints:

- **`internal/ghdata` must project each GitHub response** (`ProjectUser` and `ProjectContributions`). Requests carry the site's token, so writing raw responses would expose owner-only fields.
- **The inline theme script in `internal/site/site.go` (`InlineThemeScript`) is CSP-allowed by a SHA-256 hash** pinned in `infra/template.yaml`. `TestInlineThemeScriptMatchesCloudFrontCSP` fails if they diverge.
- **CSP forbids inline `style=""` attributes** (`style-src 'self' https://fonts.googleapis.com`). Never add `style="..."` in templates or mutate `element.style` in `app.js`. `TestBuild` checks generated HTML for inline styles.
- **CI never deploys `infra/template.yaml`**. Deploy CloudFormation stack changes manually after reviewing the change set, and never replace `HostedZone`, `DnssecKey`, `KeySigningKey`, or `Dnssec`.
