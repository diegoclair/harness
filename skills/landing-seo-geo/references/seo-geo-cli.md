# seo-geo CLI

The `seo-geo` binary acts on search engines through their official APIs with the user's own
credentials. Every command prints TSV with a header line, or a JSON array with `--json`; `--site URL`
overrides the configured site. `queries`, `sitemap submit` and `sites` take `--engine google|bing|all`
(default `all`): under `all` an engine without credentials is skipped with a note on stderr, and one
engine failing does not stop the other. Exit codes: 0 done, 1 an engine or API failed, 2 the command
line was wrong, 10 `update --check` found a newer release.

| Command | Engines |
|---|---|
| `setup [--site URL] [--bing-key K\|-] [--indexnow-key K\|-] [--google-credentials PATH] [--pagespeed-key K\|-]` | — |
| `setup --check`, `setup --print-config-path` | every configured engine |
| `index submit <url>...` | Bing URL Submission + IndexNow |
| `index status <url>...` | Google URL Inspection |
| `queries [--engine E] [--days N] [--page URL] [--contains TEXT] [--min-words N] [--sort clicks\|impressions] [--limit N]` | Google, Bing |
| `sitemap submit <sitemap-url> [--engine E]` | Google, Bing |
| `sites [--engine E]` | Google, Bing |
| `speed <url> [--strategy mobile\|desktop] [--details]` | PageSpeed Insights |
| `update [--check]` | GitHub releases |

## setup

```bash
seo-geo setup --site https://example.com/ --google-credentials ~/keys/search-console.json
printf '%s\n' "$BING_KEY" | seo-geo setup --bing-key -
```

```
Saved /home/me/.config/seo-geo/credentials (mode 0600).
  SEO_GEO_SITE                     set
  BING_WEBMASTER_API_KEY           set
  INDEXNOW_KEY                     set
  GOOGLE_APPLICATION_CREDENTIALS   set
  PAGESPEED_API_KEY                not set

Generated a new IndexNow key.

IndexNow proves you own the site by fetching a key file. Serve a UTF-8 text file at
  https://example.com/80c9937049a02580029e3ceb68854e78.txt
whose only content is the key:
  80c9937049a02580029e3ceb68854e78
```

- Values merge into what is stored; a run with one flag keeps the others.
- A key can arrive without touching the shell history: `-` reads it from stdin (one line per `-`,
  in the order site, Bing, IndexNow, Google, PageSpeed), and a setting left out is taken from its
  environment variable when that is set.
- At run time each of `SEO_GEO_SITE`, `BING_WEBMASTER_API_KEY`, `INDEXNOW_KEY`,
  `GOOGLE_APPLICATION_CREDENTIALS` and `PAGESPEED_API_KEY` overrides the file. A malformed line in the
  file is an error naming its line number. A value may be wrapped in one pair of matching quotes, as
  in a `.env` file, in the file and in the environment alike.
- The IndexNow key is public by design (engines fetch it from the site); no other key is ever printed.

```bash
seo-geo setup --check
```

```
engine	state	detail
site	ok	https://example.com/
bing	ok	3 sites visible; https://example.com/ is registered as https://example.com/
google	ok	2 Search Console properties visible; https://example.com/ is read through sc-domain:example.com
indexnow	ok	key file served at https://example.com/80c9…4e78.txt
pagespeed	not configured	optional; without PAGESPEED_API_KEY `speed` uses a shared quota that often refuses
```

Exit 0 needs a site, at least one engine `ok` and none `failed`; each failure is repeated on stderr.

## Bing: what the human provides

Bing Webmaster Tools → Settings → API Access → generate the API key (one per user, valid for every
verified site of the account) and `seo-geo setup --bing-key -`. Bing names each site with its own
spelling (`https://example.com/`); every Bing call first lists the account's sites and uses the
registered spelling, ignoring a trailing slash and the case of scheme and host. A site missing from
the account, or not verified, is an error that lists what is registered.

## index submit

```bash
seo-geo index submit https://example.com/new/ https://example.com/pricing/
```

```
engine	result	urls	detail
bing	submitted	2
indexnow	submitted	2	example.com
```

- **Bing** (`SubmitUrlBatch`): the day's remaining quota is read first; a batch larger than it is
  refused whole (`2 URLs exceed the 1 left in today's Bing quota …; nothing sent`), never sent in
  part. At most 500 URLs per call.
- **IndexNow** sends one request per host and reaches every engine that takes part in the protocol.
  `pending key validation` (HTTP 202) means the URLs were taken and the key file is
  not checked yet. A 403 means the key file is missing or does not hold the key.
- A row is `not configured` when that engine has no key; the exit is 1 when any configured engine failed.

## What it will not do

- **It never requests indexing through an API.** Google's Indexing API only accepts pages with
  `JobPosting` or a livestream `BroadcastEvent`
  ([Google](https://developers.google.com/search/apis/indexing-api/v3/quickstart)). For an ordinary
  page the only way is the
  **Request indexing** button in Search Console's URL Inspection. `index status` says which URLs
  need that click and prints the link that opens each one.
- **It returns Google's own error message verbatim**, quota refusals included.

## Google: what the human provides

1. **Service account.** In Google Cloud console, pick or create a project, enable the
   **Google Search Console API**, then IAM & Admin → Service accounts → Create. On the new account,
   Keys → Add key → JSON, and keep the file outside any repository.
2. **Give it the property.** Search Console → the property → Settings → Users and permissions →
   Add user → the service account's e-mail (`…@….iam.gserviceaccount.com`). **Full** permission is
   needed for `sitemap submit`; **Restricted** is enough for `index status`, `queries` and `sites`
   ([permissions table](https://support.google.com/webmasters/answer/2451999), read 5 Dec 2026).
3. **Point the CLI at it:** `seo-geo setup --google-credentials /path/to/key.json`
   (or `GOOGLE_APPLICATION_CREDENTIALS`).
4. **PageSpeed API key (optional, recommended).** Same Cloud project → enable the
   **PageSpeed Insights API** → Credentials → Create API key, restricted to that API →
   `seo-geo setup --pagespeed-key KEY` (or `PAGESPEED_API_KEY`). Without a key, PageSpeed answers
   from one quota shared by every keyless caller; on 5 Dec 2026 a keyless call was refused with
   `Quota exceeded for quota metric 'Queries' and limit 'Queries per day'`.
5. `seo-geo setup --check` lists the properties the service account sees and the one the site is
   read through. The PageSpeed line only says whether a key is set: every PageSpeed call runs a full
   Lighthouse audit, so the check does not spend one.

**Which property.** `--site` can be a URL or a property name as Search Console writes it
(`sc-domain:example.com`, `https://example.com/`). For a URL, the CLI asks Search Console which
properties the account reads and uses, in order: the property named exactly, a **domain property**
covering the host (it holds every protocol and subdomain), the longest URL-prefix property that
contains the URL. None found is an error that lists what the account can read.

## index status

```bash
seo-geo index status https://example.com/ https://example.com/new/ https://example.com/draft/
```

```
url	next_step	verdict	coverage	last_crawl	google_canonical
https://example.com/	indexed	PASS	Submitted and indexed	2026-12-01T10:00:00Z	https://example.com/
https://example.com/new/	request-indexing	NEUTRAL	URL is unknown to Google
https://example.com/draft/	fix-page	FAIL	Excluded by 'noindex' tag
# request indexing by hand: open https://search.google.com/search-console/inspect?… and click "Request indexing" (https://example.com/new/)
# fix before requesting indexing: https://example.com/draft/ (Excluded by 'noindex' tag)
```

The `#` lines go to stderr. `next_step`:

| Value | When | What to do |
|---|---|---|
| `indexed` | verdict `PASS` | nothing |
| `request-indexing` | not indexed and nothing blocks it (unknown, discovered or crawled but not indexed) | open the printed link, click **Request indexing** |
| `fix-page` | robots.txt disallows it, a `noindex` tag or header, or the fetch failed (404, soft 404, server error, redirect error) | fix the page; a request changes nothing until then |

A URL Google picked another canonical for shows that canonical in `google_canonical`; compare it
before requesting. One URL failing (outside the property, quota) does not stop the others; its error
is printed and the exit code is 1. Quota: 2,000 inspections per day and 600 per minute per property
([Google](https://developers.google.com/webmaster-tools/limits), read 5 Dec 2026).

## queries (Google engine)

```bash
seo-geo queries --engine google --days 28 --contains price --limit 20
```

```
engine	query	clicks	impressions	ctr	position
google	price tracker	5	40	0.1250	4.2
google	price comparison tool	2	90	0.0222	11.3
```

Reads Search Analytics with the `query` dimension over `--days` days ending three days ago:
Search Console publishes each day late, and the newest days come partial. `--page URL` keeps only
queries that led to that exact page.

## queries (Bing engine)

```bash
seo-geo queries --engine bing --days 28 --limit 20
```

```
engine	query	clicks	impressions	ctr	position
bing	price tracker	3	41	0.0732	5.4
```

Bing reports one row per query per week (`GetQueryStats`, or `GetPageQueryStats` with `--page`); a
week that overlaps the window counts whole, and position is the impression-weighted mean of Bing's
average positions. Data refreshes weekly, so a window under seven days often comes back empty. For
every engine, `--contains` (case-insensitive) and `--limit` (by clicks, then impressions) apply to
what the engine returned. `--min-words N` keeps queries of at least N words; Google filters it on
its side with an `includingRegex` filter, so its row limit counts only those. `--sort impressions`
ranks before the limit by impressions instead of clicks, and then the engines are read without a row
limit, since they rank by clicks. The routine that uses both is in `demand-and-intent.md`.

```bash
seo-geo queries --days 90 --min-words 8 --sort impressions --limit 30
```

## sitemap submit (Google engine)

```bash
seo-geo sitemap submit https://example.com/sitemap.xml --engine google
```

```
engine	sitemap	result
google	https://example.com/sitemap.xml	submitted
```

Needs **Full** permission on the property; it is the only Google call that asks for the write scope.
On Bing the call is `SubmitFeed`, which also takes RSS, Atom and text sitemaps.

## sites (Google engine)

```
engine	site	access
google	sc-domain:example.com	siteOwner
google	https://shop.example.org/	siteFullUser
```

`access` is Search Console's permission level; `siteUnverifiedUser` means the account cannot read
that property. On Bing, `access` is `verified` or `unverified`.

## speed

```bash
seo-geo speed https://example.com/ --strategy mobile
```

```
kind	name	value	detail	category
score	performance	95		performance
score	seo	100		seo
score	accessibility	93		accessibility
score	best-practices	100		best-practices
field	LCP	2300ms	FAST, url data
field	INP	180ms	FAST, url data
field	CLS	0.05	FAST, url data
opportunity	Render-blocking requests	500ms	Est savings of 480 ms
audit	forced-reflow-insight		Forced reflow	performance
audit	render-blocking-insight	Est savings of 480 ms	Render-blocking requests	performance
audit	image-delivery-insight	Est savings of 529 KiB	Improve image delivery	performance
audit	speed-index	5.5 s	Speed Index	performance
audit	aria-prohibited-attr		Elements use prohibited ARIA attributes	accessibility
audit	color-contrast		Background and foreground colors do not have a sufficient contrast ratio.	accessibility
```

- `score` rows are Lighthouse lab scores, 0 to 100 (`n/a` when Lighthouse could not compute one).
- `field` rows are the 75th percentile of real Chrome users (Chrome UX Report) for the three Core
  Web Vitals, as PageSpeed embeds them; `origin data` means the URL had too little traffic and the
  whole origin is shown. `field none` means Chrome has too little traffic for both.
- `opportunity` rows are up to five failing performance audits with the largest estimated saving in
  milliseconds; an audit that only saves bytes shows up in the `audit` rows.
- `audit` rows are every audit of the four categories scored below 0.9, the threshold PageSpeed
  shows as failed, leaving out the ones Lighthouse does not judge (not applicable, informative,
  manual). `name` is the audit id, `value` Lighthouse's own display value (empty when it has none),
  `detail` the title. They come by category (performance, seo, accessibility, best-practices), then
  worst score first; an audit two categories reference appears under each.
- `category` is the Lighthouse category of `score`, `audit` and `offender` rows, empty otherwise.
- `--strategy` is `mobile` (default) or `desktop`. Each run is a full Lighthouse audit on Google's side and can take up to a minute.

```bash
seo-geo speed https://example.com/ --details
```

```
audit	image-delivery-insight	Est savings of 529 KiB	Improve image delivery	performance
offender	image-delivery-insight	257KiB	https://example.com/home/media/hero.jpg	performance
offender	image-delivery-insight	88KiB	https://example.com/home/media/metrics.webp	performance
audit	render-blocking-insight	Est savings of 480 ms	Render-blocking requests	performance
offender	render-blocking-insight	322ms	https://example.com/_next/static/css/da89347b6693c7d2.css	performance
audit	color-contrast		Background and foreground colors do not have a sufficient contrast ratio.	accessibility
offender	color-contrast		aside.receipt > ul.sum > li.total > span — Fix any of the following: Element has insufficient color contrast of 3.56 (foreground color: #ffffff, background color: #f05028, font size: 11.4pt (15.2px), font weight: bold). Expected contrast ratio of 4.5:1	accessibility
```

`--details` adds, right under each `audit` row, up to five `offender` rows: `name` repeats the audit
id, `value` is the estimated saving in ms or KiB when Lighthouse gives one, and `detail` is the
resource URL, or the element's CSS selector followed by Lighthouse's explanation. Each part is cut at
240 characters. An audit with nothing to point at, such as the network dependency tree, has none.

## update

```bash
seo-geo update --check
```

```
current: v0.2.0
latest:  seo-v0.2.1
run: seo-geo update
```

`update` reinstalls through the skill's install script; credentials stay where they are.
