package platform

import (
	"strings"
	"testing"
	"time"
)

func TestMetricsRender(t *testing.T) {
	metrics := NewMetrics()
	metrics.Observe("GET", "/health", 200, 10*time.Millisecond)
	metrics.Increment("rides_created_total", 1)

	output := metrics.Render("ride-service")
	for _, expected := range []string{"request_count", "request_duration", "error_count", "rides_created_total"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected metrics output to contain %q: %s", expected, output)
		}
	}
}
