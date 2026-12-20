package orders

import (
	"errors"
	"net/http"

	"vyshmarket/internal/api"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) http.Handler {
	h := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("GET /orders/{id}/status", h.status)
	return api.WithUser(mux)
}

type orderResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func response(o *Order) orderResponse {
	return orderResponse{ID: o.ID(), UserID: o.UserID(), Amount: o.Amount(), Description: o.Description(), Status: o.Status()}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if !api.Decode(w, r, &input) {
		return
	}
	order, err := h.service.Create(r.Context(), r.Header.Get("X-User-ID"), input.Amount, input.Description)
	if errors.Is(err, ErrInvalid) {
		api.Error(w, 400, err.Error())
		return
	}
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.JSON(w, 201, response(order))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.List(r.Context(), r.Header.Get("X-User-ID"))
	if err != nil {
		api.Internal(w, err)
		return
	}
	result := make([]orderResponse, 0, len(list))
	for _, order := range list {
		result = append(result, response(order))
	}
	api.JSON(w, 200, result)
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	status, err := h.service.Status(r.Context(), r.Header.Get("X-User-ID"), r.PathValue("id"))
	if errors.Is(err, ErrMissing) {
		api.Error(w, 404, err.Error())
		return
	}
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.JSON(w, 200, map[string]string{"status": status})
}
