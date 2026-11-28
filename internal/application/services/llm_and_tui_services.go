package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/infrastructure/llm"
	"github.com/mozaru/mede-cli/internal/shared"
)

// HttpLlmRunner adapts llm.HttpLlmClient to services.LlmRunner.
type HttpLlmRunner struct {
	client *llm.HttpLlmClient
}

func NewHttpLlmRunner() *HttpLlmRunner {
	return &HttpLlmRunner{client: llm.NewHttpLlmClient()}
}

func (r *HttpLlmRunner) GenerateText(ctx context.Context, cfg entities.MedeConfigModel, req LlmExecutionRequest) (string, error) {
	var usr strings.Builder
	usr.WriteString(req.UserPrompt)
	if req.ExtraInfo != "" {
		usr.WriteString("\n\n[INFO]\n" + req.ExtraInfo)
	}
	for _, att := range req.Attachments {
		usr.WriteString(fmt.Sprintf("\n\n[ANEXO: %s]\n%s", att.FileName, att.Content))
	}
	for _, doc := range req.InputDocs {
		usr.WriteString(fmt.Sprintf("\n\n[INPUT: %s]\n%s", doc.Path, doc.Content))
	}
	if req.CompressedOutputDoc != "" {
		usr.WriteString(fmt.Sprintf("\n\n[TARGET: %s]\n%s", req.OutputDocPath, req.CompressedOutputDoc))
	}
	return r.client.Complete(ctx, cfg, req.PromptName, req.SystemPrompt, usr.String())
}

type LlmService struct {
	projectRoot string
	fsRepo      interfaces.IFileSystemRepository
	client      *llm.HttpLlmClient
}

func NewLlmService(projectRoot string, fsRepo interfaces.IFileSystemRepository) *LlmService {
	return &LlmService{
		projectRoot: projectRoot,
		fsRepo:      fsRepo,
		client:      llm.NewHttpLlmClient(),
	}
}

func (s *LlmService) Dashboard() (string, error) {
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	cfg := shared.DefaultMedeConfig()
	if s.fsRepo.Exists(cfgPath) {
		raw, err := s.fsRepo.ReadFile(cfgPath)
		if err == nil {
			if parsed, err := shared.ParseMedeConfig(raw); err == nil {
				cfg = parsed
			}
		}
	}

	prof := shared.ResolveLlmProfile(cfg, "")
	mode := "Agent-Guided (MCP stdio / CLI sem API Key)"
	if _, err := s.client.ResolveCredential(prof); err == nil {
		mode = fmt.Sprintf("Autonomous (%s / %s)", prof.Provider, prof.Model)
	}

	var sb strings.Builder
	sb.WriteString("=== MEDE-CLI LLM Dashboard ===\n")
	sb.WriteString(fmt.Sprintf("Modo Ativo : %s\n", mode))
	sb.WriteString(fmt.Sprintf("Auth       : %s\n", prof.Auth))
	sb.WriteString(fmt.Sprintf("Provider   : %s\n", prof.Provider))
	sb.WriteString(fmt.Sprintf("Model      : %s\n", prof.Model))
	if len(cfg.Llm.Profiles) > 0 {
		sb.WriteString("\nPerfis configurados:\n")
		for name, p := range cfg.Llm.Profiles {
			keySet := "não"
			if p.ApiKeyEnv != "" && strings.TrimSpace(os.Getenv(p.ApiKeyEnv)) != "" {
				keySet = "sim"
			}
			sb.WriteString(fmt.Sprintf("  - %s: provider=%s model=%s keyPresent=%s\n", name, p.Provider, p.Model, keySet))
		}
	}
	return sb.String(), nil
}

func (s *LlmService) Test(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return "", fmt.Errorf("informe um prompt com -p")
	}
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	if !s.fsRepo.Exists(cfgPath) {
		return "", fmt.Errorf("mede.config.json não encontrado")
	}
	raw, err := s.fsRepo.ReadFile(cfgPath)
	if err != nil {
		return "", err
	}
	cfg, err := shared.ParseMedeConfig(raw)
	if err != nil {
		return "", err
	}
	return s.client.Complete(ctx, cfg, "", "Você é um assistente técnico objetivo.", prompt)
}

func (s *LlmService) SaveOAuthToken(provider, token string) error {
	vault, err := shared.NewSecretVault("")
	if err != nil {
		return err
	}
	return vault.Set(provider, token)
}

func (s *LlmService) Logout(provider string) (string, error) {
	vault, err := shared.NewSecretVault("")
	if err != nil {
		return "", err
	}
	if err := vault.Delete(provider); err != nil {
		return "", err
	}
	return fmt.Sprintf("Credenciais locais removidas para %s.", provider), nil
}

type TuiViewModel struct {
	ProjectName string
	Language    string
	CycleStatus string
	PhaseIndex  int
	PhaseCount  int
	Phases      []entities.Phase
	PendingDiff string
	CurrentFile string
	BacklogCnt  int
	RecentEvs   []entities.OperationalEvent
}

type TuiViewModelService struct {
	projectRepo   interfaces.IProjectRepository
	cycleRepo     interfaces.ICycleRepository
	phaseRepo     interfaces.IPhaseRepository
	changeSetRepo interfaces.IChangeSetRepository
	chunkRepo     interfaces.IChangeChunkRepository
	backlogRepo   interfaces.IBacklogRepository
	eventRepo     interfaces.IOperationalEventRepository
}

func NewTuiViewModelService(
	projectRepo interfaces.IProjectRepository,
	cycleRepo interfaces.ICycleRepository,
	phaseRepo interfaces.IPhaseRepository,
	changeSetRepo interfaces.IChangeSetRepository,
	chunkRepo interfaces.IChangeChunkRepository,
	backlogRepo interfaces.IBacklogRepository,
	eventRepo interfaces.IOperationalEventRepository,
) *TuiViewModelService {
	return &TuiViewModelService{
		projectRepo:   projectRepo,
		cycleRepo:     cycleRepo,
		phaseRepo:     phaseRepo,
		changeSetRepo: changeSetRepo,
		chunkRepo:     chunkRepo,
		backlogRepo:   backlogRepo,
		eventRepo:     eventRepo,
	}
}

func (s *TuiViewModelService) Load() (*TuiViewModel, error) {
	vm := &TuiViewModel{CycleStatus: "NONE"}
	proj, err := s.projectRepo.GetFirst()
	if err != nil || proj == nil {
		return vm, err
	}
	vm.ProjectName = proj.Name
	vm.Language = proj.DocumentationLanguage
	if items, err := s.backlogRepo.List(proj.ID); err == nil {
		vm.BacklogCnt = len(items)
	}
	if evs, err := s.eventRepo.ListByProject(proj.ID, 5); err == nil {
		vm.RecentEvs = evs
	}

	cycle, err := s.cycleRepo.GetCurrent(proj.ID)
	if err != nil || cycle == nil {
		return vm, err
	}
	vm.CycleStatus = cycle.Status
	vm.PhaseIndex = cycle.CurrentPhaseIndex
	vm.PhaseCount = cycle.PhaseCount
	if phases, err := s.phaseRepo.List(cycle.ID); err == nil {
		vm.Phases = phases
	}
	if curPhase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex); err == nil && curPhase != nil {
		vm.CurrentFile = curPhase.OutputFile
		if cs, err := s.changeSetRepo.GetCurrent(curPhase.ID); err == nil && cs != nil {
			if ch, err := s.chunkRepo.GetByIndex(cs.ID, cs.CurrentChangeChunkIndex); err == nil && ch != nil {
				vm.PendingDiff = fmt.Sprintf("%s\n%s", ch.BlockLocation, ch.ChangeContent)
			}
		}
	}
	return vm, nil
}
