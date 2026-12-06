package gateway

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"vyshbuild/internal/api"
)

func (g *Gateway) getReport(ctx context.Context, id string) (api.Report, error) {
	local, err := g.journal.Get(ctx, id)
	if err == nil && local.Status != "pending" {
		return local, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return local, err
	}
	report, remoteErr := g.analysis.Get(ctx, id)
	if remoteErr != nil {
		if err == nil {
			return local, nil
		}
		return report, remoteErr
	}
	return g.journal.Save(ctx, report)
}

func (g *Gateway) getSummary(ctx context.Context, assignment string) (api.Summary, error) {
	local, err := g.journal.Summary(ctx, assignment)
	if err != nil {
		return local, err
	}
	remote, err := g.analysis.Summary(ctx, assignment)
	if err != nil {
		if code := api.Status(err); code != 503 && code != 504 {
			return local, err
		}
		local.Offline = true
		return local, nil
	}
	//добавляем старые отчёты и результаты, полученные после тайм-аута
	completed := make(map[string]bool, len(local.Reports))
	for _, r := range local.Reports {
		completed[r.ID] = r.Status != "pending"
	}
	for _, r := range remote.Reports {
		if completed[r.ID] {
			continue
		}
		if _, err := g.journal.Save(ctx, r); err != nil {
			log.Printf("обновление журнала submission_id=%s: %v", r.ID, err)
			return local, err
		}
	}
	return g.journal.Summary(ctx, assignment)
}
