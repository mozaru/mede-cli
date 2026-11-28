package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMedeWebHandler(t *testing.T) {
	staticDir := t.TempDir()
	dataDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<h1>Home</h1>"), 0o644)
	_ = os.WriteFile(filepath.Join(staticDir, "manual.html"), []byte("<h1>Manual</h1>"), 0o644)
	_ = os.WriteFile(filepath.Join(staticDir, "app.css"), []byte("body{}"), 0o644)

	h := newWebHandler(staticDir, dataDir)

	// /healthz
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("healthz unexpected: %d %q", rec.Code, rec.Body.String())
	}

	// /api/download-leads GET -> 405
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/download-leads", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}

	// /api/download-leads invalid JSON -> 400
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/download-leads", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	// /api/download-leads valid POST -> 200 + writes file
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/download-leads", strings.NewReader(`{"name":"Ana","email":"ana@11tech.com.br","platform":"windows"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, "download-leads.jsonl"))
	if err != nil || !strings.Contains(string(raw), "ana@11tech.com.br") {
		t.Fatalf("expected lead saved, got %q err=%v", string(raw), err)
	}

	// Static & .html fallback
	for _, path := range []string{"/", "/app.css", "/manual"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", path, rec.Code)
		}
	}
}
