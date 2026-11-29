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
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	TagName string         `json:"tag_name"`
	HTMLURL string         `json:"html_url"`
	Assets  []releaseAsset `json:"assets"`
}

type UpdateCheckResult struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	UpToDate       bool   `json:"upToDate"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
}

type SelfUpdateResult struct {
	PreviousVersion string `json:"previousVersion"`
	NewVersion      string `json:"newVersion"`
	Updated         bool   `json:"updated"`
	BinaryPath      string `json:"binaryPath,omitempty"`
	AssetName       string `json:"assetName,omitempty"`
	ReleaseURL      string `json:"releaseUrl,omitempty"`
}

func resolveUpdateURL() string {
	if u := strings.TrimSpace(os.Getenv("MEDE_UPDATE_URL")); u != "" {
		return u
	}
	return "https://mede.11tech.com.br/api/releases/latest"
}

func resolveUpdateCandidates() []string {
	if u := strings.TrimSpace(os.Getenv("MEDE_UPDATE_URL")); u != "" {
		return []string{u}
	}
	return []string{
		"https://mede.11tech.com.br/api/releases/latest",
		"https://mede.11tech.com.br/downloads/SHA256SUMS",
		"https://api.github.com/repos/mozaru/mede-cli/releases/latest",
	}
}

func parseReleaseFromSHA256SUMS(body, baseDownloadsURL string) (*githubRelease, error) {
	baseDownloadsURL = strings.TrimRight(baseDownloadsURL, "/")
	var assets []releaseAsset
	version := ""
	for _, line := range strings.Split(body, "\n") {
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
		assets = append(assets, releaseAsset{
			Name:               name,
			BrowserDownloadURL: baseDownloadsURL + "/" + name,
		})
	}
	if version == "" || len(assets) == 0 {
		return nil, fmt.Errorf("nenhuma release válida encontrada em SHA256SUMS")
	}
	assets = append(assets, releaseAsset{
		Name:               "SHA256SUMS",
		BrowserDownloadURL: baseDownloadsURL + "/SHA256SUMS",
	})
	return &githubRelease{
		TagName: "v" + strings.TrimPrefix(version, "v"),
		HTMLURL: "https://mede.11tech.com.br/download",
		Assets:  assets,
	}, nil
}

func fetchReleaseFromURL(url, currentVersion string, timeout time.Duration) (*githubRelease, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json, application/json, text/plain")
	req.Header.Set("User-Agent", "mede-cli/"+currentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar atualizações: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("registro retornou HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(url, "/SHA256SUMS") {
		baseURL := strings.TrimSuffix(url, "/SHA256SUMS")
		return parseReleaseFromSHA256SUMS(string(raw), baseURL)
	}

	var payload githubRelease
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func fetchLatestRelease(currentVersion string, timeout time.Duration) (*githubRelease, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	var lastErr error
	for _, u := range resolveUpdateCandidates() {
		rel, err := fetchReleaseFromURL(u, currentVersion, timeout)
		if err == nil {
			return rel, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// compareSemver returns -1 if a < b, 0 if a == b, 1 if a > b.
func compareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil {
			out[i] = n
		}
	}
	return out
}

func CheckForUpdates(currentVersion string) (*UpdateCheckResult, error) {
	return checkForUpdatesWithTimeout(currentVersion, 10*time.Second)
}

func checkForUpdatesWithTimeout(currentVersion string, timeout time.Duration) (*UpdateCheckResult, error) {
	rel, err := fetchLatestRelease(currentVersion, timeout)
	if err != nil {
		return nil, err
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	cur := strings.TrimPrefix(strings.TrimSpace(currentVersion), "v")
	upToDate := latest == "" || compareSemver(cur, latest) >= 0
	return &UpdateCheckResult{
		CurrentVersion: cur,
		LatestVersion:  latest,
		UpToDate:       upToDate,
		ReleaseURL:     rel.HTMLURL,
	}, nil
}

func selectReleaseAsset(assets []releaseAsset, version, goos, goarch string) (*releaseAsset, *releaseAsset) {
	ext := ".tar.gz"
	rawExt := ""
	if goos == "windows" {
		ext = ".zip"
		rawExt = ".exe"
	}
	cleanVer := strings.TrimPrefix(strings.TrimSpace(version), "v")
	exactArchive := fmt.Sprintf("mede-cli_%s_%s_%s%s", cleanVer, goos, goarch, ext)
	exactRaw := fmt.Sprintf("mede-cli-%s-%s-%s%s", cleanVer, goos, goarch, rawExt)
	archiveSuffix := fmt.Sprintf("_%s_%s%s", goos, goarch, ext)
	rawSuffix := fmt.Sprintf("-%s-%s%s", goos, goarch, rawExt)

	var target *releaseAsset
	var checksums *releaseAsset
	for i := range assets {
		a := &assets[i]
		if a.Name == "SHA256SUMS" || a.Name == "checksums.txt" {
			checksums = a
		}
		if a.Name == exactArchive || a.Name == exactRaw {
			target = a
		} else if target == nil && (strings.HasSuffix(a.Name, archiveSuffix) || strings.HasSuffix(a.Name, rawSuffix)) {
			target = a
		}
	}
	return target, checksums
}

func downloadBytes(url, userAgent string) ([]byte, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download retornou HTTP %d para %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

func verifySHA256(data []byte, checksumsBody []byte, assetName string) error {
	lines := strings.Split(string(checksumsBody), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == assetName {
			expected := strings.ToLower(fields[0])
			sum := sha256.Sum256(data)
			actual := hex.EncodeToString(sum[:])
			if actual != expected {
				return fmt.Errorf("checksum SHA-256 inválido para %s (esperado %s, obtido %s)", assetName, expected, actual)
			}
			return nil
		}
	}
	return nil
}

func extractBinaryFromArchive(archiveBytes []byte, assetName, goos string) ([]byte, error) {
	if !strings.HasSuffix(assetName, ".zip") && !strings.HasSuffix(assetName, ".tar.gz") && !strings.HasSuffix(assetName, ".tgz") {
		return archiveBytes, nil
	}
	targetBin := "mede-cli"
	if goos == "windows" {
		targetBin = "mede-cli.exe"
	}

	if strings.HasSuffix(assetName, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) == targetBin && !f.FileInfo().IsDir() {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(rc)
			}
		}
		return nil, fmt.Errorf("binário %s não encontrado no arquivo %s", targetBin, assetName)
	}

	gz, err := gzip.NewReader(bytes.NewReader(archiveBytes))
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == targetBin {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("binário %s não encontrado no arquivo %s", targetBin, assetName)
}

func replaceExecutable(targetPath string, newBinary []byte) error {
	dir := filepath.Dir(targetPath)
	tmpFile, err := os.CreateTemp(dir, ".mede-cli-update-*")
	if err != nil {
		return fmt.Errorf("sem permissão para gravar em %s: %w", dir, err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(newBinary); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmpPath, 0o755); err != nil {
			return err
		}
	}

	if runtime.GOOS == "windows" {
		oldPath := targetPath + ".old"
		_ = os.Remove(oldPath)
		if _, err := os.Stat(targetPath); err == nil {
			if err := os.Rename(targetPath, oldPath); err != nil {
				return fmt.Errorf("não foi possível substituir o binário em uso: %w", err)
			}
		}
		if err := os.Rename(tmpPath, targetPath); err != nil {
			_ = os.Rename(oldPath, targetPath)
			return err
		}
		cleanupTmp = false
		_ = os.Remove(oldPath)
		return nil
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	cleanupTmp = false
	return nil
}

// SelfUpdate downloads and installs the latest release over targetExePath.
func SelfUpdate(currentVersion, targetExePath string, force bool) (*SelfUpdateResult, error) {
	rel, err := fetchLatestRelease(currentVersion, 15*time.Second)
	if err != nil {
		return nil, err
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	cur := strings.TrimPrefix(strings.TrimSpace(currentVersion), "v")
	upToDate := latest == "" || compareSemver(cur, latest) >= 0

	if upToDate && !force {
		return &SelfUpdateResult{
			PreviousVersion: cur,
			NewVersion:      latest,
			Updated:         false,
			BinaryPath:      targetExePath,
			ReleaseURL:      rel.HTMLURL,
		}, nil
	}

	asset, checksumAsset := selectReleaseAsset(rel.Assets, latest, runtime.GOOS, runtime.GOARCH)
	if asset == nil {
		return nil, fmt.Errorf("nenhum pacote compatível encontrado para %s/%s na release %s", runtime.GOOS, runtime.GOARCH, rel.TagName)
	}

	ua := "mede-cli/" + cur
	archiveBytes, err := downloadBytes(asset.BrowserDownloadURL, ua)
	if err != nil {
		return nil, err
	}

	if checksumAsset != nil {
		sumBytes, err := downloadBytes(checksumAsset.BrowserDownloadURL, ua)
		if err == nil {
			if err := verifySHA256(archiveBytes, sumBytes, asset.Name); err != nil {
				return nil, err
			}
		}
	}

	binBytes, err := extractBinaryFromArchive(archiveBytes, asset.Name, runtime.GOOS)
	if err != nil {
		return nil, err
	}

	if targetExePath == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, err
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		targetExePath = exe
	}

	if err := replaceExecutable(targetExePath, binBytes); err != nil {
		return nil, err
	}

	return &SelfUpdateResult{
		PreviousVersion: cur,
		NewVersion:      latest,
		Updated:         true,
		BinaryPath:      targetExePath,
		AssetName:       asset.Name,
		ReleaseURL:      rel.HTMLURL,
	}, nil
}

func registerCheckCommand(root *cobra.Command, version string) {
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Verifica se há uma nova versão disponível do mede-cli",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := CheckForUpdates(version)
			if err != nil {
				return err
			}
			var msg string
			if res.UpToDate {
				msg = fmt.Sprintf("Você já está na versão mais recente do mede-cli (%s).", res.CurrentVersion)
			} else {
				msg = fmt.Sprintf(
					"Nova versão disponível: %s (atual: %s).\nExecute 'mede-cli update' para atualizar ou baixe em: %s",
					res.LatestVersion, res.CurrentVersion, res.ReleaseURL,
				)
			}
			PrintResult(msg, res)
			return nil
		},
	}
	root.AddCommand(checkCmd)
}

func registerUpdateCommand(root *cobra.Command, version string) {
	var checkOnly bool
	var force bool

	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Atualiza o binário do mede-cli para a última versão disponível",
		RunE: func(cmd *cobra.Command, args []string) error {
			if checkOnly {
				res, err := CheckForUpdates(version)
				if err != nil {
					return err
				}
				var msg string
				if res.UpToDate {
					msg = fmt.Sprintf("Você já está na versão mais recente do mede-cli (%s).", res.CurrentVersion)
				} else {
					msg = fmt.Sprintf("Nova versão disponível: %s (atual: %s).\nExecute 'mede-cli update' para atualizar.", res.LatestVersion, res.CurrentVersion)
				}
				PrintResult(msg, res)
				return nil
			}

			res, err := SelfUpdate(version, "", force)
			if err != nil {
				return err
			}
			var msg string
			if !res.Updated {
				msg = fmt.Sprintf("Você já está na versão mais recente do mede-cli (%s).", res.PreviousVersion)
			} else {
				msg = fmt.Sprintf(
					"mede-cli atualizado com sucesso: %s -> %s\nBinário: %s\nRelease: %s",
					res.PreviousVersion, res.NewVersion, res.BinaryPath, res.ReleaseURL,
				)
			}
			PrintResult(msg, res)
			return nil
		},
	}

	updateCmd.Flags().BoolVar(&checkOnly, "check", false, "Apenas verifica se há atualização disponível sem instalar")
	updateCmd.Flags().BoolVarP(&force, "force", "f", false, "Força a reinstalação mesmo que já esteja na versão mais recente")
	root.AddCommand(updateCmd)
}
