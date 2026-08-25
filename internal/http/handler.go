package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/example/schema-registry-service/internal/application"
	"github.com/example/schema-registry-service/internal/domain"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	svc     *application.Service
	started time.Time
}

func NewHandler(svc *application.Service) *Handler { return &Handler{svc: svc, started: time.Now()} }
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.health)
	mux.HandleFunc("/readyz", h.ready)
	mux.HandleFunc("/metrics", h.metrics)
	mux.HandleFunc("/v1/namespaces", h.namespaces)
	mux.HandleFunc("/v1/schemas", h.schemas)
	mux.HandleFunc("/v1/", h.versionRoutes)
	return logging(requestID(mux))
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, domain.ErrNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrInvalid) {
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
func decode(w http.ResponseWriter, r *http.Request, d any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(d); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON: " + err.Error()})
		return false
	}
	return true
}
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "uptime": time.Since(h.started).String()})
}
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (h *Handler) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(200)
	_, _ = w.Write([]byte("schema_registry_up 1\n"))
}
func (h *Handler) namespaces(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		out, err := h.svc.ListNamespaces(r.Context())
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 200, out)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	var req struct{ Name, Description string }
	if !decode(w, r, &req) {
		return
	}
	n, err := h.svc.CreateNamespace(r.Context(), domain.Namespace{Name: req.Name, Description: req.Description})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, n)
}
func (h *Handler) schemas(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 2 {
		if r.Method == http.MethodGet {
			out, err := h.svc.ListSchemas(r.Context(), r.URL.Query().Get("namespace"))
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 200, out)
			return
		}
		if r.Method == http.MethodPost {
			var req struct{ Namespace, Name, Type, Compatibility string }
			if !decode(w, r, &req) {
				return
			}
			s, err := h.svc.CreateSchema(r.Context(), domain.Schema{Namespace: req.Namespace, Name: req.Name, Type: domain.SchemaType(req.Type), Compatibility: domain.Compatibility(req.Compatibility)})
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 201, s)
			return
		}
		w.WriteHeader(405)
		return
	}
	if len(parts) < 4 {
		w.WriteHeader(404)
		return
	}
	ns, name := parts[2], parts[3]
	if len(parts) == 4 && r.Method == http.MethodGet {
		out, err := h.svc.GetSchema(r.Context(), ns, name)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 200, out)
		return
	}
	if len(parts) >= 5 && parts[4] == "versions" {
		h.versions(w, r, ns, name, parts[5:])
		return
	}
	w.WriteHeader(404)
}
func (h *Handler) versions(w http.ResponseWriter, r *http.Request, ns, name string, tail []string) {
	if len(tail) == 0 && r.Method == http.MethodGet {
		out, err := h.svc.Versions(r.Context(), ns, name)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 200, out)
		return
	}
	if len(tail) == 0 && r.Method == http.MethodPost {
		var req struct {
			Version    int                `json:"version"`
			Definition string             `json:"definition"`
			References []domain.Reference `json:"references"`
		}
		if !decode(w, r, &req) {
			return
		}
		v, err := h.svc.AddVersion(r.Context(), ns, name, domain.SchemaVersion{Version: req.Version, Definition: req.Definition, References: req.References})
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 201, v)
		return
	}
	if len(tail) < 1 {
		w.WriteHeader(404)
		return
	}
	n, err := strconv.Atoi(tail[0])
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid version"})
		return
	}
	if len(tail) == 1 && r.Method == http.MethodGet {
		v, err := h.svc.Version(r.Context(), ns, name, n)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 200, v)
		return
	}
	if len(tail) == 2 && r.Method == http.MethodPost {
		switch tail[1] {
		case "publish":
			v, err := h.svc.Publish(r.Context(), ns, name, n)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 200, v)
		case "deprecate":
			v, err := h.svc.Deprecate(r.Context(), ns, name, n)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 200, v)
		case "compatibility":
			var req struct {
				Definition string `json:"definition"`
			}
			if !decode(w, r, &req) {
				return
			}
			out, err := h.svc.CheckCompatibility(r.Context(), ns, name, n, req.Definition)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 200, out)
		case "validate":
			var req struct {
				Payload map[string]any `json:"payload"`
			}
			if !decode(w, r, &req) {
				return
			}
			out, err := h.svc.Validate(r.Context(), ns, name, n, req.Payload)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, 200, out)
		default:
			w.WriteHeader(404)
		}
		return
	}
	w.WriteHeader(405)
}
func (h *Handler) versionRoutes(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 || parts[0] != "v1" || parts[1] != "schemas" || parts[4] != "versions" {
		w.WriteHeader(404)
		return
	}
	h.versions(w, r, parts[2], parts[3], parts[5:])
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = strconv.FormatInt(time.Now().UnixNano(), 10)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { start := time.Now(); next.ServeHTTP(w, r); _ = start })
}
