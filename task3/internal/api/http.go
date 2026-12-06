package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"unicode"
)

func ID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func ValidID(s string) bool {
	_, err := hex.DecodeString(s)
	return len(s) == 32 && err == nil
}

func Label(s string) bool {
	if s == "" || len(s) > 200 || strings.TrimSpace(s) != s {
		return false
	}
	return strings.IndexFunc(s, unicode.IsControl) < 0 && !strings.ContainsAny(s, "/\\") && s != "." && s != ".."
}

func JSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}

func Fail(w http.ResponseWriter, code int, msg string) {
	JSON(w, code, Failure{Message: msg})
}
