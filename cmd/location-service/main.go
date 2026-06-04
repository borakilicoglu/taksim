package main

import (
	"math"
	"net/http"
	"sort"
	"strconv"

	"github.com/taksim/taksim/internal/platform"
)

func main() {
	app := platform.NewApp(platform.LoadConfig("location-service", 8003))
	driverLocations := platform.NewTable()

	app.Handle(http.MethodPost, "/drivers/online", map[string]any{"post": map[string]any{"summary": "Mark driver online"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		driverID, _ := body["driver_id"].(string)
		latitude, latOK := number(body["latitude"])
		longitude, lonOK := number(body["longitude"])
		if driverID == "" || !latOK || !lonOK {
			return http.StatusBadRequest, map[string]string{"error": "driver_id_latitude_longitude_required"}
		}
		row := driverLocations.Create("loc", map[string]any{
			"driver_id": driverID,
			"latitude":  latitude,
			"longitude": longitude,
			"online":    true,
		})
		app.Metrics.Set("active_drivers", float64(activeDrivers(driverLocations.List())))
		platform.Events.Publish("driver.online", app.Config.Name, map[string]any{"driver_id": driverID, "latitude": latitude, "longitude": longitude})
		return http.StatusCreated, row
	})

	app.Handle(http.MethodPost, "/drivers/offline", map[string]any{"post": map[string]any{"summary": "Mark driver offline"}}, func(r *http.Request) (int, any) {
		body, err := platform.DecodeJSON(r)
		if err != nil {
			return http.StatusBadRequest, map[string]string{"error": "invalid_json"}
		}
		driverID, _ := body["driver_id"].(string)
		for _, row := range driverLocations.List() {
			if row["driver_id"] == driverID {
				driverLocations.Update(row["id"].(string), map[string]any{"online": false})
			}
		}
		app.Metrics.Set("active_drivers", float64(activeDrivers(driverLocations.List())))
		platform.Events.Publish("driver.offline", app.Config.Name, map[string]any{"driver_id": driverID})
		return http.StatusOK, map[string]any{"driver_id": driverID, "online": false}
	})

	app.Handle(http.MethodGet, "/drivers/nearby", map[string]any{"get": map[string]any{"summary": "Find nearby drivers"}}, func(r *http.Request) (int, any) {
		latitude, _ := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
		longitude, _ := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil || limit <= 0 {
			limit = 5
		}
		rows := driverLocations.List()
		sort.Slice(rows, func(i int, j int) bool {
			return distance(rows[i], latitude, longitude) < distance(rows[j], latitude, longitude)
		})
		nearby := make([]map[string]any, 0, limit)
		for _, row := range rows {
			if online, _ := row["online"].(bool); online {
				nearby = append(nearby, row)
				if len(nearby) == limit {
					break
				}
			}
		}
		return http.StatusOK, map[string]any{"drivers": nearby}
	})

	if err := app.ListenAndServe(); err != nil {
		platform.Log("error", "service stopped", platform.LogFields{"service": app.Config.Name, "error": err.Error()})
	}
}

func number(value any) (float64, bool) {
	result, ok := value.(float64)
	return result, ok
}

func activeDrivers(rows []map[string]any) int {
	count := 0
	for _, row := range rows {
		if online, _ := row["online"].(bool); online {
			count++
		}
	}
	return count
}

func distance(row map[string]any, latitude float64, longitude float64) float64 {
	rowLatitude, _ := row["latitude"].(float64)
	rowLongitude, _ := row["longitude"].(float64)
	return math.Sqrt(math.Pow(rowLatitude-latitude, 2) + math.Pow(rowLongitude-longitude, 2))
}
