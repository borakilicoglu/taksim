package main

import (
	"net/http"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("ride-service", 8002))
	rides := platform.NewTable()
	rideEvents := platform.NewTable()

	recordRideEvent := func(rideID string, eventType string, payload map[string]any) {
		rideEvents.Create("rev", map[string]any{"ride_id": rideID, "event_type": eventType, "payload": payload})
		eventPayload := map[string]any{"ride_id": rideID}
		for key, value := range payload {
			eventPayload[key] = value
		}
		platform.Events.Publish(eventType, app.Config.Name, eventPayload)
	}

	app.Handle(http.MethodPost, "/rides", map[string]any{"post": map[string]any{"summary": "Request ride"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		passengerID, _ := body["passenger_id"].(string)
		if passengerID == "" || body["pickup"] == nil || body["dropoff"] == nil {
			return http.StatusBadRequest, map[string]string{"error": "passenger_id_pickup_dropoff_required"}
		}
		ride := rides.Create("rid", map[string]any{
			"passenger_id": passengerID,
			"pickup":       body["pickup"],
			"dropoff":      body["dropoff"],
			"status":       "requested",
		})
		app.Metrics.Increment("rides_created_total", 1)
		recordRideEvent(ride["id"].(string), "ride.requested", map[string]any{
			"passenger_id": passengerID,
			"pickup":       body["pickup"],
			"dropoff":      body["dropoff"],
		})
		return http.StatusCreated, ride
	})

	app.Handle(http.MethodGet, "/rides", map[string]any{"get": map[string]any{"summary": "List rides"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"rides": rides.List()}
	})

	app.Handle(http.MethodPatch, "/rides/status", map[string]any{"patch": map[string]any{"summary": "Transition ride"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		rideID, _ := body["ride_id"].(string)
		status, _ := body["status"].(string)
		if status != "accepted" && status != "started" && status != "completed" && status != "cancelled" {
			return http.StatusBadRequest, map[string]string{"error": "invalid_status"}
		}
		ride, ok := rides.Update(rideID, map[string]any{"status": status, "driver_id": body["driver_id"]})
		if !ok {
			return http.StatusNotFound, map[string]string{"error": "ride_not_found"}
		}
		if status == "accepted" || status == "started" || status == "completed" {
			recordRideEvent(rideID, "ride."+status, map[string]any{"driver_id": body["driver_id"]})
		}
		return http.StatusOK, ride
	})

	app.Handle(http.MethodGet, "/events", map[string]any{"get": map[string]any{"summary": "List ride events"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"ride_events": rideEvents.List(), "published_events": platform.Events.List()}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
