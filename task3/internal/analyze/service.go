package analyze

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"vyshbuild/internal/api"
	"vyshbuild/internal/journal"
)

type ArtifactReader interface {
	Read(context.Context, string) ([]byte, error)
}

type Service struct {
	repo  *journal.Repository
	files ArtifactReader
}

func NewService(repo *journal.Repository, files ArtifactReader) *Service {
	return &Service{repo: repo, files: files}
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /submissions/{id}/report", s.build)
	mux.HandleFunc("GET /submissions/{id}/report", s.get)
	mux.HandleFunc("GET /assignments/{assignment}/reports", s.summary)
	return mux
}

func (s *Service) build(w http.ResponseWriter, r *http.Request) {
	var sub api.Submission
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&sub)
	if err != nil || sub.ID != r.PathValue("id") || !sub.Valid() {
		api.Fail(w, 400, "некорректные данные сдачи")
		return
	}
	previous, err := s.repo.Get(r.Context(), sub.ID)
	if err == nil {
		sendReport(w, previous, sub)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		api.Fail(w, 500, "не удалось прочитать сдачу")
		return
	}
	data, err := s.files.Read(r.Context(), sub.Artifact)
	if err != nil {
		api.Fail(w, api.Status(err), "не удалось получить артефакт из Store")
		return
	}
	ok, details := Check(sub.Name, data)
	status := "failed"
	if ok {
		status = "passed"
	}
	report, err := s.repo.Save(r.Context(), api.Report{Submission: sub, Status: status, Success: ok, Details: details})
	if err != nil {
		log.Printf("запись отчёта submission_id=%s: %v", sub.ID, err)
		api.Fail(w, 500, "не удалось сохранить отчёт")
		return
	}
	sendReport(w, report, sub)
}

func sendReport(w http.ResponseWriter, report api.Report, sub api.Submission) {
	sub.Created = sub.Created.UTC()
	saved := report.Submission
	saved.Created = saved.Created.UTC()
	if saved != sub {
		api.Fail(w, 409, "идентификатор уже занят другой сдачей")
		return
	}
	api.JSON(w, 200, report)
}

func (s *Service) get(w http.ResponseWriter, r *http.Request) {
	report, err := s.repo.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		api.Fail(w, 404, "отчёт не найден")
		return
	}
	if err != nil {
		api.Fail(w, 500, "не удалось прочитать отчёт")
		return
	}
	api.JSON(w, 200, report)
}

func (s *Service) summary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.repo.Summary(r.Context(), r.PathValue("assignment"))
	if err != nil {
		api.Fail(w, 500, "не удалось прочитать сводку")
		return
	}
	api.JSON(w, 200, summary)
}
