package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChallengeEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux("").ServeHTTP(rec, httptest.NewRequest("GET", "/api/challenge", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var c Challenge
	if err := json.NewDecoder(rec.Body).Decode(&c); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Result(); !ok {
		t.Errorf("invalid challenge %+v", c)
	}
}

func TestCheckEndpoint(t *testing.T) {
	tests := []struct {
		body   string
		status int
		want   checkResponse
	}{
		{`{"a":12,"b":7,"op":"*","answer":84}`, 200, checkResponse{true, 84}},
		{`{"a":12,"b":7,"op":"*","answer":70}`, 200, checkResponse{false, 84}},
		{`{"a":1,"b":0,"op":":","answer":1}`, 400, checkResponse{}},
		{`{"a":1,"b":2,"op":"^","answer":1}`, 400, checkResponse{}},
		{`not json`, 400, checkResponse{}},
	}
	mux := newMux("")
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/check", strings.NewReader(tt.body)))
		if rec.Code != tt.status {
			t.Errorf("%s: status %d, want %d", tt.body, rec.Code, tt.status)
			continue
		}
		if tt.status != 200 {
			continue
		}
		var got checkResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.body, got, tt.want)
		}
	}
}

func TestWrongMethod(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux("").ServeHTTP(rec, httptest.NewRequest("GET", "/api/check", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", rec.Code)
	}
}

func TestServesUI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>ui</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	newMux(dir).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<h1>ui</h1>") {
		t.Errorf("status %d, body %q", rec.Code, rec.Body.String())
	}
}
