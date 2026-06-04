package main

import (
	"net/http"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("auth-service", 8001))
	users := platform.NewTable()
	sessions := platform.NewTable()

	app.Handle(http.MethodPost, "/register", map[string]any{"post": map[string]any{"summary": "Register identity"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		email, _ := body["email"].(string)
		role, _ := body["role"].(string)
		if role == "" {
			role = "passenger"
		}
		if email == "" {
			return http.StatusBadRequest, map[string]string{"error": "email_required"}
		}
		return http.StatusCreated, users.Create("usr", map[string]any{"email": email, "role": role})
	})

	app.Handle(http.MethodPost, "/login", map[string]any{"post": map[string]any{"summary": "Create session"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		email, _ := body["email"].(string)
		for _, user := range users.List() {
			if user["email"] == email {
				session := sessions.Create("ses", map[string]any{
					"user_id": user["id"],
					"token":   "mock-jwt-" + platform.NewID("tok"),
				})
				return http.StatusCreated, session
			}
		}
		return http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"}
	})

	app.Handle(http.MethodGet, "/users", map[string]any{"get": map[string]any{"summary": "List auth-owned users"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"users": users.List()}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
