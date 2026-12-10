# New brand: why "what is X" still returns "I don't know", and the mentions plan

## Indexed but unknown: ranked causes, each verifiable

A site can be indexed, crawlable by every AI bot, with JSON-LD live, and still get "I don't know".
The markup is not the cause.

1. **The answer came from training, not search.** Most responses do not search (14.4% did on free
   ChatGPT, [Ahrefs, Oct 2026](https://ahrefs.com/blog/query-fan-out-chatgpt/)), and the Gemini app searches
   only when the model judges it helps ([grounding doc](https://ai.google.dev/gemini-api/docs/google-search)).
   A fresh brand token, worse if it reads like a surname, rarely triggers a search. Expect the
   search-first surfaces first (Perplexity, ChatGPT with search, Copilot), AI Mode next, the Gemini
   app last.
2. **Re-registered domain, old identity still in an index.** "It takes a lot of time for the old
   state of a domain to be shaken off ... nothing manual that you can / need to do" (John Mueller via
   [SEJ, 30 Sep 2025](https://www.searchenginejournal.com/google-explains-expired-domains-and-ranking-issues/557283/)).
   Each index clears on its own schedule: Google can be clean while Bing (ChatGPT, Copilot) still
   serves the previous owner. Check each index separately.
3. **Zero third-party mentions.** One self-owned source has nothing to corroborate; category answers
   come from third parties (`references/geo.md` § "What moves citation").
4. **Name collision.** A string that is also a surname, a company abroad or a GitHub handle is not
   read as a brand query. The definition sentence and off-site profiles with the identical name + URL
   disambiguate.
5. **No Knowledge Graph node.** Wikidata only after two independent references exist; an item with
   self-references only gets deleted.

Order of work: confirm each index → off-site anchors with identical name, description and URL
(LinkedIn company page, Crunchbase, Google Business Profile, GitHub org, Product Hunt), all in
`Organization.sameAs` → independent mentions in the site's language → Wikidata.

## One entity sentence, everywhere

One sentence says what the brand is, and it is used verbatim on the site, in `llms.txt` and in every
off-site profile; Gumlet repeated one definition everywhere in the case below. Lists that change
(supported integrations, marketplaces, channels) stay out of that sentence: they live in one line of
their own, read from one source of truth in code, so a launch changes one line, not every profile.
App store listings are often the first source a search engine uses to describe a young brand (at
Rednev the Google Play listing led the brand summary while still naming one marketplace of three,
Dec 2026): audit them with the other profiles.

| Check | Query / URL | Failure looks like |
|---|---|---|
| In the Google index | `site:<domain>` | 0 results, or the old titles |
| Old state still served | `site:<domain>/<old-path>` | any hit |
| Per-URL truth | Search Console → URL Inspection → Test live URL | Discovered/Crawled, not indexed |
| Coverage | Search Console → Pages | "sitemap processed" is not "indexed" |
| Bing side (ChatGPT, Copilot) | `site:<domain>` on bing.com; Bing Webmaster → AI Performance | absent, or the old site |
| Brave side (Claude) | `site:<domain>` on search.brave.com | absent, or the old site |
| Brand SERP | `<brand>`, `<brand> <category>`, "what is <brand>", incognito, site language | site absent or below the collisions |
| Grounding proof | ask Gemini `site:<domain> what is <brand>` | answers with the URL but not without it: entity gap, not content |

## Pages that win category questions

In a niche, "best X", "X for Y" and "alternative to <leader>" are won by whoever wrote a page shaped
like the question, not by the biggest brand. In Rednev's panel (180 answers, 10 Dec 2026) the most
named brand's domain was a source in 18 answers, while small vendors' own lists were sources in 13 to
15 each. The 19 cited pages read in full shared one shape:

- 4 to 8 brands named, the big ones included, the question's words and the year in the title;
- price per brand in a dated table or subtitle, with the official source;
- "who it is for" per brand, and where the author's own brand does not fit;
- a FAQ at the end; modified within 90 days (14 of 19 since Jul 2026); 1,700 to 3,300 words.

One-to-one "X vs us" pages win only "X or Y": a brand with three of them still got none of the
"alternative to X" answers, which went to multi-brand lists. Write the list as the brand's own,
never presented as independent (`references/content-pages.md` § "Scale"), and keep them few. Risk:
an own list is cited without recommending the brand in 43% (Ahrefs) to 69% (Lily Ray's B2B tests,
Apr–Jun 2026) of citations, and blog folders heavy with self-promotion lost 30–50% visibility since
the May 2026 core update (via [seo-day](https://www.seo-day.de/news/article/self-promotional-content-worksuntil-it-backfires-ai-seo?lang=en), no sample stated).

## Mentions plan

Aim at the domains the niche's answers already cite (measurement panel), not at a fixed list. Which
source types weigh most shifts by engine and month (`references/geo.md`). Channels, strongest
measured effect first:

| Channel | Evidence |
|---|---|
| Inclusion in third-party "best X" lists the panel already shows cited, with the entity sentence ready | In a 30-day test of a brand-new SaaS, third-party lists were 85.8% of the sources naming it, its own list 14.0%, press 0.2% (SEL, via [Scalevise, Sep 2026](https://scalevise.com/resources/third-party-listicles-cold-start-ai-visibility/)); #1 in a list adds 16.5 pts of mention chance in B2B SaaS ([Peec, May 2026](https://peec.ai/blog/the-listicle-rank-effect-what-nearly-200-000-ai-responses-across-8-ai-engines-reveal-about-brand-visibility)); ~21% of citations are listicles ([arXiv 2606.20065](https://arxiv.org/html/2606.20065), vendor author, Jun 2026) |
| Own multi-brand list or "alternatives to X" page (§ "Pages that win category questions") | Controlled test, 9,886 answers: a new brand went from ~0 to 65% on Copilot in 3 months and was never named by ChatGPT ([Ahrefs, Jul 2026](https://ahrefs.com/blog/self-promotional-content-ai-seo-experiment/)); Gumlet's "Wistia alternatives" went 0% → 67% in ~2 weeks |
| YouTube video with the brand in title, description and speech (own channel and creators') | Highest measured correlation, ~0.74 ([Ahrefs, Dec 2025](https://ahrefs.com/blog/ai-brand-visibility-correlations)); 25 videos on a new channel lifted ChatGPT presence 40% → 55% in 7–10 days, one brand ([Otterly, Apr 2026](https://otterly.ai/blog/geo-experiment-youtube-ai-generated-videos/)) |
| New pages titled with the question | On a strong domain, ChatGPT cited 10% of 81 new pages on day 1 and 42% by day 30 ([Semrush, Dec 2025](https://www.semrush.com/blog/how-fast-do-ai-search-platforms-cite-new-content/)) |
| Earned press: trade and tech outlets in the site's language | ~84% of cited sources are earned media (Muck Rack, May 2026, [summary](https://muckrack.com/blog/ai-citations-for-pr)); ChatGPT's share of licensing-partner outlets rose to 12.5–15.8% in 2026 (Ahrefs, Oct 2026). Counter-case: Seer went from 0% to 65% ChatGPT presence on 958 press mentions and got 9 signups in 2 years from assistants ([Seer, Nov 2026](https://www.seerinteractive.com/insights/chatgpt-named-21-competitors-in-2025-and-us-0-today-many-are-at-0-we-are-at-65-percent)). Presence is not customers |
| Founder answering real questions in communities and forums (Reddit where the niche is there) | Weight swings by engine and month: from 1 in 5 to 1 in 43 ChatGPT answers in the US in 2026 (Ahrefs); 9.0% of ChatGPT citations in Brazil ([Profound, Aug 2026](https://www.tryprofound.com/reports-guides/comportamento-de-prompts-e-citacoes-no-brasil)) |
| English-language sources of the category (directories, comparisons) | 43% of non-English fan-outs run in English ([Peec, Feb 2026](https://docs.peec.ai/research/chatgpt-searches-in-english)) |
| Launch directories (Product Hunt, BetaList), review platforms (G2, Capterra), complaint sites | Profiles for `sameAs`; reviews only from real customers; no measured citation effect (G2's own correlation only) |
| Wikidata | Entity disambiguation; after two independent references |

The case that ties these to signups: Gumlet (B2B SaaS) published 126 own comparison and "best X"
pages, 149 third-party mentions on 68 sites and one definition everywhere; signups answering "AI" went
from 13% (Jan 2026) to 25.96% (Oct 2026), first signal in week 3, first demo from ChatGPT near week 12
([DerivateX](https://derivatex.agency/case-studies/gumlet-ai-seo-strategy/), the agency that did it,
updated Oct 2026). Measured as no effect or negative: `llms.txt`, Markdown mirrors, sitewide schema
and paid list placement (`references/geo.md` § "Myths").

Never buy or fabricate mentions: Google's AI guide calls inauthentic mentions unhelpful and its spam
policy covers manipulating AI responses (`references/content-pages.md` § "Scale").

Not measured, do not budget on: "Wikidata makes you 3× more eligible", "72% vs 14%", "100% of cited
tools are on G2/Capterra", "content <30 days cited 3× more", "44% of citations come from the first 30%
of the page". No primary study found for any of them (searched Oct 2026).
