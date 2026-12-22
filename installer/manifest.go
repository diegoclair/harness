package main

import "fmt"

// Kind is where an artifact is installed: each kind lives in its own directory
// and Claude Code loads each differently.
type Kind int

const (
	KindSkill Kind = iota
	KindAgent
	KindRule
)

func (k Kind) String() string {
	switch k {
	case KindAgent:
		return "agent"
	case KindRule:
		return "rule"
	}
	return "skill"
}

// The repo folder a kind ships from and the folder Claude Code loads it from share this name.
func (k Kind) dir() string {
	return k.String() + "s"
}

// Artifact is one installable unit — a skill, an agent or a rule.
type Artifact struct {
	Name string
	Kind Kind
	// TagPrefix selects the releases of a skill that ships a binary; the repo
	// tags every such skill separately (confluence-v*, jira-v*, …) because
	// GitHub's "latest" pointer is a single value per repository. Ignored for
	// artifacts that are plain files.
	TagPrefix string
	Summary   string
	// Binary names the executable when it differs from the skill's name.
	Binary string
	// VersionEnv is the pre-monorepo env var some skills still honour.
	VersionEnv string
	// Setup marks a binary with a `setup` command whose --check reports
	// whether credentials or dependencies are in place. A binary without one
	// has nothing to configure, so probing it would only print an unknown
	// command as if it were a failure.
	Setup bool
	// Requires names artifacts this one cannot work without. A skill that
	// dispatches an agent is broken without it, so selection pulls it in.
	Requires []string
}

// catalog is the source of truth for what can be installed: a name absent
// here is rejected, so a typo never reaches the filesystem. Adding an artifact
// means adding an entry.
var catalog = []Artifact{
	{
		Name:    "unbiased-reviewer",
		Kind:    KindAgent,
		Summary: "Adversarial reviewer: mutation testing, own fixtures, APPROVE/REJECT with evidence",
	},
	{
		Name:    "architecture-reviewer",
		Kind:    KindAgent,
		Summary: "Architecture reviewer before the correctness gate: placement, boundaries, consistency, one owner, written rules, reach — per-invariant verdict",
	},
	{
		Name:    "blind-spot-reviewer",
		Kind:    KindAgent,
		Summary: "Observability reviewer: every error exit logged once, with the ids that find the case and the cause kept",
	},
	{
		Name:    "backend-implementer",
		Kind:    KindAgent,
		Summary: "Implements backend code with responsibilities in their layer, and stops on product decisions",
	},
	{
		Name:    "frontend-implementer",
		Kind:    KindAgent,
		Summary: "Implements frontend code with the right layers and components, and stops on product decisions",
	},
	{
		Name:     "implementation-plan",
		Kind:     KindSkill,
		Summary:  "Turn a fuzzy objective into a bulletproof spec, adversarially reviewed",
		Requires: []string{"unbiased-reviewer"},
	},
	{
		Name:     "orchestrator",
		Kind:     KindSkill,
		Summary:  "Lead a delivery built by agents: co-built specs, decision triage, review per code path, nothing shipped unreviewed",
		Requires: []string{"implementation-plan", "backend-implementer", "frontend-implementer", "architecture-reviewer", "blind-spot-reviewer", "unbiased-reviewer"},
	},
	{
		Name:       "confluence-docs",
		Kind:       KindSkill,
		TagPrefix:  "confluence-v",
		Setup:      true,
		Summary:    "Search, create and update Confluence pages from natural language",
		VersionEnv: "CONFLUENCE_DOCS_VERSION",
	},
	{
		Name:       "jira-tickets",
		Kind:       KindSkill,
		TagPrefix:  "jira-v",
		Setup:      true,
		Summary:    "Read, create and transition Jira issues without burning context",
		VersionEnv: "JIRA_TICKETS_VERSION",
	},
	{
		Name:      "social-carousel",
		Kind:      KindSkill,
		TagPrefix: "carousel-v",
		Setup:     true,
		Summary:   "Generate Instagram and LinkedIn carousels from a YAML brief",
	},
	{
		Name:    "business-ai-first",
		Kind:    KindSkill,
		Summary: "AI-first company playbook: deliver results, weekly ritual, playbook audit, thinking partner",
	},
	{
		Name:      "landing-seo-geo",
		Kind:      KindSkill,
		TagPrefix: "seo-v",
		Binary:    "seo-geo",
		Setup:     true,
		Summary:   "SEO + GEO for a static landing: audit, content pages, sourced claims, and a CLI to index, read queries and measure speed",
	},
	{
		Name:    "content-writing",
		Kind:    KindSkill,
		Summary: "Guides, articles and comparison pages that explain, rank, get cited and still sell the brand",
	},
	{
		Name:    "sales-copy",
		Kind:    KindSkill,
		Summary: "Acquisition messages for an unknown brand: real sales technique, one thread, writers and cold critics",
	},
	{
		Name:    "script-reviewer",
		Kind:    KindAgent,
		Summary: "Reviewer of a video's spoken script before the voice: each variant read whole, voice-proof lines, true claims",
	},
	{
		Name:    "video-reviewer",
		Kind:    KindAgent,
		Summary: "Reviewer of a rendered short video: transcript against script, broken words, voice drift, frames and centring",
	},
	{
		Name:     "video-production",
		Kind:     KindSkill,
		Summary:  "Short videos from script to render: one narration per cut played whole, scenes follow the voice, two reviewers",
		Requires: []string{"script-reviewer", "video-reviewer"},
	},
	{
		Name:    "petition-reviewer",
		Kind:    KindAgent,
		Summary: "Skeptical reviewer of a small-claims petition: citations checked at the source, facts checked against exhibits",
	},
	{
		Name:     "jec-petition",
		Kind:     KindSkill,
		Summary:  "Brazilian small-claims petition without a lawyer: facts, verified law and case law, exhibits, independent review",
		Requires: []string{"petition-reviewer"},
	},
	{
		Name:    "ui-ux",
		Kind:    KindSkill,
		Summary: "Design rounds, studio-grade scroll motion, review loop and cheap proof for pages that must hold attention",
	},
	{
		Name:       "quality-gate",
		Kind:       KindSkill,
		TagPrefix:  "gate-v",
		Summary:    "Gate a delivery on comments, duplication, complexity and layer boundaries",
		VersionEnv: "QUALITY_GATE_VERSION",
	},
	{
		Name:    "language",
		Kind:    KindRule,
		Summary: "Talk to the user in Brazilian Portuguese; everything versioned stays in English",
	},
	{
		Name:    "git-index",
		Kind:    KindRule,
		Summary: "The git index is the human's review marker: agents never stage, unstage or commit unasked",
	},
	{
		Name:    "comments-and-docs",
		Kind:    KindRule,
		Summary: "Comments and docs state purpose and the rule in force, never behavior or history",
	},
	{
		Name:    "tests-never-shape-production",
		Kind:    KindRule,
		Summary: "Tests adapt to production, never the reverse: no nil-tolerant dependencies, test-only exports or sleeps",
	},
	{
		Name:    "proof-fits-the-change",
		Kind:    KindRule,
		Summary: "Before any check, ask what the change can break and which check would see it; the reach decides, never habit.",
	},
	{
		Name:    "ui-proof",
		Kind:    KindRule,
		Summary: "A UI change is proven and measured in a browser at phone and desktop sizes (scoped to UI files)",
	},
	{
		Name:    "talking-to-the-user",
		Kind:    KindRule,
		Summary: "Short decision requests, reports with only what is open, proven fact apart from hypothesis",
	},
	{
		Name:    "engineering",
		Kind:    KindRule,
		Summary: "Fix the cause in its owner, simplest fix first, search before creating, no builds for rare cases",
	},
}

func (a Artifact) binary() string {
	if a.Binary != "" {
		return a.Binary
	}
	return a.Name
}

func findArtifact(name string) (Artifact, bool) {
	for _, a := range catalog {
		if a.Name == name {
			return a, true
		}
	}
	return Artifact{}, false
}

func artifactNames() []string {
	names := make([]string, 0, len(catalog))
	for _, a := range catalog {
		names = append(names, a.Name)
	}
	return names
}

// resolveRequires expands the selection with everything the chosen artifacts
// depend on, preserving order and reporting what was pulled in so the user
// never wonders where an extra file came from.
func resolveRequires(selected []Artifact) ([]Artifact, []string, error) {
	seen := map[string]bool{}
	for _, a := range selected {
		seen[a.Name] = true
	}

	var added []string
	// Index-based: appended dependencies are themselves scanned for theirs.
	for i := 0; i < len(selected); i++ {
		for _, req := range selected[i].Requires {
			if seen[req] {
				continue
			}
			dep, ok := findArtifact(req)
			if !ok {
				return nil, nil, fmt.Errorf("%s requires unknown artifact %q", selected[i].Name, req)
			}
			seen[req] = true
			selected = append(selected, dep)
			added = append(added, req)
		}
	}
	return selected, added, nil
}
