# unlicensed-thought

Front page and writing for unlicensedthought.com.

- A Go static generator (`cmd/sitegen`, package `site`): `go run ./cmd/sitegen` writes every page to `build/` with `html/template`, markdown through goldmark. No Node toolchain anywhere. One small `site.js` adds the back-to-top button and the topic and order controls on /writing/; every page is complete without it. Page-to-page navigation uses cross-document view transitions in CSS.
- Theme: `piggy:phosphene` compiled from `tokens/phosphene.tokens.json`, a vendored subset of the piggy token set (`go run ./cmd/sitegen tokens --check <upstream file>` proves parity).
- Writing: `src/content/writing/<slug>.md` with `title`, `summary`, `date` (YYYY-MM-DD: the day the thing the post covers was found or first built, from the source repo history), optional `updated`, `tags`, `draft`. Drafts never build.
- Scheduled releases: `publish: YYYY-MM-DD` keeps a finished post out of the build (pages, RSS, sitemap) until that day in America/Denver. Scheduled posts must be at least 7 days apart or the build fails. `open:` lists what a post says is still to fix or measure, shown as "Still open"; `updates:` entries (`date`, `text`, optional `closes:` naming an `open` item word for word) appear on their date and retire the item they close. `go run ./cmd/sitegen schedule` lists what is queued; `go run ./cmd/sitegen --date YYYY-MM-DD` previews a given day.
- `scripts/release-due.sh` runs once a day from a checkout kept for it: it builds trunk's tip, compares `released.txt` with the live copy, and deploys through `deploy-landed.sh` when something came due.
- Logo: the eye mark. `brand/eye.svg` is the square source; `static/logo.svg` (header), `static/favicon.svg`, `brand/og.svg` and `brand/avatar.svg` are built from it, and `bash scripts/brand.sh` renders `apple-touch-icon.png`, `og.png` and the 512 px GitHub avatar.
- `scripts/verify.sh` is the land gate (`go vet`, `go test`, a build). Every build runs the post-build check (`site/check.go`), which fails a build missing canonical/OG tags, shipping a draft, or losing the 1:1 mark. `site/parity_test.go` compares the build with `tests/golden/`, the site as SvelteKit last built it, and fails on any change it does not document.
- Deploy: a Cloudflare Worker with static assets (`wrangler.jsonc`, `src/worker.ts` answers `/health` from `build.txt`), custom domain unlicensedthought.com, shipped by `wk deploy`.

## Deploy

Every land on `hee-haw` runs `scripts/deploy-landed.sh <before> <sha>`. It builds that exact commit, runs `wk deploy` (which checks `/health` `build_commit` and rolls back on a miss), and fails unless `https://unlicensedthought.com/` answers 200 and `/build.txt` names the landed sha. A land that is no longer trunk's tip is not deployed.
