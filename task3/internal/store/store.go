package store

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"vyshbuild/internal/api"
)

type Storage struct{ dir string }

func NewStorage(dir string) (*Storage, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Storage{dir: dir}, nil
}

func (s *Storage) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", s.save)
	mux.HandleFunc("GET /artifacts/{id}", s.open)
	return mux
}

func (s *Storage) save(w http.ResponseWriter, r *http.Request) {
	f, err := os.CreateTemp(s.dir, "upload-*")
	if err != nil {
		api.Fail(w, 500, "не удалось создать файл")
		return
	}
	defer os.Remove(f.Name())
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, api.MaxFile))
	closeErr := f.Close()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		api.Fail(w, 413, "файл больше 4 МиБ")
		return
	}
	if err != nil || closeErr != nil {
		api.Fail(w, 500, "не удалось записать файл")
		return
	}
	id := api.ID()
	if err = os.Rename(f.Name(), filepath.Join(s.dir, id)); err != nil {
		api.Fail(w, 500, "не удалось сохранить файл")
		return
	}
	api.JSON(w, 201, api.Artifact{ID: id})
}

func (s *Storage) open(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		api.Fail(w, 400, "некорректный идентификатор файла")
		return
	}
	f, err := os.Open(filepath.Join(s.dir, id))
	if errors.Is(err, os.ErrNotExist) {
		api.Fail(w, 404, "файл не найден")
		return
	}
	if err != nil {
		api.Fail(w, 500, "не удалось открыть файл")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, id, time.Time{}, f)
}
