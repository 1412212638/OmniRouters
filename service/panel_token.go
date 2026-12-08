package service

// The first release grants only personal dashboard operations. Every other
// route (including administrative and organization routes) is denied.
var panelRouteScopes = map[string]string{
	"GET /api/log/self":       "usage:read",
	"GET /api/log/self/stat":  "usage:read",
	"GET /api/token/":         "keys:read",
	"GET /api/token/:id":      "keys:read",
	"POST /api/token/":        "keys:write",
	"PUT /api/token/":         "keys:write",
	"DELETE /api/token/:id":   "keys:write",
	"POST /api/token/:id/key": "keys:reveal",
}

func PanelRouteScope(method, path string) string { return panelRouteScopes[method+" "+path] }
func ValidPanelScope(scope string) bool {
	for _, v := range panelRouteScopes {
		if scope == v {
			return true
		}
	}
	return false
}
