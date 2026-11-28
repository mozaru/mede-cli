package shared

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// parseDotEnvFile reads KEY=VALUE pairs from a dotenv file.
func parseDotEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	vars := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexRune(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key != "" {
			vars[key] = val
		}
	}
	return vars, scanner.Err()
}

// LoadEnvFiles loads environment variables from dotenv files with priority:
//   1. Explicit --env-file flag (highest dotenv priority)
//   2. envFile configured in mede.config.json
//   3. .env.mede in projectRoot
//   4. .env in projectRoot (lowest dotenv priority)
// Real OS environment variables already present before LoadEnvFiles are preserved.
func LoadEnvFiles(projectRoot, explicitEnvFile string) {
	if projectRoot == "" {
		if cwd, err := os.Getwd(); err == nil {
			projectRoot = cwd
		}
	}

	configEnvFile := ""
	cfgPath := filepath.Join(projectRoot, "mede.config.json")
	if data, err := os.ReadFile(cfgPath); err == nil {
		var raw struct {
			EnvFile string `json:"envFile"`
		}
		if json.Unmarshal(data, &raw) == nil {
			configEnvFile = strings.TrimSpace(raw.EnvFile)
		}
	}

	// Snapshot pre-existing OS env keys so we never clobber real environment variables.
	preExisting := make(map[string]bool)
	for _, entry := range os.Environ() {
		if eq := strings.IndexRune(entry, '='); eq > 0 {
			preExisting[entry[:eq]] = true
		}
	}

	// Apply in ascending order of priority so higher-priority dotenv files win.
	candidates := []string{
		filepath.Join(projectRoot, ".env"),
		filepath.Join(projectRoot, ".env.mede"),
	}
	if configEnvFile != "" {
		if filepath.IsAbs(configEnvFile) {
			candidates = append(candidates, configEnvFile)
		} else {
			candidates = append(candidates, filepath.Join(projectRoot, configEnvFile))
		}
	}
	if strings.TrimSpace(explicitEnvFile) != "" {
		if filepath.IsAbs(explicitEnvFile) {
			candidates = append(candidates, explicitEnvFile)
		} else {
			candidates = append(candidates, filepath.Join(projectRoot, explicitEnvFile))
		}
	}

	for _, p := range candidates {
		vars, err := parseDotEnvFile(p)
		if err != nil {
			continue
		}
		for k, v := range vars {
			if !preExisting[k] {
				_ = os.Setenv(k, v)
			}
		}
	}
}
