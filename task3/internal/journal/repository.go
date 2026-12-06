package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	_ "modernc.org/sqlite"
	"vyshbuild/internal/api"
)

type Repository struct{ db *sql.DB }

func NewRepository(path string) (*Repository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS reports (
 id TEXT PRIMARY KEY, assignment TEXT NOT NULL, created TEXT NOT NULL, body BLOB NOT NULL
 ); CREATE INDEX IF NOT EXISTS reports_assignment ON reports(assignment,created,id)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Repository{db: db}, nil
}

func (repo *Repository) Close() error { return repo.db.Close() }

func (repo *Repository) Get(ctx context.Context, id string) (api.Report, error) {
	var data []byte
	var report api.Report
	err := repo.db.QueryRowContext(ctx, "SELECT body FROM reports WHERE id=?", id).Scan(&data)
	if err != nil {
		return report, err
	}
	err = json.Unmarshal(data, &report)
	return report, err
}

func (repo *Repository) Save(ctx context.Context, report api.Report) (api.Report, error) {
	data, err := json.Marshal(report)
	if err != nil {
		return api.Report{}, err
	}
	const insert = `INSERT INTO reports(id,assignment,created,body) VALUES(?,?,?,?)
 ON CONFLICT(id) DO UPDATE SET body=excluded.body
 WHERE json_extract(CAST(reports.body AS TEXT),'$.status')='pending'
 AND json_extract(CAST(excluded.body AS TEXT),'$.status')<>'pending'`
	_, err = repo.db.ExecContext(ctx, insert, report.ID, report.Assignment, report.Created.UTC().Format("2006-01-02T15:04:05.000000000Z"), data)
	if err != nil {
		return api.Report{}, err
	}
	return repo.Get(ctx, report.ID)
}

func (repo *Repository) Summary(ctx context.Context, assignment string) (api.Summary, error) {
	s := api.Summary{Assignment: assignment, Reports: []api.Report{}}
	rows, err := repo.db.QueryContext(ctx, "SELECT body FROM reports WHERE assignment=? ORDER BY created DESC,id", assignment)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return s, err
		}
		var report api.Report
		if err := json.Unmarshal(data, &report); err != nil {
			return s, err
		}
		s.Reports = append(s.Reports, report)
		if report.Status == "pending" {
			s.Pending++
		} else if report.Success {
			s.Passed++
		}
	}
	s.Total = len(s.Reports)
	s.Failed = s.Total - s.Passed - s.Pending
	return s, rows.Err()
}
