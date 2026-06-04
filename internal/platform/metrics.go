package platform

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type metricKey struct {
	Method string
	Path   string
}

type Metrics struct {
	mu                 sync.Mutex
	requestCount       map[metricKey]int
	errorCount         map[metricKey]int
	requestDurationSum map[metricKey]float64
	custom             map[string]float64
}

func NewMetrics() *Metrics {
	return &Metrics{
		requestCount:       map[metricKey]int{},
		errorCount:         map[metricKey]int{},
		requestDurationSum: map[metricKey]float64{},
		custom:             map[string]float64{},
	}
}

func (m *Metrics) Observe(method string, path string, status int, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := metricKey{Method: method, Path: path}
	m.requestCount[key]++
	m.requestDurationSum[key] += duration.Seconds()
	if status >= 500 {
		m.errorCount[key]++
	}
}

func (m *Metrics) Increment(name string, amount float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.custom[name] += amount
}

func (m *Metrics) Set(name string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.custom[name] = value
}

func (m *Metrics) Render(serviceName string) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var builder strings.Builder
	builder.WriteString("# HELP request_count Total HTTP requests.\n# TYPE request_count counter\n")
	for _, key := range sortedKeys(m.requestCount) {
		builder.WriteString(fmt.Sprintf("request_count{service=%q,method=%q,path=%q} %d\n", serviceName, key.Method, key.Path, m.requestCount[key]))
	}
	builder.WriteString("# HELP request_duration Request duration sum in seconds.\n# TYPE request_duration counter\n")
	for _, key := range sortedKeys(m.requestDurationSum) {
		builder.WriteString(fmt.Sprintf("request_duration{service=%q,method=%q,path=%q} %.6f\n", serviceName, key.Method, key.Path, m.requestDurationSum[key]))
	}
	builder.WriteString("# HELP error_count Total HTTP 5xx responses.\n# TYPE error_count counter\n")
	for _, key := range sortedKeys(m.errorCount) {
		builder.WriteString(fmt.Sprintf("error_count{service=%q,method=%q,path=%q} %d\n", serviceName, key.Method, key.Path, m.errorCount[key]))
	}

	customNames := make([]string, 0, len(m.custom))
	for name := range m.custom {
		customNames = append(customNames, name)
	}
	sort.Strings(customNames)
	for _, name := range customNames {
		builder.WriteString(fmt.Sprintf("%s{service=%q} %.6f\n", name, serviceName, m.custom[name]))
	}
	return builder.String()
}

func sortedKeys[T any](values map[metricKey]T) []metricKey {
	keys := make([]metricKey, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i int, j int) bool {
		if keys[i].Path == keys[j].Path {
			return keys[i].Method < keys[j].Method
		}
		return keys[i].Path < keys[j].Path
	})
	return keys
}
