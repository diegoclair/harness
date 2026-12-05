package google

import "context"

type IndexStatus struct {
	URL             string   `json:"url"`
	Verdict         string   `json:"verdict"`
	CoverageState   string   `json:"coverage_state"`
	RobotsTxtState  string   `json:"robots_txt_state"`
	IndexingState   string   `json:"indexing_state"`
	PageFetchState  string   `json:"page_fetch_state"`
	LastCrawlTime   string   `json:"last_crawl_time"`
	GoogleCanonical string   `json:"google_canonical"`
	UserCanonical   string   `json:"user_canonical"`
	InspectionLink  string   `json:"inspection_link"`
	NextStep        NextStep `json:"next_step"`
}

// Only Search Console's own button requests indexing of an ordinary page; no API does.
type NextStep string

const (
	NextStepIndexed         NextStep = "indexed"
	NextStepRequestIndexing NextStep = "request-indexing"
	NextStepFixPage         NextStep = "fix-page"
)

const (
	verdictPass             = "PASS"
	robotsDisallowed        = "DISALLOWED"
	indexingAllowed         = "INDEXING_ALLOWED"
	indexingUnspecified     = "INDEXING_STATE_UNSPECIFIED"
	pageFetchSuccessful     = "SUCCESSFUL"
	pageFetchNeverAttempted = "PAGE_FETCH_STATE_UNSPECIFIED"
)

func (c *Client) InspectURL(ctx context.Context, property, pageURL string) (IndexStatus, error) {
	request := map[string]string{"inspectionUrl": pageURL, "siteUrl": property, "languageCode": "en-US"}
	var resp struct {
		InspectionResult struct {
			InspectionResultLink string `json:"inspectionResultLink"`
			IndexStatusResult    struct {
				Verdict         string `json:"verdict"`
				CoverageState   string `json:"coverageState"`
				RobotsTxtState  string `json:"robotsTxtState"`
				IndexingState   string `json:"indexingState"`
				PageFetchState  string `json:"pageFetchState"`
				LastCrawlTime   string `json:"lastCrawlTime"`
				GoogleCanonical string `json:"googleCanonical"`
				UserCanonical   string `json:"userCanonical"`
			} `json:"indexStatusResult"`
		} `json:"inspectionResult"`
	}
	if err := c.send(ctx, c.reader, "POST", "/v1/urlInspection/index:inspect", request, &resp); err != nil {
		return IndexStatus{}, err
	}
	result := resp.InspectionResult.IndexStatusResult
	status := IndexStatus{
		URL:             pageURL,
		Verdict:         result.Verdict,
		CoverageState:   result.CoverageState,
		RobotsTxtState:  result.RobotsTxtState,
		IndexingState:   result.IndexingState,
		PageFetchState:  result.PageFetchState,
		LastCrawlTime:   result.LastCrawlTime,
		GoogleCanonical: result.GoogleCanonical,
		UserCanonical:   result.UserCanonical,
		InspectionLink:  resp.InspectionResult.InspectionResultLink,
	}
	status.NextStep = nextStep(status)
	return status, nil
}

// nextStep sends a blocked page to be fixed first, because requesting indexing of a page Google
// cannot fetch or is told not to index changes nothing.
func nextStep(s IndexStatus) NextStep {
	if s.Verdict == verdictPass {
		return NextStepIndexed
	}
	blockedByRobots := s.RobotsTxtState == robotsDisallowed
	blockedByDirective := s.IndexingState != "" && s.IndexingState != indexingUnspecified && s.IndexingState != indexingAllowed
	fetchFailed := s.PageFetchState != "" && s.PageFetchState != pageFetchNeverAttempted && s.PageFetchState != pageFetchSuccessful
	if blockedByRobots || blockedByDirective || fetchFailed {
		return NextStepFixPage
	}
	return NextStepRequestIndexing
}
