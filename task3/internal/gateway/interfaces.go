package gateway

import (
	"context"
	"io"
	"vyshbuild/internal/api"
)

type ArtifactWriter interface {
	Save(ctx context.Context, file io.Reader) (string, error)
}

type Reports interface {
	Build(ctx context.Context, sub api.Submission) (api.Report, error)
	Get(ctx context.Context, id string) (api.Report, error)
	Summary(ctx context.Context, assignment string) (api.Summary, error)
}
