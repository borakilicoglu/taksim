package platform

func OpenAPI(serviceName string, version string, paths map[string]any) map[string]any {
	documentPaths := map[string]any{
		"/health":  map[string]any{"get": map[string]any{"summary": "Health check"}},
		"/version": map[string]any{"get": map[string]any{"summary": "Service version"}},
		"/metrics": map[string]any{"get": map[string]any{"summary": "Prometheus metrics"}},
	}
	for path, value := range paths {
		documentPaths[path] = value
	}
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "Taksim " + serviceName,
			"version": version,
		},
		"paths": documentPaths,
	}
}
