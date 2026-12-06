package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"vyshbuild/internal/journal"

	"vyshbuild/internal/analyze"
	"vyshbuild/internal/api"
	"vyshbuild/internal/gateway"
	"vyshbuild/internal/store"
)

type system struct {
	gateway, store, analyze *httptest.Server
	reportDB                string
}

func start(t *testing.T) *system {
	return startWithAnalysis(t, nil, 3*time.Second)
}

func startWithAnalysis(t *testing.T, wrap func(http.Handler) http.Handler, timeout time.Duration) *system {
	t.Helper()
	dir := t.TempDir()
	files, err := store.NewStorage(filepath.Join(dir, "files"))
	if err != nil {
		t.Fatal(err)
	}
	storage := httptest.NewServer(files.Handler())
	t.Cleanup(storage.Close)
	reportDB := filepath.Join(dir, "reports.db")
	repo, err := journal.NewRepository(reportDB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { repo.Close() })
	storeClient := store.NewClient(storage.URL, 2*time.Second)
	handler := analyze.NewService(repo, storeClient).Handler()
	if wrap != nil {
		handler = wrap(handler)
	}
	analysis := httptest.NewServer(handler)
	t.Cleanup(analysis.Close)
	reports := gateway.NewAnalysisClient(analysis.URL, timeout)
	ledger, err := journal.NewRepository(filepath.Join(dir, "submissions.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ledger.Close() })
	gatewayServer := httptest.NewServer(gateway.NewGateway(storeClient, reports, ledger).Handler())
	t.Cleanup(gatewayServer.Close)
	return &system{gateway: gatewayServer, store: storage, analyze: analysis, reportDB: reportDB}
}

func post(t *testing.T, url, name, content string, expected int, target any) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	writer.WriteField("student_id", "Наталья")
	writer.WriteField("assignment_id", "ДЗ-1")
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(part, content)
	writer.Close()
	res, err := http.Post(url+"/submissions", writer.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != expected {
		data, _ := io.ReadAll(res.Body)
		t.Fatalf("код %d, тело %s", res.StatusCode, data)
	}
	if err = json.NewDecoder(res.Body).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, url string) []byte {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("код %d", res.StatusCode)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSubmissionAndSummary(t *testing.T) {
	s := start(t)
	var good, bad api.Report
	const source = "package main\nfunc main(){}"
	post(t, s.gateway.URL, "main.go", source, 201, &good)
	post(t, s.gateway.URL, "empty.go", "", 201, &bad)
	if !good.Success || bad.Success || good.ID == bad.ID || bad.Details == "" {
		t.Fatal(good, bad)
	}
	if string(read(t, s.store.URL+"/artifacts/"+good.Artifact)) != source {
		t.Fatal("изменилось содержимое файла")
	}
	var saved api.Report
	if err := json.Unmarshal(read(t, s.gateway.URL+"/submissions/"+good.ID+"/report"), &saved); err != nil || saved.ID != good.ID {
		t.Fatal(err, saved)
	}
	path := s.gateway.URL + "/assignments/" + url.PathEscape("ДЗ-1")
	var summary api.Summary
	if err := json.Unmarshal(read(t, path+"/reports"), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 || summary.Reports[0].ID != bad.ID {
		t.Fatal(summary)
	}
	if !strings.Contains(string(read(t, path+"/view")), bad.Details) {
		t.Fatal("в журнале отсутствует причина")
	}
}

func TestStoreUnavailable(t *testing.T) {
	s := start(t)
	s.store.Close()
	var f api.Failure
	post(t, s.gateway.URL, "a.go", "", 503, &f)
	if f.Message == "" || f.Artifact != "" {
		t.Fatal(f)
	}
}

func TestAnalyzeUnavailableAfterSave(t *testing.T) {
	s := start(t)
	s.analyze.Close()
	var f api.Failure
	post(t, s.gateway.URL, "a.go", "hello", 503, &f)
	if !api.ValidID(f.Submission) || string(read(t, s.store.URL+"/artifacts/"+f.Artifact)) != "hello" {
		t.Fatal(f)
	}
	checkPending(t, s, f)
}

func checkPending(t *testing.T, s *system, f api.Failure) {
	t.Helper()
	var report api.Report
	if err := json.Unmarshal(read(t, s.gateway.URL+"/submissions/"+f.Submission+"/report"), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "pending" || report.ID != f.Submission || report.Student != "Наталья" || report.Created.IsZero() || report.Artifact != f.Artifact {
		t.Fatal(report)
	}
	path := s.gateway.URL + "/assignments/" + url.PathEscape("ДЗ-1")
	var summary api.Summary
	if err := json.Unmarshal(read(t, path+"/reports"), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Total != 1 || summary.Pending != 1 || summary.Failed != 0 || summary.Passed != 0 {
		t.Fatal(summary)
	}
	if !strings.Contains(string(read(t, path+"/view")), "Проверка не завершена") {
		t.Fatal("нет статуса в журнале")
	}
}

func TestAnalyzeTimeoutAfterSave(t *testing.T) {
	slow := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "PUT" {
				io.Copy(io.Discard, r.Body)
				<-r.Context().Done()
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	s := startWithAnalysis(t, slow, 200*time.Millisecond)
	var f api.Failure
	post(t, s.gateway.URL, "main.go", "source", 504, &f)
	if !api.ValidID(f.Submission) || !api.ValidID(f.Artifact) || string(read(t, s.store.URL+"/artifacts/"+f.Artifact)) != "source" {
		t.Fatal(f)
	}
	checkPending(t, s, f)
}

func TestRepeatedAnalysis(t *testing.T) {
	s := start(t)
	var report api.Report
	post(t, s.gateway.URL, "main.go", "package main\nfunc main(){}", 201, &report)
	for _, expected := range []int{200, 409} {
		sub := report.Submission
		if expected == 409 {
			sub.Student = "другой студент"
		}
		data, err := json.Marshal(sub)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest("PUT", s.analyze.URL+"/submissions/"+sub.ID+"/report", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != expected {
			t.Fatalf("код %d вместо %d", res.StatusCode, expected)
		}
	}
}

func TestReportWriteErrorIsLogged(t *testing.T) {
	s := start(t)
	db, err := sql.Open("sqlite", s.reportDB)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TRIGGER reject_report BEFORE INSERT ON reports BEGIN SELECT RAISE(FAIL,'test_write_failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	before := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(before) })
	var f api.Failure
	post(t, s.gateway.URL, "main.go", "package main", 500, &f)
	if !api.ValidID(f.Submission) || !strings.Contains(logs.String(), "submission_id="+f.Submission) || !strings.Contains(logs.String(), "test_write_failure") {
		t.Fatal("нет идентификатора сдачи или причины SQLite в логе")
	}
	checkPending(t, s, f)
}

func TestReportSavedBeforeTimeout(t *testing.T) {
	delayed := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "PUT" {
				next.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(httptest.NewRecorder(), r)
			<-r.Context().Done()
		})
	}
	s := startWithAnalysis(t, delayed, 300*time.Millisecond)
	var f api.Failure
	post(t, s.gateway.URL, "main.go", "package main\nfunc main(){}", 504, &f)
	path := s.gateway.URL + "/assignments/" + url.PathEscape("ДЗ-1") + "/reports"
	var summary api.Summary
	if err := json.Unmarshal(read(t, path), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Total != 1 || summary.Pending != 0 || summary.Passed != 1 || summary.Reports[0].ID != f.Submission {
		t.Fatal(summary)
	}
}
