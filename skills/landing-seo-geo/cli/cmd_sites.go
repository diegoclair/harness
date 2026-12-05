package main

import (
	"context"
)

type siteRow struct {
	Engine string `json:"engine"`
	Site   string `json:"site"`
	Access string `json:"access"`
}

type siteLister interface {
	ListSites(ctx context.Context) ([]siteRow, error)
}

var siteEngines = newEngineSet[siteLister]()

func init() {
	register(command{
		name:    "sites",
		usage:   "[--engine E]",
		summary: "the sites each credential can see, and its access to each",
		run:     runSites,
	})
}

func runSites(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	engine := fs.String("engine", engineAll, "search engine: "+siteEngines.choices())
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usagef("unexpected argument %q", positional[0])
	}
	chosen, err := siteEngines.choose(*engine)
	if err != nil {
		return err
	}

	var rows []siteRow
	runErr := forEachEngine(inv, siteEngines, chosen, func(name string, lister siteLister) error {
		found, err := lister.ListSites(inv.ctx)
		if err != nil {
			return err
		}
		for _, s := range found {
			s.Engine = name
			rows = append(rows, s)
		}
		return nil
	})
	if err := printRows(inv, rows, []string{"engine", "site", "access"}, func(r siteRow) []string {
		return []string{r.Engine, r.Site, r.Access}
	}); err != nil {
		return err
	}
	return runErr
}
