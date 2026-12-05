package main

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type queryRequest struct {
	Site     string
	Days     int
	Page     string
	Contains string
	Limit    int
}

type queryRow struct {
	Engine      string  `json:"engine"`
	Query       string  `json:"query"`
	Clicks      int64   `json:"clicks"`
	Impressions int64   `json:"impressions"`
	CTR         float64 `json:"ctr"`
	Position    float64 `json:"position"`
}

// queryReader answers Days and Page exactly; it may also narrow by Contains and Limit
// on the server, and the command applies both again to every engine alike.
type queryReader interface {
	ReadQueries(ctx context.Context, req queryRequest) ([]queryRow, error)
}

var queryEngines = newEngineSet[queryReader]()

func init() {
	register(command{
		name:    "queries",
		usage:   "[--engine E] [--days N] [--page URL] [--contains TEXT] [--limit N]",
		summary: "search queries with clicks, impressions, CTR and average position",
		run:     runQueries,
	})
}

func runQueries(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	engine := fs.String("engine", engineAll, "search engine: "+queryEngines.choices())
	var req queryRequest
	fs.IntVar(&req.Days, "days", 28, fmt.Sprintf("how many days back; on Google the window ends %d days ago, since Search Console publishes late", searchConsoleLagDays))
	fs.StringVar(&req.Page, "page", "", "only queries that led to this page URL")
	fs.StringVar(&req.Contains, "contains", "", "only queries containing this text (case-insensitive)")
	fs.IntVar(&req.Limit, "limit", 50, "top N queries per engine, by clicks then impressions")
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usagef("unexpected argument %q", positional[0])
	}
	if req.Site, err = inv.requireSite(); err != nil {
		return err
	}
	if req.Days < 1 || req.Limit < 1 {
		return usagef("--days and --limit must be at least 1")
	}
	chosen, err := queryEngines.choose(*engine)
	if err != nil {
		return err
	}

	var rows []queryRow
	runErr := forEachEngine(inv, queryEngines, chosen, func(name string, reader queryReader) error {
		found, err := reader.ReadQueries(inv.ctx, req)
		if err != nil {
			return err
		}
		for i := range found {
			found[i].Engine = name
		}
		rows = append(rows, topQueries(found, req.Contains, req.Limit)...)
		return nil
	})
	if err := printRows(inv, rows, []string{"engine", "query", "clicks", "impressions", "ctr", "position"}, func(r queryRow) []string {
		return []string{
			r.Engine, r.Query,
			strconv.FormatInt(r.Clicks, 10), strconv.FormatInt(r.Impressions, 10),
			strconv.FormatFloat(r.CTR, 'f', 4, 64), strconv.FormatFloat(r.Position, 'f', 1, 64),
		}
	}); err != nil {
		return err
	}
	return runErr
}

func topQueries(rows []queryRow, contains string, limit int) []queryRow {
	needle := strings.ToLower(contains)
	kept := rows[:0:0]
	for _, r := range rows {
		if strings.Contains(strings.ToLower(r.Query), needle) {
			kept = append(kept, r)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].Clicks != kept[j].Clicks {
			return kept[i].Clicks > kept[j].Clicks
		}
		return kept[i].Impressions > kept[j].Impressions
	})
	if len(kept) > limit {
		kept = kept[:limit]
	}
	return kept
}
