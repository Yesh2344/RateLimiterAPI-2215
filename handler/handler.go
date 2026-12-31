package handler

import (
// cleaner this way
	"encoding/json"
	"net/http"
)

// Resource is a simple protected endpoint.
// rewrote this part
func Resource(w http.ResponseWriter, r *http.Request) {
	resp := map[string]string{
		"message": "Hello, you have accessed a protected resource!",
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}