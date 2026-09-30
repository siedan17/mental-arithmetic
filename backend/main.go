// Command backend serves the mental arithmetic API and, if built, the React UI.
//
//	GET  /api/challenge  -> {"a": 12, "b": 7, "op": "*"}
//	POST /api/check      {"a": 12, "b": 7, "op": "*", "answer": 84} -> {"correct": true, "result": 84}
//
// Environment: PORT (default 8080), UI_DIR (default ../ui/dist).
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type checkRequest struct {
	Challenge
	Answer float64 `json:"answer"`
}

type checkResponse struct {
	Correct bool    `json:"correct"`
	Result  float64 `json:"result"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func challengeHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, NewChallenge())
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	var req checkRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	result, ok := req.Challenge.Result()
	if !ok {
		http.Error(w, "invalid challenge", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, checkResponse{Correct: IsCorrect(result, req.Answer), Result: result})
}

// newMux wires the API and, if uiDir exists, serves the built UI from it.
func newMux(uiDir string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/challenge", challengeHandler)
	mux.HandleFunc("POST /api/check", checkHandler)
	if info, err := os.Stat(uiDir); err == nil && info.IsDir() {
		mux.Handle("GET /", http.FileServer(http.Dir(uiDir)))
	}
	return mux
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := ":" + getenv("PORT", "8080")
	server := &http.Server{
		Addr:              addr,
		Handler:           newMux(getenv("UI_DIR", "../ui/dist")),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
