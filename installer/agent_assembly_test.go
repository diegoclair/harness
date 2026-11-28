package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateAgents = flag.Bool("update-agents", false, "rewrite the assembled agents from agents/_parts")

func TestAgentsAreAssembledFromTheirParts(t *testing.T) {
	root := ".."
	var assembled []Artifact
	for _, a := range catalog {
		if a.Kind == KindAgent && isAssembledAgent(root, a.Name) {
			assembled = append(assembled, a)
		}
	}
	if len(assembled) == 0 {
		t.Fatal("no catalog agent has a part in agents/_parts")
	}

	if !*updateAgents {
		if err := rejectDriftedAgents(assembled, root); err != nil {
			t.Error(err)
		}
		return
	}
	for _, a := range assembled {
		want, err := assembleAgent(root, a.Name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "agents", a.Name+".md"), want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAssembledAgentKeepsFrontMatterFirstAndPointsAtItsPart(t *testing.T) {
	root := treeWithAssembledAgent(t)
	got, err := assembleAgent(root, "backend-implementer")
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nname: backend-implementer\n---\n" +
		"<!-- Assembled from agents/_parts/backend-implementer.md: edit that part, then run " + regenerateAgentsCommand + " -->\n" +
		"\nintro\nshared owners rule\nend\n"
	if string(got) != want {
		t.Errorf("assembled =\n%s\nwant\n%s", got, want)
	}
}

func TestInstallRefusesAnAssembledAgentThatDriftedFromItsPart(t *testing.T) {
	home := sandboxHome(t)
	root := treeWithAssembledAgent(t)
	mustWrite(t, filepath.Join(root, "agents", "backend-implementer.md"), "---\nname: backend-implementer\n---\nedited by hand\n")

	code, _, stderr := runCLI(t, "install", "--from", root, "unbiased-reviewer", "backend-implementer")
	if code != exitErr {
		t.Fatalf("exit = %d, want %d\nstderr:%s", code, exitErr, stderr)
	}
	for _, want := range []string{"agents/backend-implementer.md", "agents/_parts/backend-implementer.md", regenerateAgentsCommand} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr should name %q, got %q", want, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); err == nil {
		t.Error("a refused install must write nothing, not even the agents that did not drift")
	}
}

func TestInstallAcceptsAnAssembledAgentThatMatchesItsPart(t *testing.T) {
	home := sandboxHome(t)
	root := treeWithAssembledAgent(t)

	code, _, stderr := runCLI(t, "install", "--from", root, "backend-implementer")
	if code != exitOK {
		t.Fatalf("exit = %d\nstderr:%s", code, stderr)
	}
	assertFile(t, filepath.Join(home, ".claude", "agents", "backend-implementer.md"), "shared owners rule")
}

func treeWithAssembledAgent(t *testing.T) string {
	t.Helper()
	root := fixtureTree(t)
	parts := filepath.Join(root, "agents", "_parts")
	for _, include := range agentIncludes {
		mustWrite(t, filepath.Join(parts, include+".md"), "shared "+include+" rule\n")
	}
	mustWrite(t, filepath.Join(parts, "backend-implementer.md"), "---\nname: backend-implementer\n---\n\nintro\n{{owners}}\nend\n")
	assembled, err := assembleAgent(root, "backend-implementer")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "agents", "backend-implementer.md"), string(assembled))
	return root
}
