package gateway

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"vyshbuild/internal/api"
)

func (g *Gateway) submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, api.MaxFile+(64<<10))
	err := r.ParseMultipartForm(api.MaxFile)
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			api.Fail(w, 413, "превышен размер запроса")
			return
		}
		api.Fail(w, 400, "ожидается форма с файлом и данными сдачи")
		return
	}
	defer r.MultipartForm.RemoveAll()
	student := strings.TrimSpace(r.PostForm.Get("student_id"))
	assignment := strings.TrimSpace(r.PostForm.Get("assignment_id"))
	if !api.Label(student) || !api.Label(assignment) {
		api.Fail(w, 400, "укажите корректные student_id и assignment_id")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		api.Fail(w, 400, "приложите исходник в поле file")
		return
	}
	defer file.Close()
	if header.Size > api.MaxFile {
		api.Fail(w, 413, "файл больше 4 МиБ")
		return
	}
	if !api.Label(header.Filename) {
		api.Fail(w, 400, "некорректное имя файла")
		return
	}
	sub := api.Submission{ID: api.ID(), Student: student, Assignment: assignment, Name: header.Filename, Created: time.Now().UTC()}
	sub.Artifact, err = g.store.Save(r.Context(), file)
	if err != nil {
		api.Fail(w, api.Status(err), "не удалось подтвердить сохранение файла в Store")
		return
	}
	savedCtx := context.WithoutCancel(r.Context())
	pending := api.Report{Submission: sub, Status: "pending", Details: "результат анализа ещё не получен"}
	if _, err = g.journal.Save(savedCtx, pending); err != nil {
		log.Printf("регистрация сдачи submission_id=%s: %v", sub.ID, err)
		api.JSON(w, 500, api.Failure{Message: "файл сохранён, ошибка записи сдачи", Submission: sub.ID, Artifact: sub.Artifact})
		return
	}
	report, err := g.analysis.Build(r.Context(), sub)
	if err != nil {
		api.JSON(w, api.Status(err), api.Failure{Message: "файл сохранён, не удалось получить отчёт от Analyze", Submission: sub.ID, Artifact: sub.Artifact})
		return
	}
	if _, err = g.journal.Save(savedCtx, report); err != nil {
		log.Printf("запись результата в журнал submission_id=%s: %v", sub.ID, err)
		api.JSON(w, 500, api.Failure{Message: "отчёт готов, ошибка обновления журнала", Submission: sub.ID, Artifact: sub.Artifact})
		return
	}
	api.JSON(w, 201, report)
}
