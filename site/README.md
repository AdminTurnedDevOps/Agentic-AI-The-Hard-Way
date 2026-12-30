# Agentic Field Guide (website)

The website at [agenticfieldguide.ai](https://agenticfieldguide.ai) is built from this repo's markdown. The repo's `README.md` drives the navigation: add a lab there and it appears on the site. Nothing is written twice.

## Prerequisites

| Tool | Version |
|---|---|
| Node.js | >= 22.12 |
| npm | >= 10 |
| Terraform | >= 1.12 (infra only) |
| Azure CLI | 2.86+ logged in with `az login` (infra only) |
| GitHub CLI | `gh` logged in (deploy token only) |

## Quickstart

```bash
cd site
make install      # npm ci
make dev          # http://localhost:4321 (search works only after a build)
make test         # unit tests
make test-e2e     # build + Playwright
```

Run every command from `site/`. The build reads the repo root at `..`.

## How content maps to pages

- `path/to/lab.md` → `/path/to/lab/`. A folder linked with a GitHub `tree/main/...` URL → `/path/to/folder/`, showing its markdown and code files.
- The README from `## Labs` to the end, read top to bottom:
  - A `##` with `###` headings under it is a **track**: a card on the home page and a page at `/tracks/<slug>/`. Its first paragraph is the card's description.
  - Each `###` is a **scenario**: a box of labs on its track's page. A `###` with no `##` track above it fails the build.
  - A `##` with its own list and no `###` is a section (for example, AI Workstation Setup). A `##` can't have both.
  - List items are labs; nested items are sub-labs.
  - `[x]()` means coming soon.
- Links to `github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/(blob|tree)/main/...` become site links. A link to a missing file fails the build.
- Pages not linked from the README are built but left out of the navigation; the build lists them as warnings.

### Architecture Patterns

Under `## Architecture Patterns` in the root README, each top-level link opens a category index. Nest a design question as plain text and individual pattern links beneath it. Use the same GitHub file URL format as the labs. The home page lists categories in README order. The sidebar includes their articles, with separate previous and next sequences for categories and articles.

Follow the [pattern template](../architecture-patterns/template.md). Store each article under `architecture-patterns/<category>/`, with its SVGs in the sibling `images/` directory so image-only edits trigger the existing workflow. Link the article from the category index too.

In the article, use inline links to existing labs, for example `[Recover an Actor](../../isolated-agent-substrate/recover-worker-loss.md)`. For folder labs, use the GitHub tree URL from the README. The site generates return links from article references. Only scenarios under Hands-On Labs contribute to track counts.

The README section `## Pattern Resources` supplies the template and [field tests](../architecture-patterns/field-tests.md). Keep submitted results separate from proposed checks. The two local experiment programs run independently of the site build.

## Deploy

1. `make infra-plan`, review the plan, then `make infra-apply`. This creates the resource group, the Static Web App (Free), the Azure DNS zone, and the apex domain records.
2. `make deploy-token` stores the deploy token as the GitHub secret `AZURE_STATIC_WEB_APPS_API_TOKEN`.
3. Push to `main`. The `site` workflow builds, tests, and deploys. Same-repo PRs get preview URLs.
4. One-time: in Squarespace Domains, go to **DNS → Domain Nameservers → Use Custom Nameservers**. Enter the four values from `terraform -chdir=infra output name_servers`. This turns off Squarespace DNSSEC. Propagation takes up to 48 hours, and apex validation up to 72.

Both `agenticfieldguide.ai` and `www.agenticfieldguide.ai` are configured. The Free plan allows 2 custom domains and 3 preview (staging) environments per app. Close or merge stale PRs if previews stop deploying.

Check progress:

```bash
dig NS agenticfieldguide.ai +short
az staticwebapp hostname show -n agentic-field-guide -g agenticfieldguide --hostname agenticfieldguide.ai --query status
az staticwebapp hostname show -n agentic-field-guide -g agenticfieldguide --hostname www.agenticfieldguide.ai --query status
curl -sI https://agenticfieldguide.ai | grep -i content-security-policy
```

If validation stays pending after DNS has moved to Azure, set `txt_record_name = "_dnsauth"` (for example `TF_VAR_txt_record_name=_dnsauth`), then re-run plan and apply.

## Teardown

```bash
make infra-destroy   # deletes the Static Web App, DNS zone and resource group
```

Point the domain's nameservers back to Squarespace first, or the domain stops resolving.

## Project structure

```text
site/
  src/lib/        README parser, routes, variables, repo access
  src/plugins/    remark plugins (links, code variables, H1 demotion)
  src/pages/      home (patterns, labs and setup), tracks/[track] (its scenarios), [...slug] (categories, labs and folders), 404
  src/scripts/    client scripts (copy, fill-in, search, theme, arrow)
  scripts/        post-build: CSP config, link check
  tests/          unit (vitest) and e2e (Playwright)
  infra/          Terraform for Azure
```
