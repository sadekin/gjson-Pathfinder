package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/tidwall/gjson"
)

var allowedOrigins = map[string]bool{}

type testRequest struct {
	JSON string `json:"json"`
	Path string `json:"path"`
}

type testResponse struct {
	Exists bool   `json:"exists"`
	Value  string `json:"value,omitempty"`
	Error  string `json:"error,omitempty"`
}

func Handler(w http.ResponseWriter, r *http.Request) {
	applyCORS(w, r)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		json.NewEncoder(w).Encode(testResponse{Error: "Failed to read request body"})
		return
	}

	var req testRequest
	if err := json.Unmarshal(body, &req); err != nil {
		json.NewEncoder(w).Encode(testResponse{Error: "Invalid JSON request: " + err.Error()})
		return
	}

	result := gjson.Get(req.JSON, req.Path)
	resp := testResponse{
		Exists: result.Exists(),
	}

	if result.Exists() {
		resp.Value = result.Raw
	}

	json.NewEncoder(w).Encode(resp)
}

func applyCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return
	}

	if len(allowedOrigins) > 0 && !allowedOrigins[origin] {
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "86400")
}
