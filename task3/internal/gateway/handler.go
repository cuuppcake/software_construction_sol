package gateway

import (
	_ "embed"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"vyshbuild/internal/api"
	"vyshbuild/internal/journal"
)

//go:embed summary.html
var htmlPage string
var page = template.Must(template.New("summary").Parse(htmlPage))

type Gateway struct {
	store    ArtifactWriter
	analysis Reports
	journal  *journal.Repository
}

func NewGateway(store ArtifactWriter, analysis Reports, repo *journal.Repository) *Gateway {
	return &Gateway{store: store, analysis: analysis, journal: repo}
}

func (g *Gateway) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", g.submit)
	mux.HandleFunc("GET /submissions/{id}/report", g.report)
	mux.HandleFunc("GET /assignments/{assignment}/reports", g.summary)
	mux.HandleFunc("GET /assignments/{assignment}/view", g.summary)
	mux.HandleFunc("GET /{$}", home)
	return mux
}

func home(w http.ResponseWriter, r *http.Request) {
	assignment := strings.TrimSpace(r.URL.Query().Get("assignment_id"))
	if assignment != "" {
		if !api.Label(assignment) {
			api.Fail(w, 400, "некорректное задание")
			return
		}
		http.Redirect(w, r, "/assignments/"+url.PathEscape(assignment)+"/view", 303)
		return
	}
	render(w, nil)
}

func (g *Gateway) report(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		api.Fail(w, 400, "некорректный идентификатор сдачи")
		return
	}
	report, err := g.getReport(r.Context(), id)
	if err != nil {
		writeReadError(w, err)
		return
	}
	api.JSON(w, 200, report)
}

func (g *Gateway) summary(w http.ResponseWriter, r *http.Request) {
	assignment := r.PathValue("assignment")
	if !api.Label(assignment) {
		api.Fail(w, 400, "некорректное задание")
		return
	}
	s, err := g.getSummary(r.Context(), assignment)
	if err != nil {
		writeReadError(w, err)
		return
	}
	if strings.HasSuffix(r.Pattern, "/view") {
		render(w, &s)
		return
	}
	api.JSON(w, 200, s)
}

func writeReadError(w http.ResponseWriter, err error) {
	code := api.Status(err)
	if code == 404 {
		api.Fail(w, 404, "отчёт не найден")
		return
	}
	api.Fail(w, code, "не удалось получить ответ от Analyze")
}

func render(w http.ResponseWriter, s *api.Summary) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page.Execute(w, s)
}
