package main

import (
	"net/http"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("api-gateway", 8000))

	app.Handle(http.MethodGet, "/routes", map[string]any{"get": map[string]any{"summary": "List gateway routes"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{
			"business_logic": false,
			"routes": map[string]string{
				"/auth/*":          "auth-service",
				"/rides/*":         "ride-service",
				"/locations/*":     "location-service",
				"/matching/*":      "matching-service",
				"/payments/*":      "payment-service",
				"/notifications/*": "notification-service",
			},
		}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
