package handlers

import (
	"net/http"
)

// HealthCheck responds with a simple OK payload to indicate server liveness.
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
