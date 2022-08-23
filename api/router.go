package api

import (
	"encoding/json"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/gorilla/mux"
	"net/http"
)

var router = mux.NewRouter()

func init() {
	router.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := writeError(w, http.StatusNotFound); err != nil {
			config.Logger.Errorw("failed to write error response",
				"error", err,
			)
		}
	})

	router.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := writeError(w, http.StatusMethodNotAllowed); err != nil {
			config.Logger.Errorw("failed to write error response",
				"error", err,
			)
		}
	})

	HandleJSON("/health", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, nil
	})
}

func HandleJSON(path string, f func(http.ResponseWriter, *http.Request) (any, error)) *mux.Route {
	return router.HandleFunc(path, handleJSON(f))
}

func HandleAuthJSON(token string, path string, f func(http.ResponseWriter, *http.Request) (any, error)) *mux.Route {
	r := router.NewRoute().Subrouter()
	r.Use(authMiddleware(token))
	return r.HandleFunc(path, handleJSON(f))
}

func handleJSON(f func(http.ResponseWriter, *http.Request) (any, error)) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var response map[string]any
		if data, err := f(w, r); err == nil {
			response = map[string]any{"ok": true, "data": data}
		} else {
			response = map[string]any{"ok": false, "error": err.Error()}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			config.Logger.Errorw("failed to encode json response",
				"error", err,
			)
		}
	}
}

func authMiddleware(token string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hToken := r.Header.Get("Token")
			if hToken == token {
				next.ServeHTTP(w, r)
			} else {
				if err := writeError(w, http.StatusForbidden); err != nil {
					config.Logger.Errorw("failed to write error response",
						"error", err,
					)
				}
			}
		})
	}
}

func writeError(w http.ResponseWriter, statusCode int) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(map[string]any{"ok": false, "code": statusCode, "error": http.StatusText(statusCode)})
}
