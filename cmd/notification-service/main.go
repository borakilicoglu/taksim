package main

import (
	"net/http"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("notification-service", 8006))
	notifications := platform.NewTable()

	app.Handle(http.MethodPost, "/notifications", map[string]any{"post": map[string]any{"summary": "Send simulated notification"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		channel, _ := body["channel"].(string)
		if channel == "" {
			channel = "sms"
		}
		recipient, _ := body["recipient"].(string)
		message, _ := body["message"].(string)
		if recipient == "" || message == "" {
			return http.StatusBadRequest, map[string]string{"error": "recipient_message_required"}
		}
		notification := notifications.Create("ntf", map[string]any{
			"channel":   channel,
			"recipient": recipient,
			"message":   message,
			"status":    "sent",
		})
		return http.StatusCreated, notification
	})

	app.Handle(http.MethodGet, "/notifications", map[string]any{"get": map[string]any{"summary": "List notifications"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"notifications": notifications.List()}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
