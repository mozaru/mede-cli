package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type downloadLead struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Platform  string `json:"platform"`
	CreatedAt string `json:"createdAt"`
}

func newWebHandler(staticDir, dataDir string) http.Handler {
	_ = os.MkdirAll(dataDir, 0o755)
	leadsFile := filepath.Join(dataDir, "download-leads.jsonl")
	var mu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/api/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		sumsPath := filepath.Join(staticDir, "downloads", "SHA256SUMS")
		raw, err := os.ReadFile(sumsPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		scheme := "https"
		if r.TLS == nil && strings.HasPrefix(r.Host, "127.0.0.1") || strings.HasPrefix(r.Host, "localhost") {
			scheme = "http"
		}
		if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
			scheme = proto
		}
		baseURL := scheme + "://" + r.Host + "/downloads"
		if r.Host == "" {
			baseURL = "https://mede.11tech.com.br/downloads"
		}
		type asset struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		}
		var assets []asset
		version := ""
		for _, line := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			name := strings.TrimPrefix(fields[1], "*")
			if !strings.HasPrefix(name, "mede-cli-") {
				continue
			}
			if version == "" {
				rest := strings.TrimPrefix(name, "mede-cli-")
				if parts := strings.SplitN(rest, "-", 2); len(parts) == 2 && parts[0] != "" {
					version = parts[0]
				}
			}
			assets = append(assets, asset{Name: name, BrowserDownloadURL: baseURL + "/" + name})
		}
		if version == "" {
			http.NotFound(w, r)
			return
		}
		assets = append(assets, asset{Name: "SHA256SUMS", BrowserDownloadURL: baseURL + "/SHA256SUMS"})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v" + strings.TrimPrefix(version, "v"),
			"html_url": "https://mede.11tech.com.br/download",
			"assets":   assets,
		})
	})

	mux.HandleFunc("/api/download-leads", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Platform string `json:"platform"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(body.Name)
		email := strings.TrimSpace(body.Email)
		if name != "" || email != "" {
			lead := downloadLead{
				Name:      name,
				Email:     email,
				Platform:  strings.TrimSpace(body.Platform),
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			}
			line, _ := json.Marshal(lead)
			mu.Lock()
			f, err := os.OpenFile(leadsFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
			if err == nil {
				_, _ = f.Write(append(line, '\n'))
				_ = f.Close()
			}
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean(r.URL.Path)
		target := filepath.Join(staticDir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		if info, err := os.Stat(filepath.Join(target, "index.html")); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		if _, err := os.Stat(target + ".html"); err == nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = filepath.ToSlash(clean) + ".html"
			fs.ServeHTTP(w, r2)
			return
		}
		fs.ServeHTTP(w, r)
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./wwwroot"
	}
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newWebHandler(staticDir, dataDir),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("mede-web listening on :%s serving %s", port, staticDir)
	log.Fatal(srv.ListenAndServe())
}
