package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"vyshmarket/internal/api"
)

func NewProxy(orders, payments string) http.Handler {
	mux := http.NewServeMux()
	route(mux, "/orders", orders)
	route(mux, "/accounts", payments)
	return mux
}

func route(mux *http.ServeMux, path, host string) {
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: host})
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		api.Error(w, 502, "сервис временно недоступен")
	}
	mux.Handle(path, proxy)
	mux.Handle(path+"/", proxy)
}
