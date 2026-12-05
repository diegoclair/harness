package main

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
)

var errNotConfigured = errors.New("not configured")

// engineSet is filled by each engine from its own file, so a new engine never edits a command.
type engineSet[T any] struct {
	open map[string]func(Config, *http.Client) (T, error)
}

func newEngineSet[T any]() *engineSet[T] {
	return &engineSet[T]{open: map[string]func(Config, *http.Client) (T, error){}}
}

func (s *engineSet[T]) add(name string, open func(Config, *http.Client) (T, error)) {
	if _, taken := s.open[name]; taken {
		panic("seo-geo: engine registered twice: " + name)
	}
	s.open[name] = open
}

func (s *engineSet[T]) names() []string {
	names := make([]string, 0, len(s.open))
	for name := range s.open {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

const engineAll = "all"

func (s *engineSet[T]) choices() string {
	return strings.Join(append(s.names(), engineAll), "|")
}

type engineChoice struct {
	names []string
	all   bool
}

func (s *engineSet[T]) choose(flag string) (engineChoice, error) {
	if flag == engineAll {
		return engineChoice{names: s.names(), all: true}, nil
	}
	if !slices.Contains(s.names(), flag) {
		return engineChoice{}, usagef("unknown engine %q (want %s)", flag, s.choices())
	}
	return engineChoice{names: []string{flag}}, nil
}

func forEachEngine[T any](inv *invocation, set *engineSet[T], choice engineChoice, do func(name string, engine T) error) error {
	var failures []error
	ran := 0
	for _, name := range choice.names {
		engine, err := set.open[name](inv.cfg, inv.http)
		if errors.Is(err, errNotConfigured) && choice.all {
			fmt.Fprintf(inv.errOut, "%s: skipped, %v\n", name, err)
			continue
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", name, err))
			continue
		}
		ran++
		if err := do(name, engine); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", name, err))
		}
	}
	if ran == 0 && len(failures) == 0 {
		return fmt.Errorf("no engine is configured; run `seo-geo setup`")
	}
	return errors.Join(failures...)
}
