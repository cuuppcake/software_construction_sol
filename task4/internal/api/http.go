package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

func Internal(w http.ResponseWriter, err error) {
	log.Print(err)
	Error(w, 500, "внутренняя ошибка сервиса")
}

func Decode(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil || decoder.Decode(new(any)) != io.EOF {
		Error(w, 400, "проверьте тело запроса")
		return false
	}
	return true
}

func WithUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if user == "" {
			Error(w, 400, "укажите X-User-ID")
			return
		}
		r.Header.Set("X-User-ID", user)
		next.ServeHTTP(w, r)
	})
}
