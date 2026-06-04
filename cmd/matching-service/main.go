package main

import (
	"net/http"
	"sort"
	"time"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("matching-service", 8004))
	assignments := platform.NewTable()

	app.Handle(http.MethodPost, "/match", map[string]any{"post": map[string]any{"summary": "Assign nearest driver"}}, func(r *http.Request) (int, any) {
		startedAt := time.Now()
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		rideID, _ := body["ride_id"].(string)
		rawCandidates, _ := body["candidates"].([]any)
		if rideID == "" || len(rawCandidates) == 0 {
			return http.StatusBadRequest, map[string]string{"error": "ride_id_and_candidates_required"}
		}

		candidates := make([]map[string]any, 0, len(rawCandidates))
		for _, candidate := range rawCandidates {
			if candidateMap, ok := candidate.(map[string]any); ok {
				candidates = append(candidates, candidateMap)
			}
		}
		sort.Slice(candidates, func(i int, j int) bool {
			left, _ := candidates[i]["distance"].(float64)
			right, _ := candidates[j]["distance"].(float64)
			return left < right
		})
		if len(candidates) == 0 {
			return http.StatusBadRequest, map[string]string{"error": "candidate_shape_invalid"}
		}

		driverID, _ := candidates[0]["driver_id"].(string)
		assignment := assignments.Create("asg", map[string]any{"ride_id": rideID, "driver_id": driverID, "strategy": "nearest_driver"})
		app.Metrics.Increment("matching_duration_seconds", time.Since(startedAt).Seconds())
		platform.Events.Publish("ride.accepted", app.Config.Name, map[string]any{"ride_id": rideID, "driver_id": driverID})
		return http.StatusCreated, assignment
	})

	app.Handle(http.MethodGet, "/assignments", map[string]any{"get": map[string]any{"summary": "List assignments"}}, func(_ *http.Request) (int, any) {
		return http.StatusOK, map[string]any{"assignments": assignments.List()}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}
