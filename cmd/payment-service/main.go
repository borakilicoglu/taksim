package main

import (
	"math"
	"net/http"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("payment-service", 8005))
	payments := platform.NewTable()
	transactions := platform.NewTable()

	app.Handle(http.MethodPost, "/payments", map[string]any{"post": map[string]any{"summary": "Create mock payment"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		rideID, _ := body["ride_id"].(string)
		if rideID == "" {
			return http.StatusBadRequest, map[string]string{"error": "ride_id_required"}
		}
		distanceKM, ok := body["distance_km"].(float64)
		if !ok || distanceKM <= 0 {
			distanceKM = 1
		}
		amount := math.Round((35+distanceKM*12.5)*100) / 100
		payment := payments.Create("pay", map[string]any{
			"ride_id":  rideID,
			"amount":   amount,
			"currency": "TRY",
			"status":   "completed",
			"provider": "mock",
		})
		transaction := transactions.Create("txn", map[string]any{
			"payment_id": payment["id"],
			"amount":     amount,
			"status":     "captured",
		})
		platform.Events.Publish("payment.completed", app.Config.Name, map[string]any{
			"ride_id":        rideID,
			"payment_id":     payment["id"],
			"transaction_id": transaction["id"],
			"amount":         amount,
		})
		return http.StatusCreated, map[string]any{"payment": payment, "transaction": transaction}
	})

	app.Handle(http.MethodGet, "/payments", map[string]any{"get": map[string]any{"summary": "List payments"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"payments": payments.List(), "transactions": transactions.List()}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
