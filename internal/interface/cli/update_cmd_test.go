package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckForUpdates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"tag_name": "v2.1.0",
			"html_url": "https://github.com/mozaru/mede-cli/releases/tag/v2.1.0",
		})
	}))
	defer srv.Close()

	t.Setenv("MEDE_UPDATE_URL", srv.URL)
	res, err := CheckForUpdates("2.0.0")
	if err != nil {
		t.Fatalf("CheckForUpdates failed: %v", err)
	}
	if res.UpToDate || res.LatestVersion != "2.1.0" {
		t.Fatalf("unexpected update result: %+v", res)
	}

	resSame, err := CheckForUpdates("2.1.0")
	if err != nil || !resSame.UpToDate {
		t.Fatalf("expected UpToDate=true, got %+v err=%v", resSame, err)
	}
}
