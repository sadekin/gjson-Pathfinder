package pathpicker

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/tidwall/gjson"
)

//go:embed ui/*
var uiFiles embed.FS

// PickRequest represents the JSON request body for the /api/pick endpoint
type PickRequest struct {
	JSON    string  `json:"json"`
	Offset  int     `json:"offset"`
	Options Options `json:"options"`
}

// PickResponse represents the JSON response for the /api/pick endpoint
type PickResponse struct {
	Path         string            `json:"path"`
	Alternatives []PathAlternative `json:"alternatives"`
	Error        string            `json:"error,omitempty"`
}

// TestRequest represents the JSON request body for the /api/test endpoint
type TestRequest struct {
	JSON string `json:"json"`
	Path string `json:"path"`
}

// TestResponse represents the JSON response for the /api/test endpoint
type TestResponse struct {
	Exists bool   `json:"exists"`
	Value  string `json:"value,omitempty"`
	Error  string `json:"error,omitempty"`
}

// ServeHTTP starts an HTTP server on the specified address serving the PathPicker demo UI.
func ServeHTTP(addr string) error {
	// Serve static files from embedded filesystem
	http.Handle("/", http.FileServer(http.FS(uiFiles)))

	// API endpoint: Pick paths from offset
	http.HandleFunc("/api/pick", handlePick)

	// API endpoint: Test path with gjson
	http.HandleFunc("/api/test", handleTest)

	log.Printf("PathPicker demo server running at http://%s", addr)
	log.Printf("Open http://%s/ui/ in your browser", addr)

	return http.ListenAndServe(addr, nil)
}

// RunServer starts the demo server on localhost:8080
func RunServer() {
	if err := ServeHTTP("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}

// handlePick handles POST requests to /api/pick
func handlePick(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read and parse request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		json.NewEncoder(w).Encode(PickResponse{Error: "Failed to read request body"})
		return
	}

	var req PickRequest
	if err := json.Unmarshal(body, &req); err != nil {
		json.NewEncoder(w).Encode(PickResponse{Error: "Invalid JSON request: " + err.Error()})
		return
	}

	// Call PathPicker
	result, err := PickWithOptions(req.JSON, req.Offset, req.Options)
	if err != nil {
		json.NewEncoder(w).Encode(PickResponse{Error: err.Error()})
		return
	}

	// Build response
	resp := PickResponse{
		Path:         result.Path,
		Alternatives: result.Alternatives,
	}

	json.NewEncoder(w).Encode(resp)
}

// handleTest handles POST requests to /api/test
func handleTest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read and parse request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		json.NewEncoder(w).Encode(TestResponse{Error: "Failed to read request body"})
		return
	}

	var req TestRequest
	if err := json.Unmarshal(body, &req); err != nil {
		json.NewEncoder(w).Encode(TestResponse{Error: "Invalid JSON request: " + err.Error()})
		return
	}

	// Test path with gjson
	result := gjson.Get(req.JSON, req.Path)

	resp := TestResponse{
		Exists: result.Exists(),
	}

	if result.Exists() {
		// Get raw value as string for display
		resp.Value = result.Raw
	}

	json.NewEncoder(w).Encode(resp)
}

// Example creates a simple example program that can be run to start the server
func Example() {
	fmt.Println("Starting GJSON PathPicker demo server...")
	fmt.Println("Open http://localhost:8080/ui/ in your browser")
	RunServer()
}
