package handler

import (
	"encoding/json"
	"io"
	"net/http"

	pathfinder "github.com/sadekin/gjson-Pathfinder"
)

var allowedOrigins = map[string]bool{}

type findRequest struct {
	JSON    string             `json:"json"`
	Offset  int                `json:"offset"`
	Options pathfinder.Options `json:"options"`
}

type findResponse struct {
	Path         string                      `json:"path"`
	Alternatives []pathfinder.PathAlternative `json:"alternatives"`
	Error        string                      `json:"error,omitempty"`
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
		json.NewEncoder(w).Encode(findResponse{Error: "Failed to read request body"})
		return
	}

	var req findRequest
	if err := json.Unmarshal(body, &req); err != nil {
		json.NewEncoder(w).Encode(findResponse{Error: "Invalid JSON request: " + err.Error()})
		return
	}

	result, err := pathfinder.FindWithOptions(req.JSON, req.Offset, req.Options)
	if err != nil {
		json.NewEncoder(w).Encode(findResponse{Error: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(findResponse{
		Path:         result.Path,
		Alternatives: result.Alternatives,
	})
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
