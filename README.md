# harness

> The rigging around the model — Claude Code **skills**, **agents** and **rules**, installable into any project with one command.

[![Claude Skills](https://img.shields.io/badge/Claude-Skills%20%2B%20Agents-6E56CF)](https://docs.claude.com/en/docs/claude-code/skills)

Three kinds of artifact live here, and the installer knows the difference:

- **Skills** → `~/.claude/skills/<name>/` — a process Claude follows.
- **Agents** → `~/.claude/agents/<name>.md` — a role Claude dispatches.
- **Rules** → `~/.claude/rules/<name>.md` — loaded in every session like part of your `CLAUDE.md`; a `paths:` frontmatter scopes one to matching files.

Skills compose agents. Installing a skill pulls in the agents it needs.

## What's inside

### Agents

| Agent | What it does |
|---|---|
| **`architecture-reviewer`** | Read-only architecture reviewer that runs on every closed code path, before `unbiased-reviewer` where that one runs. With the project's `AGENTS.md` as the ruler and domain-driven design and clean architecture as references, it checks that each rule sits in the layer of its kind, that boundaries are crossed through ports in the domain's language, that what must be consistent is guarded and written together (facts after effects, errors never swallowed), that each business question has one answer on every path of its record, that the written rules hold, and that a change is no wider or more complicated than its rule. Returns APPROVE/REJECT per invariant with file:line evidence. |
| **`blind-spot-reviewer`** | Read-only observability reviewer for a closed code path that added or changed error handling. Follows each error exit of the diff up to the layer that logs and returns a per-invariant verdict: every exit logged once, with the identifiers that find the case, the cause kept, and no failure passed in silence. |
| **`unbiased-reviewer`** | Adversarial reviewer that never saw the implementer's reasoning. Proves the tests aren't hollow (mutation testing), writes its own adversarial fixtures, runs integration against real infrastructure when mocks can't prove it, and returns APPROVE/REJECT with anchored evidence. Read-only on production code. |
| **`script-reviewer`** | Independent reviewer of a short video's spoken script before any voice exists. Reads every variant whole, from its own hook to its close, and flags a line that leans on what its variant never said, a line a synthetic voice will misread, a claim the scene cannot prove, and a line too weak for a paid spot, each with a rewrite. |
| **`video-reviewer`** | Independent reviewer of a rendered short video before a human sees it. Measures the film against its script (missing or broken words, pause order, voice drift, first word, end-frame centring), looks at frame 0 and a frame grid itself, and returns APPROVE/REJECT with timestamps plus the short list only an ear can judge. |
| **`petition-reviewer`** | Independent reviewer of a Brazilian small-claims petition that never saw the drafter's reasoning. Opens every statute, regulation and ruling cited at its primary source, checks every fact, amount and quotation against the numbered exhibits, reads the piece as the defendant's lawyer, and returns a one-line verdict with ranked findings. Takes a second message, with its context intact, when a firm position on a disputed recommendation is needed. Read-only on the case folder. |

### Rules

| Rule | What it does |
|---|---|
| **`language`** | Talk to the user in Brazilian Portuguese; everything versioned stays in English. |
| **`git-index`** | The git index is the human's review marker: agents never stage, unstage or commit unasked. |
| **`comments-and-docs`** | Comments and docs state purpose and the rule in force, never behavior or history. |
| **`tests-never-shape-production`** | Tests adapt to production, never the reverse: no nil-tolerant dependencies, test-only exports or sleeps. |
| **`proof-fits-the-change`** | Before any check, ask what the change can break and which check would see it. The reach decides, never the size of the diff or habit; infrastructure is shared, not multiplied. |
| **`ui-proof`** | A UI change is proven and measured in a browser at phone and desktop sizes. Scoped to UI files. |
| **`talking-to-the-user`** | Short decision requests, reports with only what is open, proven fact kept apart from hypothesis. |
| **`engineering`** | The repo chooses its architecture; fix the cause in its owner, simplest fix first, search before creating, nothing built for rare cases. |

### Skills

| Skill | What it does |
|---|---|
| **`implementation-plan`** | Turns a large or fuzzy objective into a bulletproof, executable spec. Recons the code verifying every claim against the source, pre-consolidates settled decisions, marks open ones as explicit stop-points, then runs an adversarial review of the draft spec to catch blockers before a line is written. |
| **`orchestrator`** | Leads a delivery built by agents: the spec is built with the implementers, product decisions go to the human and the how stays with the lead, then implementer → `architecture-reviewer` on every closed path → `unbiased-reviewer` where an error costs a lot → the lead decides → [correction → re-review]. Nothing ships unreviewed. Not for one-liners. |

Both skills dispatch `unbiased-reviewer`, so it comes along automatically; `orchestrator` also brings `implementation-plan`, the two implementers, `architecture-reviewer` and `blind-spot-reviewer`.

| Skill | What it does |
|---|---|
| **`confluence-docs`** | Search, create, classify and update Confluence Cloud pages in natural language. Ships a Go CLI returning page digests and single sections instead of full ADF bodies — far cheaper in tokens than the raw MCP path, which stays as a fallback. |
| **`jira-tickets`** | Read, create, transition and link Jira issues without burning context. Shares `pkg/atlassian` with `confluence-docs`, so one login covers both. |
| **`social-carousel`** | Generates Instagram and LinkedIn carousels from a small YAML brief, rendered locally through headless Chrome. Ships design presets, layout templates, and a linter of research-backed rules that blocks a bad render. |
| **`content-writing`** | Writes and reviews guides, articles and comparison pages: running text that explains with examples, the product weighed and placed so the guide still helps without it, and a cold editor before the human reads it. |
| **`sales-copy`** | Writes and reviews an acquisition message for a small unknown brand: real selling technique without arrogance or invented proof, one thread from subject to button, and a team of opposing writers and cold critics before a human reads it. |
| **`business-ai-first`** | Company playbook for an AI-first product (0 → US$ 100M ARR): the AI executes the work and delivers the result, the human only confirms; plans are quotas of work; margin is a product decision; the founder builds the decision system. Runs a weekly ritual (stage → bottleneck → hypothesis → disconfirm → repeat), audits the five playbooks, and ships references (service-as-software, 2025–26 AI-first economics, Astella Napkin, YC cases). Acts as a thinking partner that tries to refute a hypothesis before documenting it. |
| **`landing-seo-geo`** | Makes a small product site rank on Google/Bing and get cited by ChatGPT, Gemini, Perplexity and AI Overviews. Audit → metadata/JSON-LD/robots/sitemap/llms.txt → answer-first content pages (per segment, entity, comparison) → a link and read date on every third-party claim → publish and index (Search Console, Bing Webmaster import, IndexNow via Cloudflare Crawler Hints) → measurement panel. Ships what worked, what was a myth, the Next.js static-export gotchas, and the `seo-geo` CLI that submits URLs and sitemaps, reads index state and search queries, and measures page speed over each engine's official API. |
| **`jec-petition`** | Takes a consumer from a raw complaint to a file-ready initial petition for a Brazilian small-claims court (Juizado Especial Cível) without a lawyer. Fact gathering one item at a time → an evidence folder with a living case file → claims filtered against the user's own documents → law and case law opened at the primary source, never cited from memory → forensic-format petition with numbered exhibits → `petition-reviewer` before the user signs. Ships what worked and the mistakes caught before filing. |
| **`ui-ux`** | Designs landing pages and app screens that hold attention: live product UI instead of illustration, scroll-driven reversible motion, neutral surfaces with one accent. One divergent taste round, then a review loop where every complaint becomes the smallest fix plus a measurement. Ships the approved motion patterns and a Playwright suite that catches void scroll, blurred rest states, scenes that stop looping, content that needs JS, clipped text, text that fails contrast against its ground and abrupt folds. |
| **`video-production`** | Takes a short vertical video from an approved script to a render a human only hears once: the script reviewed per variant before the voice, one synthetic narration per cut played whole while the scenes follow it, frame 0 and the cover treated as the feed preview, and `script-reviewer` and `video-reviewer` before anyone sees it. Ships the engine itself (`film setup` once per machine, then `film run`; the repo keeps only its kit of scenes, brand and voices) tools for any film however it was made (its clock and captions from the voice, one stretch redrawn or one rest shortened without touching the rest, a check before the reviewer), and a review script (ffmpeg, numpy, faster-whisper). |
| **`quality-gate`** | Gates a delivery on what a reviewer otherwise checks by hand: comments that narrate behavior instead of stating purpose, declarations described instead of constrained, blocks that already exist elsewhere in the repo, functions holding two rules, and domain logic leaking into a handler or a query. Baseline-frozen, so it blocks new violations without demanding a clean repo. |

`confluence-docs`, `jira-tickets`, `social-carousel`, `quality-gate` and `landing-seo-geo` (as `seo-geo`) drive a Go CLI, so installing them also puts a binary on your PATH. `business-ai-first` and `jec-petition` are Markdown only. `ui-ux` ships Node scripts that run with the Playwright of the project under review. `video-production` ships a Node and Python engine whose dependencies `film setup` installs under `~/.cache/video-production/`.

## Install

```bash
# see what's available
curl -fsSL https://raw.githubusercontent.com/diegoclair/harness/main/install.sh | sh

# pick what you want — skills and agents mix freely
curl -fsSL .../install.sh | sh -s -- install orchestrator implementation-plan

# or take a whole category
curl -fsSL .../install.sh | sh -s -- install --all-skills
curl -fsSL .../install.sh | sh -s -- install --all-rules
curl -fsSL .../install.sh | sh -s -- install --all
```

A bare pipe with no arguments lists the catalog and exits — it never writes into `~/.claude` for a command you didn't type.

**Windows (PowerShell):** `iwr -useb https://raw.githubusercontent.com/diegoclair/harness/main/install.ps1 | iex`. To choose artifacts, download the script first and pass arguments to it.

> **Before the first release is published**, the one-liner has nothing to fetch. Use the clone path below — it works today and needs only Go.

### From a clone

```bash
git clone https://github.com/diegoclair/harness.git && cd harness
go run ./installer list
go run ./installer install --from . orchestrator
```

`--from .` reads the working tree directly, so editing a skill and reinstalling is instant — no release, no symlink workaround. A skill that ships a `cli/` is the exception: its binary only exists in a release, so `--from` still fetches that release for it.

### Commands

```
harness list [--skills|--agents|--rules]
                                      Show every installable artifact
harness install <name>...             Install skills, agents and/or rules
harness install --all                 Everything available
harness install --all-skills          Every skill
harness install --all-agents          Every agent
harness install --all-rules           Every rule
harness validate [PATH]               Check the artifacts in a repo tree
```

| Flag | Meaning |
|---|---|
| `--repo OWNER/REPO` | Install from a fork |
| `--ref REF` | Branch, tag or SHA of the repo tree (default `main`) |
| `--from PATH` | Install from a local clone instead of downloading |
| `--version TAG` | Pin a release tag — only for a skill that ships a binary, one at a time |

Unknown names are rejected before anything is installed, so a typo never leaves a half-applied selection. Re-running upgrades in place.

**Uninstall:** delete `~/.claude/skills/<name>/`, `~/.claude/agents/<name>.md` or `~/.claude/rules/<name>.md`.

## How it works

**One installer, one pipeline.** Nothing about an artifact's installation is declared in a config: it is discovered from the artifact itself.

```
fetch the repo tree (a git ref, or your local clone)
   │
   ├─ agent or rule ............. copy agents/<name>.md or rules/<name>.md
   │
   └─ skill
        ├─ ships a cli/ ? ── no ─→ install its files from the tree.  Done.
        │
        └─ yes ─→ a compiled binary only exists in a release archive,
                  so the payload is that release: install its files,
                  then the binary, symlink it onto PATH, run the
                  skill's own verification and post-install hooks.
```

A skill declares that it drives a binary by **shipping a `cli/` directory**. The expectation is then enforced in both directions: a skill with `cli/` whose release carries no binary fails **before anything is written**, rather than leaving a skill Claude Code would load with every command missing; and a skill that stops shipping `cli/` has its stale binary and PATH link removed instead of leaving an old executable runnable forever.

Release versions resolve by tag prefix, because GitHub's "latest" pointer is a single value per repository and this repo ships several independently versioned skills.

Installing replaces the skill directory so a renamed file can't linger, refuses to overwrite a directory it didn't create, and backs up a hand-written agent or rule before replacing it. `cli/` is a build input and is never installed.

## Layout

```
harness/
├── skills/
│   └── <name>/
│       ├── SKILL.md          # frontmatter + instructions
│       ├── reference/        # (optional) workflows, specs
│       ├── cli/              # (optional) Go CLI the skill drives
│       └── install/          # (optional) one-liner stubs
├── agents/
│   └── <name>.md             # frontmatter + role
├── rules/
│   └── <name>.md             # (optional paths: frontmatter) + rule
├── installer/                # the `harness` CLI
├── pkg/                      # shared Go packages
└── .github/workflows/        # one release-<component>.yml per releasable component
```

## Contributing

Artifacts here must work for anyone who installs them. PR rules:

- **Company-agnostic.** No data specific to any company hardcoded in a skill body, in `reference/`, or in CLI source — no people, page IDs, instance URLs, product lists.
- **Configurable defaults.** If an artifact needs an instance-specific value, expose it via a setup wizard, frontmatter, or an environment variable, and document the override.
- **Query at runtime, don't cache in the repo.** For data that changes (taxonomies, indexes, entity lists), read the external system at runtime. This is what keeps the repo timeless and safe to publish.
- **English body.** Instructions in English for reasoning quality; the agent replies in whatever language the user wrote in.

### Conventions

- `name`: lowercase with hyphens, max 64 characters, and it must match the directory (skills) or filename (agents).
- A rule needs no frontmatter; when it has one, only a `paths:` list is accepted.
- `description`: max 1024 characters, including the triggers that activate the artifact.
- **Quote a description containing `: `** — unquoted, YAML reads it as a nested mapping. `harness validate` catches this.
- References use relative paths (`reference/foo.md`), never absolute URLs.

Run `go run ./installer validate .` before opening a PR.

### Adding an artifact

1. Create `skills/<name>/SKILL.md`, `agents/<name>.md` or `rules/<name>.md`.
2. Add it to `catalog` in `installer/manifest.go`, with `Requires` if it dispatches an agent.
3. If it drives a CLI, add `skills/<name>/cli/`, set `TagPrefix` on its catalog entry (and `Binary` when the executable is not named after the skill), and add a `release-<name>.yml` workflow. The installer needs no code change — `cli/` is what it looks for.
4. `cd installer && make test`.

A skill without a `cli/` needs no release: it ships from `main` the moment it is merged. The catalog entry travels in the installer binary, so an already-installed `harness` sees a brand-new artifact after the next `harness-v*` release; `go run ./installer` from a clone sees it immediately.

## Credentials

The Atlassian skills share one login via `~/.config/atlassian/credentials`:

```bash
confluence-docs login          # browser OAuth; tokens refresh themselves
confluence-docs setup --check  # validate what is configured
jira-tickets setup --check     # reuses the same credentials
```

Uninstalling a skill never touches that file. Remove `~/.config/atlassian/` only when you are done with **both** Atlassian skills.

## License

[MIT](./LICENSE) © 2026 Diego Clair
