package httpapi

import (
	"net/http"
	"strings"
)

func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			typ := r.Header.Get("Content-Type")
			if !strings.HasPrefix(typ, "application/json") {
				http.Error(w, "application/json is required", http.StatusUnsupportedMediaType)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
