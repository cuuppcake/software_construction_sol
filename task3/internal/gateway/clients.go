package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"time"
	"vyshbuild/internal/api"
)

type AnalysisClient struct{ client *api.Client }

func NewAnalysisClient(url string, timeout time.Duration) *AnalysisClient {
	return &AnalysisClient{client: api.NewClient(url, timeout)}
}

func (c *AnalysisClient) Build(ctx context.Context, sub api.Submission) (api.Report, error) {
	var report api.Report
	data, err := json.Marshal(sub)
	if err != nil {
		return report, err
	}
	err = c.client.Decode(ctx, "PUT", "/submissions/"+sub.ID+"/report", "application/json", bytes.NewReader(data), &report)
	return report, err
}

func (c *AnalysisClient) Get(ctx context.Context, id string) (api.Report, error) {
	var report api.Report
	err := c.client.Decode(ctx, "GET", "/submissions/"+id+"/report", "", nil, &report)
	return report, err
}

func (c *AnalysisClient) Summary(ctx context.Context, id string) (api.Summary, error) {
	var summary api.Summary
	err := c.client.Decode(ctx, "GET", "/assignments/"+url.PathEscape(id)+"/reports", "", nil, &summary)
	return summary, err
}
