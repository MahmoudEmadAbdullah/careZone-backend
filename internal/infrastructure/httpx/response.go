package httpx

import "net/http"

// WriteOK wraps the payload with `success: true` and serializes it.
// Use this from every successful handler so the response shape stays uniform.
func WriteOK(w http.ResponseWriter, status int, payload map[string]any) {
	if payload == nil {
		payload = map[string]any{}
	}
	if _, has := payload["success"]; !has {
		payload["success"] = true
	}
	writeJSON(w, status, payload)
}
