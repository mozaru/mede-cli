package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type UpdateCheckResult struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	UpToDate       bool   `json:"upToDate"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
}

func CheckForUpdates(currentVersion string) (*UpdateCheckResult, error) {
	url := strings.TrimSpace(os.Getenv("MEDE_UPDATE_URL"))
	if url == "" {
		url = "https://api.github.com/repos/mozaru/mede-cli/releases/latest"
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "mede-cli/"+currentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar atualizações: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("registro retornou HTTP %d", resp.StatusCode)
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	latest := strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	cur := strings.TrimPrefix(strings.TrimSpace(currentVersion), "v")
	return &UpdateCheckResult{
		CurrentVersion: cur,
		LatestVersion:  latest,
		UpToDate:       latest == "" || latest == cur,
		ReleaseURL:     payload.HTMLURL,
	}, nil
}

func registerUpdateCommand(root *cobra.Command, version string) {
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Verifica atualizações disponíveis para o mede-cli",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := CheckForUpdates(version)
			if err != nil {
				return err
			}
			var msg string
			if res.UpToDate {
				msg = fmt.Sprintf("Você já está na versão mais recente do mede-cli (%s).", res.CurrentVersion)
			} else {
				msg = fmt.Sprintf("Nova versão disponível: %s (atual: %s).\nBaixe em: %s ou execute: npm i -g mede-cli@latest", res.LatestVersion, res.CurrentVersion, res.ReleaseURL)
			}
			PrintResult(msg, res)
			return nil
		},
	}
	root.AddCommand(updateCmd)
}
