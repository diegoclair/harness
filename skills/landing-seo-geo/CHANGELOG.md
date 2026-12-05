# Changelog — landing-seo-geo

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
