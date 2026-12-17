---
name: landing-seo-geo
description: Makes a landing page or small product site (static Next.js, Cloudflare) rank on Google/Bing AND get cited by ChatGPT, Gemini, Perplexity, Copilot and AI Overviews (GEO). Ships the `seo-geo` CLI for Search Console and Bing Webmaster data and actions over their official APIs (queries per page, index state per URL, sitemap/URL submission, IndexNow, PageSpeed); reach for it before any Search Console or Bing MCP or API. Covers audit, metadata/JSON-LD/robots/sitemap/llms.txt, answer-first content pages, a source rule with a link on every claim, publishing, indexing and a measurement panel. Use it EVERY time Diego mentions SEO, GEO, "aparecer no Google", "aparecer no ChatGPT/Gemini", "indexação", "sitemap", "Search Console", "Bing", "IndexNow", search queries or clicks, schema/"JSON-LD", "llms.txt", a "página X vs Y", a "página por marketplace/segmento", or wants "anyone who searches for X to find the brand", even without saying "SEO". Replies match the user's language.
---

# landing-seo-geo

This skill was born from a real round (Rednev, 26 Aug 2026) in which two specialist agents (SEO and
GEO) audited a landing page, applied the technical layer, generated three content pages, and the
page was published and indexed the same day. What is here is what **worked**, what **was a myth**
and the order that avoids rework. Each reference says where the lesson was learned.

## The `seo-geo` CLI (v0.3.0)

The skill acts instead of asking the human to click, over each engine's official API and the user's
own credentials. Every command prints TSV with a header line, or JSON with `--json`; `--site URL`
overrides the configured site. Credentials live in `~/.config/seo-geo/credentials` (mode 0600), and
each of `SEO_GEO_SITE`, `BING_WEBMASTER_API_KEY`, `INDEXNOW_KEY`, `GOOGLE_APPLICATION_CREDENTIALS` and
`PAGESPEED_API_KEY` in the environment overrides the file. On failure the engine's own message is
printed as it came.

| Operation | Where today |
|---|---|
| Store credentials | ✅ `seo-geo setup [--site URL] [--bing-key K\|-] [--indexnow-key K\|-] [--google-credentials PATH] [--pagespeed-key K\|-]` (`-` reads the key from stdin, a left-out setting comes from its env var; generates the IndexNow key when none is stored) |
| Check credentials | ✅ `seo-geo setup --check` (one read call per engine, and the IndexNow key file fetched from the site; never prints a secret); `seo-geo setup --print-config-path` |
| Ask engines to crawl URLs | ✅ `seo-geo index submit <url>...` (Bing URL Submission within the day's quota, plus IndexNow) |
| Index state per URL on Google | ✅ `seo-geo index status <url>...` (URL Inspection; names the URLs that still need the manual "Request indexing" click) |
| Search queries | ✅ `seo-geo queries [--engine google\|bing\|all] [--days N] [--page URL] [--contains TEXT] [--min-words N] [--sort clicks\|impressions] [--limit N]` (defaults: all, 28 days, by clicks, 50 rows; Google's window ends 3 days ago, Bing counts whole weeks). `--min-words 8` isolates prompt-like questions; `--sort impressions` surfaces queries shown often and clicked little |
| Submit a sitemap | ✅ `seo-geo sitemap submit <sitemap-url> [--engine google\|bing\|all]` |
| Sites each credential sees | ✅ `seo-geo sites [--engine google\|bing\|all]` |
| Page speed | ✅ `seo-geo speed <url> [--strategy mobile\|desktop] [--details]` (Lighthouse scores, field Core Web Vitals, top opportunities, and every failing performance, SEO, accessibility and best-practices audit; `--details` names up to 5 offending elements or resources per audit) |
| Self-update | ✅ `seo-geo update [--check]` (`--check` exits 10 when a newer release exists) |
| Request indexing on Google | ❌ no API for ordinary pages: Google's Indexing API is only for job postings and livestreams. `index status` lists the URLs for the manual click in Search Console |

**What the human provides, once:** the site URL as registered in the engines; a Bing Webmaster API key
(Settings → API Access); a Google service account whose e-mail is added as a user of the Search
Console property, and the path to its JSON key; optionally a PageSpeed Insights API key. IndexNow
needs the key file `setup` prints served at the site root (`https://<site>/<key>.txt`) before
`setup --check` passes. Commands and their output: `references/seo-geo-cli.md`.

## What the skill knows that changes the decision

- **Classic SEO is a prerequisite, not the whole game.** Each assistant searches its own index:
  Google (AI Overviews, AI Mode, Gemini), Bing and `OAI-SearchBot` (ChatGPT, Copilot), Perplexity's
  own, Brave (Claude). Be in every one of them. Per-surface table in `references/geo.md`.
- **Most answers never search.** Only 14.4% of free ChatGPT responses ran a search (Ahrefs, Oct
  2026); the rest come from training, so a brand that wants to be known never blocks training bots.
- **Two kinds of question, two sources.** Factual questions about the brand (price, features,
  "what is X") are cited from the official site: 63.4% of ChatGPT's factual citations (Ahrefs, Oct
  2026), so each needs a URL that answers it in text. Category and recommendation answers come from
  third parties: brand mentions correlate ~0.66–0.71 with AI visibility, YouTube ~0.74, Domain
  Rating ~0.3 (Ahrefs, Dec 2025); earned media is ~84% of cited sources (Muck Rack, May 2026). A
  niche brand starts near 11% visibility versus 73% for a global one (arXiv 2606.20065, vendor
  author, Jun 2026). Plan in `references/geo-new-brand.md`.
- **The same prompt gives a different answer each run** (the same brand list repeats in <1% of
  runs, SparkToro, Jan 2026). Measure the share of runs the brand appears in over many runs, never
  its position: `references/measurement.md`.
- **A citable passage** is 1 to 3 sentences that answer the question on their own, with the entity
  named ("Rednev is..."). A page that only says "it"/"the AI" produces no extractable snippet. It is the most common mistake.
- **Myths that cost time:** `llms.txt`, Markdown for agents, MCP servers and schema "for AI" have no
  measured citation effect; Google says it needs no AI files or markup, and the readers of
  `llms.txt` are coding agents and audit tools (97% of files never read, Ahrefs, Jun 2026). The FAQ
  rich result stopped showing on 7 May 2026. Schema disambiguates entity and price; it does not rank.
  Publish `llms.txt` and JSON-LD only because they cost zero.
- **Scale is a spam risk.** Since 15 May 2026 Google's spam policy covers manipulating AI responses,
  and pages made for query variations are *scaled content abuse*. A page earns its place with a fact
  no other page holds. Rules in `references/content-pages.md` § "Scale".
- **One URL ranks for one topic.** The home covers the brand; "AI for X" needs a page whose
  title, h1 and first paragraph are about X. A page promising an integration that does not exist
  ("AI for Shopee" with Shopee under construction) does not rank and breaks the communication rule.
- **An indexed site can still get "I don't know" from an assistant, and the markup is not the
  cause.** The answer usually came from training, not search, and the Gemini app searches only
  when the model judges it helps; a fresh brand name that reads like a surname rarely triggers it. A
  re-registered domain keeps its *old* identity in the index for weeks (Google: "it takes time for
  the old state to be shaken off", nothing manual fixes it). Zero third-party mentions means
  nothing to corroborate. Diagnose in that order before touching schema. Details and the
  checks in `references/geo-new-brand.md` § "Indexed but unknown".
- **Check the domain's previous life BEFORE launching on it** (RDAP registration date, Wayback,
  `site:` searches for old paths). Learned the hard way on a new brand: two weeks after launch Google was
  already clean, but the Bing-side index (ChatGPT, Copilot) still served the previous owner's
  affiliate site for the brand query. Check each index, not one search tool. Procedure in
  `references/publish-and-index.md` § "Domain pre-flight".
- **Every claim about a platform, competitor or market has a link and a read date.** Without a
  link, it leaves the page. The rule was imposed by Diego and caught a false sentence ("no hub
  publishes its sync interval") before going live. Details in `references/sources-and-competitors.md`.

## Process (in order; skipping a step is what creates rework)

### 0. Domain pre-flight (5 min, before anything else)

`references/publish-and-index.md` § "Domain pre-flight". A domain with a previous life carries it
into the index; knowing that on day 1 changes what "indexing time has passed" means.

### 1. Audit before touching anything

Run the static build and read the generated HTML, not the source code: it is what the crawler sees.

```bash
pnpm build && grep -o '<title>[^<]*' out/index.html
grep -o '<h[12][^>]*>[^<]*' out/index.html          # single h1? do h2s carry the search term?
grep -o 'application/ld+json' out/index.html | wc -l
grep -o 'name="description" content="[^"]*' out/index.html
ls out/robots.txt out/sitemap.xml out/llms.txt 2>&1
```

Score 0 to 100 with the checklist in `references/technical-checklist.md` and the GEO one in
`references/geo.md`, and write the diagnosis before applying. Two agents in parallel (SEO and
GEO) work well **if the file territories are disjoint**; the split that produced no conflicts is
in `references/technical-checklist.md` § "Two agents".

### 1b. Demand and intent before any page, title or new term

Read `references/demand-and-intent.md` before proposing a page, renaming a title or targeting a term:
the site's own numbers first, as a fixed routine over `seo-geo queries` (shown often and clicked
little, prompt-like questions of 8+ words, which page gets each query), then relative demand, intent from the autocomplete, who
owns the results, and absolute volume from the owner's account. A word chosen without this is a guess
at the audience, and the commonest miss is a query typed by someone else (a buyer, an affiliate).

### 2. Apply the technical layer (it is the cheap part; do it all at once)

Title ≤60 with the term at the start, description ≤155, canonical, OG/Twitter, robots meta,
`robots.ts`/`sitemap.ts`/`manifest.ts` with `force-static`, JSON-LD `@graph` (Organization,
WebSite, SoftwareApplication with `offers` read from the pricing file; `aggregateRating` only when measured),
FAQPage generated from the same file as the visible FAQ, `llms.txt` with facts from the docs. Search
strings live in a data file (`data/seo.ts`), never in a component. Next.js export gotchas
(dynamic route in dev, `trailingSlash`, escaping `<` in JSON-LD) in `references/technical-checklist.md`.

### 3. Visible copy: propose, do not apply

Title, h1, h2 and FAQ are brand text and go through the product's communication rule. The agent
delivers **current → suggested → search term/question it answers**; the owner decides. What
usually passes: the entity named once per section, FAQ "What is X?", "Is X a hub/ERP/...?",
"Does X work on Y?". What usually gets blocked: promising an unmeasured result, focusing the brand on a
single segment/marketplace when the strategy is more than one.

### 4. Content pages (one per topic)

The pattern that scales: **page = data file + shared template + registry**; dynamic route,
metadata, JSON-LD per type, sitemap, footer and "read also" all derive from the registry. First
three pages, in this order: `/ia-para-<segmento>` (where the search volume is),
`/o-que-e-a-<marca>` (entity, for "what is X"), `/<marca>-vs-<categoria>` (comparison, the
most-cited format). "Alternative to X" and "best X" questions are won by multi-brand lists, never by
one-to-one "X vs us" pages: shape in `references/geo-new-brand.md` § "Pages that win category
questions". Each new page needs a fact no other page holds, or it is scaled content.
Structure, answer-first lead, honest comparison table and the scale rules in
`references/content-pages.md`.

### 5. Sources: link everything, before going live

Set aside a session/agent just to re-read every claim **at the source** (curl with a browser UA on
pages that block bots), update the research docs with URL + date + literal excerpt and return a
table claim → where it appears → URL → status. Only then does the landing page get the links.
Mechanism in code: URLs in a single `data/sources.ts`, optional `sources` field on any
block/FAQ, `SourceLink` component with `rel="noopener noreferrer"`. Details and the rule for naming
a competitor in `references/sources-and-competitors.md`.

### 6. Publish and index (30 min, and it is what makes everything exist)

Deploy → confirm live (`curl` on title, JSON-LD, robots, sitemap, llms.txt, 404) → Search
Console (domain property, TXT in DNS, submit sitemap) → Bing Webmaster **importing from
Search Console** (one click; the Bing index feeds Copilot and DuckDuckGo, and is the provider reported
behind ChatGPT) → Cloudflare **Caching →
Configuration → Crawler Hints: On** (that is IndexNow, notifies Bing/Yandex on every deploy). Step by
step, what is confusing in the Bing UI and what to check under "Content Signals" in
`references/publish-and-index.md`. With `seo-geo` configured, the sitemap submission, the crawl
request and the index check go through the CLI (`sitemap submit`, `index submit`, `index status`).

### 7. Measure and follow the mentions plan

On launch day: a required "how did you hear about us?" field on signup naming each assistant (the
only attribution that sees an AI answer read without a click), Search Console's Generative AI report,
Bing Webmaster "AI Performance", analytics referrals and CDN logs by user-agent. Monthly: a panel
of ~20 fixed prompts × 3–5 runs × each engine (a few dollars over the APIs with web search on), counting the share of runs the brand appears in and
every domain cited, with the confidence math. A new brand's baseline is zero; the cited domains say
which third parties the mentions plan targets. Method in `references/measurement.md`, plan in
`references/geo-new-brand.md` § "Mentions plan".

## Rules that apply to every agent dispatched by this skill

- The git index belongs to the repo owner: no `git add`/`commit`/`reset`. Comments state the why, not the
  behavior. Tests do not shape production. Copy these rules into the subagent prompt.
- Content cannot depend on JS (AI crawlers do not execute it); verify in `out/`.
- No visible string in a component; no new design token (font, color, size) for a new
  page: reusing the site's tokens is what keeps "change in one place, changes everywhere".
- No number without a source goes live; `aggregateRating`, "X% increase", "leader", "best" stay out
  until a published measurement exists.
- Final report always with: diagnosis before (score), what was applied file by file, copy proposals
  not applied, claims to check against the source doc, external pending items by
  priority, typecheck/build/screenshot results.

## References

| File | When to read |
|---|---|
| `references/technical-checklist.md` | Audit and application on static Next.js: limits, JSON-LD, export gotchas, split between two agents |
| `references/geo.md` | How each assistant retrieves, which page types each engine cites, what moves citation ranked by evidence, myths, AI user-agents, citable passage, page checklist, agent-facing distribution, Claude connector directory listing |
| `references/geo-new-brand.md` | Why an indexed brand still gets "I don't know", the per-index checks, one entity sentence everywhere, the page shape that wins category questions, the mentions plan with evidence per channel |
| `references/measurement.md` | Signup attribution question, Search Console / Bing AI reports, analytics, the N prompts × M runs panel with its confidence math and how to run it over the APIs, paid tools |
| `references/demand-and-intent.md` | Before choosing a page, a title or a term: Search Console first, Trends for relative demand, autocomplete for intent, who owns the results, Keyword Planner for volume, and how to brief the researcher |
| `references/content-pages.md` | Architecture page = data + template, answer-first lead, honest comparison, what keeps many pages out of spam, brand 404 |
| `references/sources-and-competitors.md` | The "no link, no go-live" rule, how to re-read sources that block bots, what CONAR allows when naming a competitor |
| `references/seo-geo-cli.md` | Every `seo-geo` command with a sample of its output, and what each engine needs before it answers |
| `references/publish-and-index.md` | Cloudflare deploy, Search Console, Bing Webmaster (import, sitemaps, IndexNow, AI Performance, Site Scan), Crawler Hints |
| `references/claude-seo-distilled.md` | Checklists and methodologies reused from the claude-seo plugin (audit, SERP backwards, drift, competitor pages) |
