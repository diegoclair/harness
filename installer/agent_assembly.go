package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const regenerateAgentsCommand = "go test ./installer -run TestAgents -update-agents"

var agentIncludes = []string{"house-rules", "owners", "facts-and-errors", "mutants", "report"}

func agentPartPath(root, name string) string {
	return filepath.Join(root, "agents", "_parts", name+".md")
}

func isAssembledAgent(root, name string) bool {
	_, err := os.Stat(agentPartPath(root, name))
	return err == nil
}

func assembleAgent(root, name string) ([]byte, error) {
	part, err := readPart(agentPartPath(root, name))
	if err != nil {
		return nil, err
	}
	pairs := make([]string, 0, 2*len(agentIncludes))
	for _, include := range agentIncludes {
		body, err := readPart(agentPartPath(root, include))
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, "{{"+include+"}}", body)
	}
	assembled := strings.NewReplacer(pairs...).Replace(part)

	frontMatter, ok := extractFrontmatter(assembled)
	head := "---\n" + frontMatter + "\n---\n"
	if !ok || !strings.HasPrefix(assembled, head) {
		return nil, fmt.Errorf("agents/_parts/%s.md has no YAML front matter delimited by --- at the top", name)
	}
	notice := fmt.Sprintf("<!-- Assembled from agents/_parts/%s.md: edit that part, then run %s -->\n",
		name, regenerateAgentsCommand)
	return []byte(head + notice + assembled[len(head):] + "\n"), nil
}

func readPart(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read agent part: %w", err)
	}
	return strings.TrimRight(string(raw), "\n"), nil
}

// Call it before any write: an install that half-lands hides which edit has to move into its part.
func rejectDriftedAgents(selected []Artifact, root string) error {
	var drifted []error
	for _, a := range selected {
		if a.Kind != KindAgent || !isAssembledAgent(root, a.Name) {
			continue
		}
		want, err := assembleAgent(root, a.Name)
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Join(root, "agents", a.Name+".md"))
		if err != nil {
			return fmt.Errorf("read assembled agent: %w", err)
		}
		if string(got) != string(want) {
			drifted = append(drifted, fmt.Errorf("agents/%s.md differs from its assembly of agents/_parts/%s.md",
				a.Name, a.Name))
		}
	}
	if len(drifted) == 0 {
		return nil
	}
	return fmt.Errorf("%w\n  move the edit into the part, then run `%s` from the repo root",
		errors.Join(drifted...), regenerateAgentsCommand)
}
