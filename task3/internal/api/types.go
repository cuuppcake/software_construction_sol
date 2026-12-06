package api

import "time"

const MaxFile = 4 << 20

type Submission struct {
	ID         string    `json:"submission_id"`
	Student    string    `json:"student_id"`
	Assignment string    `json:"assignment_id"`
	Artifact   string    `json:"artifact_id"`
	Name       string    `json:"filename"`
	Created    time.Time `json:"submitted_at"`
}

func (s Submission) Valid() bool {
	return ValidID(s.ID) && ValidID(s.Artifact) && !s.Created.IsZero() &&
		Label(s.Student) && Label(s.Assignment) && Label(s.Name)
}

type Report struct {
	Submission
	Status  string `json:"status"`
	Success bool   `json:"success"`
	Details string `json:"details"`
}

type Summary struct {
	Assignment string   `json:"assignment_id"`
	Total      int      `json:"total"`
	Passed     int      `json:"passed"`
	Pending    int      `json:"pending"`
	Offline    bool     `json:"analysis_offline,omitempty"`
	Failed     int      `json:"failed"`
	Reports    []Report `json:"reports"`
}

type Failure struct {
	Message    string `json:"error"`
	Submission string `json:"submission_id,omitempty"`
	Artifact   string `json:"artifact_id,omitempty"`
}

type Artifact struct {
	ID string `json:"artifact_id"`
}
