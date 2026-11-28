package shared

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

var supportedProviders = map[string]bool{
	"openai":            true,
	"openai-compatible": true,
	"chatgpt":           true,
	"openrouter":        true,
	"ollama":            true,
	"anthropic":         true,
	"claude":            true,
	"gemini":            true,
	"google":            true,
	"azure":             true,
	"azure-openai":      true,
	"azure-openia":      true,
}

var allowedAuthModes = map[string]bool{
	"":       true,
	"apiKey": true,
	"oauth":  true,
	"adc":    true,
	"agent":  true,
}

func DefaultMedeConfig() entities.MedeConfigModel {
	temp := 0.1
	maxTokens := 12000
	timeoutMs := 180000
	return entities.MedeConfigModel{
		ConfigVersion: 1,
		Language:      "pt-BR",
		DocsRoot:      "docs",
		ProjectName:   "MeuProjeto",
		ClientName:    "",
		SupplierName:  "",
		Directories: entities.MedeDirectoriesConfig{
			MeetingMinutes:                  "atas-de-reuniao",
			ArchitecturalDecisions:          "decisoes-arquiteturais",
			SystemMaintenanceSpecifications: "especificacao-manutencao-sistema",
			DeliveryLog:                     "log-entregas",
		},
		FileNames: entities.MedeFileNamesConfig{
			InitialUnderstanding:      "entendimento-inicial.md",
			Readme:                    "readme.md",
			CurrentState:              "situacao-atual.md",
			ScopeAndVision:            "visao-e-escopo.md",
			FunctionalRequirements:    "requisitos-funcionais.md",
			NonFunctionalRequirements: "requisitos-nao-funcionais.md",
			DataModel:                 "modelo-de-dados.md",
			Timeline:                  "cronograma.md",
		},
		Prefixes: entities.MedePrefixesConfig{
			MeetingMinutes:                  "ata",
			ArchitecturalDecisions:          "adr",
			SystemMaintenanceSpecifications: "esm",
			DeliveryLog:                     "leg",
		},
		Llm: entities.MedeLlmConfig{
			Auth:        "agent",
			Temperature: &temp,
			MaxTokens:   &maxTokens,
			TimeoutMs:   &timeoutMs,
		},
		ShortDescriptionSlug: &entities.MedeShortDescriptionSlugConfig{
			Enabled: false,
			Prompt:  "",
		},
	}
}

func validateProfile(prefix string, p entities.MedeLlmProfileConfig, issues *[]string) {
	if strings.TrimSpace(p.Provider) != "" {
		norm := strings.ToLower(strings.TrimSpace(p.Provider))
		if !supportedProviders[norm] {
			*issues = append(*issues, fmt.Sprintf("  - %s.provider: provider nao suportado (%s)", prefix, p.Provider))
		}
	}
	if !allowedAuthModes[p.Auth] {
		*issues = append(*issues, fmt.Sprintf("  - %s.auth: modo de autenticacao invalido (%s)", prefix, p.Auth))
	}
	if p.Auth == "oauth" && (p.OAuth == nil || strings.TrimSpace(p.OAuth.ClientID) == "") {
		*issues = append(*issues, fmt.Sprintf("  - %s.oauth.clientId: obrigatorio quando auth == oauth", prefix))
	}
	if p.Temperature != nil && *p.Temperature < 0 {
		*issues = append(*issues, fmt.Sprintf("  - %s.temperature: nao pode ser negativa", prefix))
	}
	if p.MaxTokens != nil && *p.MaxTokens <= 0 {
		*issues = append(*issues, fmt.Sprintf("  - %s.maxTokens: deve ser um inteiro positivo", prefix))
	}
	if p.TimeoutMs != nil && *p.TimeoutMs <= 0 {
		*issues = append(*issues, fmt.Sprintf("  - %s.timeoutMs: deve ser um inteiro positivo", prefix))
	}
}

// ParseMedeConfig parses and validates mede.config.json, filling defaults for
// optional directory/filename/prefix fields while rejecting invalid configs.
func ParseMedeConfig(content string) (entities.MedeConfigModel, error) {
	if strings.TrimSpace(content) == "" {
		return entities.MedeConfigModel{}, fmt.Errorf("Configuracao invalida: mede.config.json esta vazio.")
	}

	var rawMap map[string]any
	if err := json.Unmarshal([]byte(content), &rawMap); err != nil {
		return entities.MedeConfigModel{}, fmt.Errorf("Configuracao invalida: mede.config.json nao e um JSON valido.")
	}

	var cfg entities.MedeConfigModel
	if err := json.Unmarshal([]byte(content), &cfg); err != nil {
		return entities.MedeConfigModel{}, fmt.Errorf("Configuracao invalida (mede.config.json): %w", err)
	}

	var issues []string
	if strings.TrimSpace(cfg.DocsRoot) == "" {
		issues = append(issues, "  - docsRoot: docsRoot e obrigatorio")
	}
	if strings.TrimSpace(cfg.Language) == "" {
		cfg.Language = "pt-BR"
	}

	def := DefaultMedeConfig()
	if cfg.Directories.MeetingMinutes == "" {
		cfg.Directories.MeetingMinutes = def.Directories.MeetingMinutes
	}
	if cfg.Directories.ArchitecturalDecisions == "" {
		cfg.Directories.ArchitecturalDecisions = def.Directories.ArchitecturalDecisions
	}
	if cfg.Directories.SystemMaintenanceSpecifications == "" {
		cfg.Directories.SystemMaintenanceSpecifications = def.Directories.SystemMaintenanceSpecifications
	}
	if cfg.Directories.DeliveryLog == "" {
		cfg.Directories.DeliveryLog = def.Directories.DeliveryLog
	}

	if cfg.FileNames.InitialUnderstanding == "" {
		cfg.FileNames.InitialUnderstanding = def.FileNames.InitialUnderstanding
	}
	if cfg.FileNames.Readme == "" {
		cfg.FileNames.Readme = def.FileNames.Readme
	}
	if cfg.FileNames.CurrentState == "" {
		cfg.FileNames.CurrentState = def.FileNames.CurrentState
	}
	if cfg.FileNames.ScopeAndVision == "" {
		cfg.FileNames.ScopeAndVision = def.FileNames.ScopeAndVision
	}
	if cfg.FileNames.FunctionalRequirements == "" {
		cfg.FileNames.FunctionalRequirements = def.FileNames.FunctionalRequirements
	}
	if cfg.FileNames.NonFunctionalRequirements == "" {
		cfg.FileNames.NonFunctionalRequirements = def.FileNames.NonFunctionalRequirements
	}
	if cfg.FileNames.DataModel == "" {
		cfg.FileNames.DataModel = def.FileNames.DataModel
	}
	if cfg.FileNames.Timeline == "" {
		cfg.FileNames.Timeline = def.FileNames.Timeline
	}

	if cfg.Prefixes.MeetingMinutes == "" {
		cfg.Prefixes.MeetingMinutes = def.Prefixes.MeetingMinutes
	}
	if cfg.Prefixes.ArchitecturalDecisions == "" {
		cfg.Prefixes.ArchitecturalDecisions = def.Prefixes.ArchitecturalDecisions
	}
	if cfg.Prefixes.SystemMaintenanceSpecifications == "" {
		cfg.Prefixes.SystemMaintenanceSpecifications = def.Prefixes.SystemMaintenanceSpecifications
	}
	if cfg.Prefixes.DeliveryLog == "" {
		cfg.Prefixes.DeliveryLog = def.Prefixes.DeliveryLog
	}

	topProfile := entities.MedeLlmProfileConfig{
		Provider:    cfg.Llm.Provider,
		Model:       cfg.Llm.Model,
		Endpoint:    cfg.Llm.Endpoint,
		ApiKeyEnv:   cfg.Llm.ApiKeyEnv,
		Auth:        cfg.Llm.Auth,
		OAuth:       cfg.Llm.OAuth,
		Temperature: cfg.Llm.Temperature,
		MaxTokens:   cfg.Llm.MaxTokens,
		TimeoutMs:   cfg.Llm.TimeoutMs,
	}
	validateProfile("llm", topProfile, &issues)

	if cfg.Llm.ActiveProfile != "" {
		if _, ok := cfg.Llm.Profiles[cfg.Llm.ActiveProfile]; !ok {
			issues = append(issues, fmt.Sprintf("  - llm.activeProfile: perfil LLM ativo %q nao existe em llm.profiles", cfg.Llm.ActiveProfile))
		}
	}
	for name, prof := range cfg.Llm.Profiles {
		validateProfile("llm.profiles."+name, prof, &issues)
	}

	if len(issues) > 0 {
		return entities.MedeConfigModel{}, fmt.Errorf("Configuracao invalida (mede.config.json):\n%s", strings.Join(issues, "\n"))
	}

	return cfg, nil
}
