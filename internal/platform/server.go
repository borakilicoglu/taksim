package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handler func(*http.Request) (int, any)

type App struct {
	Config       Config
	Metrics      *Metrics
	mux          *http.ServeMux
	openAPIPaths map[string]any
}

func NewApp(config Config) *App {
	app := &App{
		Config:       config,
		Metrics:      NewMetrics(),
		mux:          http.NewServeMux(),
		openAPIPaths: map[string]any{},
	}
	app.routes()
	return app
}

func (a *App) routes() {
	a.Handle(http.MethodGet, "/health", map[string]any{"get": map[string]any{"summary": "Health check"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]string{"status": "ok"}
	})
	a.Handle(http.MethodGet, "/version", map[string]any{"get": map[string]any{"summary": "Service version"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"service": a.Config.Name, "version": a.Config.Version}
	})
	a.mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		body := a.Metrics.Render(a.Config.Name)
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
		a.Metrics.Observe(r.Method, r.URL.Path, http.StatusOK, time.Since(startedAt))
	})
	a.mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		a.writeJSON(w, r, http.StatusOK, OpenAPI(a.Config.Name, a.Config.Version, a.openAPIPaths), time.Now())
	})
}

func (a *App) Handle(method string, path string, openapi map[string]any, handler Handler) {
	if openapi != nil {
		a.openAPIPaths[path] = openapi
	}
	a.mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		if r.Method != method {
			a.writeJSON(w, r, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"}, startedAt)
			return
		}
		status, body := handler(r)
		a.writeJSON(w, r, status, body, startedAt)
	})
}

func (a *App) ListenAndServe() error {
	address := fmt.Sprintf("%s:%d", a.Config.Host, a.Config.Port)
	Log("info", "service starting", LogFields{"service": a.Config.Name, "address": address})
	return http.ListenAndServe(address, a.mux)
}

func (a *App) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any, startedAt time.Time) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		Log("error", "failed to encode response", LogFields{"service": a.Config.Name, "error": err.Error()})
	}
	duration := time.Since(startedAt)
	a.Metrics.Observe(r.Method, r.URL.Path, status, duration)
	Log("info", "request handled", LogFields{
		"service":          a.Config.Name,
		"method":           r.Method,
		"path":             r.URL.Path,
		"status":           status,
		"duration_seconds": duration.Seconds(),
		"traceparent":      r.Header.Get("traceparent"),
	})
}

func DecodeJSON(r *http.Request) (map[string]any, error) {
	if r.Body == nil {
		return map[string]any{}, nil
	}
	defer r.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	if body == nil {
		return map[string]any{}, nil
	}
	return body, nil
}
