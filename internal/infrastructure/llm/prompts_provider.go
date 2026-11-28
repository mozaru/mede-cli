package llm

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mozaru/mede-cli/locales"
)

type PromptSet struct {
	DiffRules string
	System    map[string]string
	User      map[string]string
}

var phasePromptMeta = []struct {
	Key         string
	FileBase    string
	HasTemplate bool
}{
	{"readme", "readme", false},
	{"initialUnderstanding", "initial-understanding", true},
	{"meeting", "meeting", true},
	{"architecturalDecisions", "adr", true},
	{"systemMaintenanceSpecifications", "esm", true},
	{"deliveryLog", "delivery-log", true},
	{"functionalRequirements", "functional-requirements", true},
	{"nonFunctionalRequirements", "non-functional-requirements", true},
	{"dataModel", "data-model", true},
	{"timeline", "timeline", true},
	{"scopeAndVision", "scope-and-vision", true},
	{"currentState", "current-state", true},
	{"extractBacklog", "extract-backlog", false},
}

func readPromptAsset(projectRoot, lang, relPath string) (string, error) {
	if projectRoot != "" {
		override := filepath.Join(projectRoot, ".mede", "prompts", filepath.FromSlash(relPath))
		if data, err := os.ReadFile(override); err == nil {
			return string(data), nil
		}
	}

	candidates := []string{}
	cleanLang := strings.TrimSpace(lang)
	if cleanLang != "" {
		candidates = append(candidates, cleanLang)
		// Match case-insensitively against embedded directories
		if entries, err := fs.ReadDir(locales.FS, "."); err == nil {
			for _, e := range entries {
				if e.IsDir() && strings.EqualFold(e.Name(), cleanLang) {
					candidates = append(candidates, e.Name())
				}
			}
		}
		if len(cleanLang) >= 2 && !strings.EqualFold(cleanLang[:2], "pt") {
			candidates = append(candidates, "en-US")
		}
	}
	candidates = append(candidates, "pt-BR")

	for _, c := range candidates {
		assetPath := c + "/prompts/" + relPath
		if data, err := fs.ReadFile(locales.FS, assetPath); err == nil {
			return string(data), nil
		}
	}

	return "", fmt.Errorf("prompt asset not found: %s", relPath)
}

// LoadPromptSet loads all 13 system and 13 user prompts for the target language,
// expanding {{DIFF_RULES}} and {{TEMPLATE}} placeholders.
func LoadPromptSet(projectRoot, lang string) (*PromptSet, error) {
	diffRules, err := readPromptAsset(projectRoot, lang, "fragments/diff-rules.md")
	if err != nil {
		return nil, err
	}

	ps := &PromptSet{
		DiffRules: diffRules,
		System:    make(map[string]string),
		User:      make(map[string]string),
	}

	for _, meta := range phasePromptMeta {
		sysRaw, err := readPromptAsset(projectRoot, lang, "system/"+meta.FileBase+".md")
		if err != nil {
			return nil, err
		}
		sysExpanded := strings.ReplaceAll(sysRaw, "{{DIFF_RULES}}", diffRules)
		if meta.HasTemplate {
			tplRaw, err := readPromptAsset(projectRoot, lang, "templates/"+meta.FileBase+".md")
			if err != nil {
				return nil, err
			}
			sysExpanded = strings.ReplaceAll(sysExpanded, "{{TEMPLATE}}", tplRaw)
		}
		ps.System[meta.Key] = sysExpanded

		usrRaw, err := readPromptAsset(projectRoot, lang, "user/"+meta.FileBase+".md")
		if err != nil {
			return nil, err
		}
		ps.User[meta.Key] = usrRaw
	}

	return ps, nil
}
