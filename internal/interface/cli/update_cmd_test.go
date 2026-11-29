package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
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

	resNewer, err := CheckForUpdates("2.2.0")
	if err != nil || !resNewer.UpToDate {
		t.Fatalf("expected UpToDate=true for newer local version, got %+v err=%v", resNewer, err)
	}
}

func buildTestArchive(t *testing.T, goos string, payload []byte) (assetName string, archiveBytes []byte) {
	t.Helper()
	binName := "mede-cli"
	ext := ".tar.gz"
	if goos == "windows" {
		binName = "mede-cli.exe"
		ext = ".zip"
	}
	assetName = fmt.Sprintf("mede-cli_2.1.0_%s_%s%s", goos, runtime.GOARCH, ext)

	var buf bytes.Buffer
	if goos == "windows" {
		zw := zip.NewWriter(&buf)
		fw, err := zw.Create(binName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return assetName, buf.Bytes()
	}

	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{
		Name: binName,
		Mode: 0o755,
		Size: int64(len(payload)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return assetName, buf.Bytes()
}

func TestSelfUpdate(t *testing.T) {
	expectedBin := []byte("mede-cli-v2.1.0-binary")
	assetName, archiveBytes := buildTestArchive(t, runtime.GOOS, expectedBin)
	sum := sha256.Sum256(archiveBytes)
	checksumLine := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), assetName)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/download/" + assetName:
			_, _ = w.Write(archiveBytes)
		case "/download/SHA256SUMS":
			_, _ = w.Write([]byte(checksumLine))
		default:
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v2.1.0",
				HTMLURL: "https://github.com/mozaru/mede-cli/releases/tag/v2.1.0",
				Assets: []releaseAsset{
					{Name: assetName, BrowserDownloadURL: srv.URL + "/download/" + assetName},
					{Name: "SHA256SUMS", BrowserDownloadURL: srv.URL + "/download/SHA256SUMS"},
				},
			})
		}
	}))
	defer srv.Close()

	t.Setenv("MEDE_UPDATE_URL", srv.URL+"/latest")

	tmpDir := t.TempDir()
	targetExe := filepath.Join(tmpDir, "mede-cli")
	if runtime.GOOS == "windows" {
		targetExe += ".exe"
	}
	if err := os.WriteFile(targetExe, []byte("old-v2.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := SelfUpdate("2.0.0", targetExe, false)
	if err != nil {
		t.Fatalf("SelfUpdate failed: %v", err)
	}
	if !res.Updated || res.NewVersion != "2.1.0" {
		t.Fatalf("unexpected SelfUpdateResult: %+v", res)
	}
	got, err := os.ReadFile(targetExe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(expectedBin) {
		t.Fatalf("expected binary %q, got %q", expectedBin, got)
	}

	// Also exercise extractBinaryFromArchive for the opposite OS archive format (.tar.gz / .zip)
	otherOS := "linux"
	if runtime.GOOS == "linux" {
		otherOS = "windows"
	}
	otherName, otherArchive := buildTestArchive(t, otherOS, []byte("other-os-bin"))
	gotOther, err := extractBinaryFromArchive(otherArchive, otherName, otherOS)
	if err != nil || string(gotOther) != "other-os-bin" {
		t.Fatalf("extractBinaryFromArchive(%s) failed: got=%q err=%v", otherOS, gotOther, err)
	}
}

func TestSelfUpdateFromSHA256SUMSRawBinary(t *testing.T) {
	expectedBin := []byte("raw-binary-v2.1.0")
	sum := sha256.Sum256(expectedBin)
	rawExt := ""
	if runtime.GOOS == "windows" {
		rawExt = ".exe"
	}
	assetName := "mede-cli-2.1.0-" + runtime.GOOS + "-" + runtime.GOARCH + rawExt
	checksumLine := hex.EncodeToString(sum[:]) + "  " + assetName + "\n"

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downloads/SHA256SUMS":
			_, _ = w.Write([]byte(checksumLine))
		case "/downloads/" + assetName:
			_, _ = w.Write(expectedBin)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv("MEDE_UPDATE_URL", srv.URL+"/downloads/SHA256SUMS")

	tmpDir := t.TempDir()
	targetExe := filepath.Join(tmpDir, "mede-cli"+rawExt)
	if err := os.WriteFile(targetExe, []byte("old-v2.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := SelfUpdate("2.0.0", targetExe, false)
	if err != nil {
		t.Fatalf("SelfUpdate from SHA256SUMS failed: %v", err)
	}
	if !res.Updated || res.NewVersion != "2.1.0" {
		t.Fatalf("unexpected SelfUpdateResult: %+v", res)
	}
	got, err := os.ReadFile(targetExe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(expectedBin) {
		t.Fatalf("expected raw binary %q, got %q", expectedBin, got)
	}
}
