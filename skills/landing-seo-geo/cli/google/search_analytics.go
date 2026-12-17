package google

import (
	"context"
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

// maxRowLimit is the largest page the searchAnalytics.query endpoint returns.
const maxRowLimit = 25000

type QueryFilter struct {
	From     time.Time
	To       time.Time
	Page     string
	Contains string
	MinWords int
	Limit    int
}

type QueryRow struct {
	Query       string  `json:"query"`
	Clicks      float64 `json:"clicks"`
	Impressions float64 `json:"impressions"`
	CTR         float64 `json:"ctr"`
	Position    float64 `json:"position"`
}

type dimensionFilter struct {
	Dimension  string `json:"dimension"`
	Operator   string `json:"operator"`
	Expression string `json:"expression"`
}

type dimensionFilterGroup struct {
	Filters []dimensionFilter `json:"filters"`
}

type searchAnalyticsRequest struct {
	StartDate             string                 `json:"startDate"`
	EndDate               string                 `json:"endDate"`
	Dimensions            []string               `json:"dimensions"`
	DimensionFilterGroups []dimensionFilterGroup `json:"dimensionFilterGroups,omitempty"`
	RowLimit              int                    `json:"rowLimit,omitempty"`
}

func (c *Client) Queries(ctx context.Context, property string, filter QueryFilter) ([]QueryRow, error) {
	request := searchAnalyticsRequest{
		StartDate:  filter.From.Format(dateLayout),
		EndDate:    filter.To.Format(dateLayout),
		Dimensions: []string{"query"},
		RowLimit:   min(filter.Limit, maxRowLimit),
	}
	var filters []dimensionFilter
	if filter.Page != "" {
		filters = append(filters, dimensionFilter{Dimension: "page", Operator: "equals", Expression: filter.Page})
	}
	if filter.Contains != "" {
		filters = append(filters, dimensionFilter{Dimension: "query", Operator: "contains", Expression: filter.Contains})
	}
	if filter.MinWords > 1 {
		// Filtered on the server so the row limit counts only long queries.
		filters = append(filters, dimensionFilter{Dimension: "query", Operator: "includingRegex", Expression: fmt.Sprintf(`^(?:\S+\s+){%d,}\S+$`, filter.MinWords-1)})
	}
	if len(filters) > 0 {
		request.DimensionFilterGroups = []dimensionFilterGroup{{Filters: filters}}
	}
	var resp struct {
		Rows []struct {
			Keys        []string `json:"keys"`
			Clicks      float64  `json:"clicks"`
			Impressions float64  `json:"impressions"`
			CTR         float64  `json:"ctr"`
			Position    float64  `json:"position"`
		} `json:"rows"`
	}
	path := "/webmasters/v3/sites/" + pathParam(property) + "/searchAnalytics/query"
	if err := c.send(ctx, c.reader, "POST", path, request, &resp); err != nil {
		return nil, err
	}
	rows := make([]QueryRow, 0, len(resp.Rows))
	for _, r := range resp.Rows {
		query := ""
		if len(r.Keys) > 0 {
			query = r.Keys[0]
		}
		rows = append(rows, QueryRow{Query: query, Clicks: r.Clicks, Impressions: r.Impressions, CTR: r.CTR, Position: r.Position})
	}
	return rows, nil
}
