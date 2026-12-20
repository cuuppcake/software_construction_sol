package payments

import (
	"errors"
	"net/http"

	"vyshmarket/internal/api"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) http.Handler {
	h := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.create)
	mux.HandleFunc("POST /accounts/top-ups", h.topUp)
	mux.HandleFunc("GET /accounts/balance", h.balance)
	return api.WithUser(mux)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	account, err := h.service.Create(r.Context(), r.Header.Get("X-User-ID"))
	respond(w, 201, account, err)
}

func (h *Handler) topUp(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Amount int64 `json:"amount"`
	}
	if !api.Decode(w, r, &input) {
		return
	}
	account, err := h.service.TopUp(r.Context(), r.Header.Get("X-User-ID"), input.Amount)
	respond(w, 200, account, err)
}

func (h *Handler) balance(w http.ResponseWriter, r *http.Request) {
	account, err := h.service.Balance(r.Context(), r.Header.Get("X-User-ID"))
	respond(w, 200, account, err)
}

func respond(w http.ResponseWriter, status int, account *Account, err error) {
	switch {
	case err == nil:
		api.JSON(w, status, struct {
			UserID  string `json:"user_id"`
			Balance int64  `json:"balance"`
		}{account.UserID(), account.Balance()})
	case errors.Is(err, ErrExists):
		api.Error(w, 409, err.Error())
	case errors.Is(err, ErrMissing):
		api.Error(w, 404, err.Error())
	case errors.Is(err, ErrAmount), errors.Is(err, ErrOverflow), errors.Is(err, ErrUser):
		api.Error(w, 400, err.Error())
	default:
		api.Internal(w, err)
	}
}
