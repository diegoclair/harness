# Changelog — landing-seo-geo

## seo-v0.3.0 — `queries --min-words` and `--sort impressions`

- `queries --min-words N` keeps queries of at least N words. Google filters it on its side with an
  `includingRegex` filter, so the row limit counts only long queries; Bing filters what it returned.
  `--min-words 8` isolates the prompt-like questions people also put to assistants.
- `queries --sort impressions` ranks by impressions before the limit, to surface queries shown often
  and clicked little; the engines are then read without a row limit, since they rank by clicks.
- `demand-and-intent.md`: reading the site's own numbers is now a fixed routine over the CLI (shown
  often and clicked little, prompt-like questions, which page gets each query, terms for a title).

## seo-v0.2.2 — lessons from a measured GEO round

The `seo-geo` binary is unchanged; the release ships the updated SKILL.md and references, since a
CLI skill installs its Markdown from its own release.

- `measurement.md`: running the prompt panel over the assistants' APIs with web search on (engines,
  cost of a 180-answer round, what to record per answer, its limits), and chat-like Search Console
  queries at position 1–3 as a free AI Mode signal.
- `geo.md`: the page type each engine cites, and why Brave's index decides Claude; measured
  negatives for `llms.txt`, Markdown mirrors, sitewide schema and paid list placement; the Claude
  connector directory listing (fields, which listings get an indexable page, verification by usage).
- `geo-new-brand.md`: one entity sentence everywhere with changing lists kept to one line; the page
  shape that wins "best X" and "alternative to X"; the mentions plan ranked by measured effect, with
  the Gumlet and Seer cases.
- `SKILL.md` and `content-pages.md`: "alternative to X" goes to a multi-brand list, never a
  one-to-one comparison.

## seo-v0.2.1 — `queries --engine bing --page` works

`queries --engine bing --page URL` failed with Bing's `ERROR!!! InvalidUrl`: the page went out as the
quoted, slash-escaped literal shown in Bing's JSON sample. Bing's `GetPageQueryStats` takes the plain
URL, as its XML sample shows, and that is what is sent now.

## seo-v0.2.0 — `speed` lists every failing audit

- `speed` now lists, after the scores and field data, every audit of the four Lighthouse categories
  scored below 0.9 (`audit` rows: id, display value, title, category), by category then worst score
  first. Byte savings, failing accessibility, SEO and best-practices audits, and insights that fail
  without a millisecond saving now show up.
- `speed --details` adds up to five `offender` rows under each failing audit: the resource URL with
  its saving, or the element's selector with Lighthouse's explanation.
- The `speed` output gains a `category` column at the end; the existing columns keep their place.
- A setting quoted in the credentials file or the environment (`KEY="value"`, `KEY='value'`) loses
  one matching pair of quotes, as in a `.env` file, instead of reaching the engine as an invalid key.

## seo-v0.1.0 — the `seo-geo` CLI

The skill now ships a binary, `seo-geo`, so it acts on the search engines instead of asking the human
to click. Official APIs only, with the user's own credentials:

- `setup` stores the site and the keys in `~/.config/seo-geo/credentials` (mode 0600) and generates
  the IndexNow key; `setup --check` probes each engine with one read call and fetches the IndexNow key
  file from the site.
- `index submit` asks Bing (URL Submission API, never past the day's quota) and every IndexNow engine
  to crawl the given URLs.
- `index status` reads Google's URL Inspection and names the URLs that still need the manual
  "Request indexing" click, since Google offers no API for that on ordinary pages.
- `queries`, `sitemap submit` and `sites` take `--engine google|bing|all`.
- `speed` reads PageSpeed Insights: Lighthouse scores, field Core Web Vitals and the top opportunities.
- `update` installs the latest `seo-v*` release.

Output is TSV with a header line, or JSON with `--json`. An engine's error message is printed as it
came.
