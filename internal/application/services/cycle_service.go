package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

// CycleActionResult encapsulates both the human-readable status text and the
// optional GuidedPhasePrompt when operating in Agent-Guided mode (no API key).
type CycleActionResult struct {
	Text         string                      `json:"text"`
	GuidedPrompt *entities.GuidedPhasePrompt `json:"guidedPrompt,omitempty"`
	CycleStatus  string                      `json:"cycleStatus,omitempty"`
}

type CycleService struct {
	projectRoot   string
	uow           interfaces.IUnitOfWork
	fsRepo        interfaces.IFileSystemRepository
	projectRepo   interfaces.IProjectRepository
	configRepo    interfaces.IProjectConfigRepository
	cycleRepo     interfaces.ICycleRepository
	phaseRepo     interfaces.IPhaseRepository
	artifactRepo  interfaces.ICycleArtifactRepository
	changeSetRepo interfaces.IChangeSetRepository
	chunkRepo     interfaces.IChangeChunkRepository
	attRepo       interfaces.IPhaseAttachmentRepository
	convRepo      interfaces.IPhaseConversationRepository
	eventRepo     interfaces.IOperationalEventRepository
	reconstructor *ProjectReconstructionService
	phaseConvSvc  *PhaseConversationService
	statusSvc     *StatusService
}

func NewCycleService(
	projectRoot string,
	uow interfaces.IUnitOfWork,
	fsRepo interfaces.IFileSystemRepository,
	projectRepo interfaces.IProjectRepository,
	configRepo interfaces.IProjectConfigRepository,
	cycleRepo interfaces.ICycleRepository,
	phaseRepo interfaces.IPhaseRepository,
	artifactRepo interfaces.ICycleArtifactRepository,
	changeSetRepo interfaces.IChangeSetRepository,
	chunkRepo interfaces.IChangeChunkRepository,
	attRepo interfaces.IPhaseAttachmentRepository,
	convRepo interfaces.IPhaseConversationRepository,
	eventRepo interfaces.IOperationalEventRepository,
	reconstructor *ProjectReconstructionService,
	phaseConvSvc *PhaseConversationService,
	statusSvc *StatusService,
) *CycleService {
	return &CycleService{
		projectRoot:   projectRoot,
		uow:           uow,
		fsRepo:        fsRepo,
		projectRepo:   projectRepo,
		configRepo:    configRepo,
		cycleRepo:     cycleRepo,
		phaseRepo:     phaseRepo,
		artifactRepo:  artifactRepo,
		changeSetRepo: changeSetRepo,
		chunkRepo:     chunkRepo,
		attRepo:       attRepo,
		convRepo:      convRepo,
		eventRepo:     eventRepo,
		reconstructor: reconstructor,
		phaseConvSvc:  phaseConvSvc,
		statusSvc:     statusSvc,
	}
}

func (s *CycleService) getConfig(projectID int64) (entities.MedeConfigModel, error) {
	ce, err := s.configRepo.GetCurrent(projectID)
	if err != nil || ce == nil {
		return entities.MedeConfigModel{}, fmt.Errorf("Configuração não encontrada")
	}
	return shared.ParseMedeConfig(ce.Content)
}

// IsGuidedMode returns true when MEDE-CLI should instruct the calling LLM
// rather than making direct HTTP calls (MCP mode, --guided flag, auth=="agent",
// or missing API key/OAuth/ADC).
func (s *CycleService) IsGuidedMode(cfg entities.MedeConfigModel, forceGuided bool) bool {
	if forceGuided {
		return true
	}
	if s.phaseConvSvc.llmRunner == nil {
		return true
	}
	auth := strings.ToLower(strings.TrimSpace(cfg.Llm.Auth))
	if auth == "agent" {
		return true
	}
	if auth == "" || auth == "apikey" {
		prof := cfg.Llm
		if prof.ActiveProfile != "" {
			if p, ok := prof.Profiles[prof.ActiveProfile]; ok {
				if p.Auth == "agent" {
					return true
				}
				if p.Auth == "" || p.Auth == "apiKey" {
					if strings.EqualFold(p.Provider, "ollama") {
						return false
					}
					if p.ApiKeyEnv == "" || strings.TrimSpace(os.Getenv(p.ApiKeyEnv)) == "" {
						return true
					}
					return false
				}
				return false
			}
		}
		if strings.EqualFold(prof.Provider, "ollama") {
			return false
		}
		if prof.ApiKeyEnv == "" || strings.TrimSpace(os.Getenv(prof.ApiKeyEnv)) == "" {
			return true
		}
	}
	return false
}

func (s *CycleService) CreateBackupDocs(projectID, cycleID int64, cfg entities.MedeConfigModel) error {
	exists, err := s.artifactRepo.ExistAnyByCycle(cycleID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("Backup already exist!")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	docs := []struct {
		name, typ, file string
	}{
		{"initialUnderstanding", "FROZEN", cfg.FileNames.InitialUnderstanding},
		{"readme", "LIVE", cfg.FileNames.Readme},
		{"currentState", "LIVE", cfg.FileNames.CurrentState},
		{"scopeAndVision", "LIVE", cfg.FileNames.ScopeAndVision},
		{"functionalRequirements", "LIVE", cfg.FileNames.FunctionalRequirements},
		{"nonFunctionalRequirements", "LIVE", cfg.FileNames.NonFunctionalRequirements},
		{"dataModel", "LIVE", cfg.FileNames.DataModel},
		{"timeline", "LIVE", cfg.FileNames.Timeline},
	}

	return s.uow.Transactional(func() error {
		for _, d := range docs {
			p := filepath.Join(s.projectRoot, cfg.DocsRoot, d.file)
			content := ""
			if s.fsRepo.Exists(p) {
				content, _ = s.fsRepo.ReadFile(p)
			}
			if _, err := s.artifactRepo.Insert(entities.CycleArtifact{
				CycleID:        cycleID,
				BackupContent:  content,
				CurrentContent: content,
				CanonicalName:  d.name,
				CanonicalType:  d.typ,
				ArtifactPath:   p,
				StartedAt:      now,
				UpdatedAt:      now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *CycleService) RestoreBackup(cycleID int64) error {
	arts, err := s.artifactRepo.List(cycleID)
	if err != nil {
		return err
	}
	for _, a := range arts {
		if a.CanonicalType == "HISTORICAL" {
			if s.fsRepo.Exists(a.ArtifactPath) {
				_ = s.fsRepo.DeleteFile(a.ArtifactPath)
			}
		} else if a.CanonicalType == "LIVE" {
			if strings.TrimSpace(a.BackupContent) == "" {
				if s.fsRepo.Exists(a.ArtifactPath) {
					_ = s.fsRepo.DeleteFile(a.ArtifactPath)
				}
			} else {
				if err := s.fsRepo.WriteFile(a.ArtifactPath, a.BackupContent); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *CycleService) ClearCycle(cycleID int64) error {
	return s.uow.Transactional(func() error {
		phases, err := s.phaseRepo.List(cycleID)
		if err != nil {
			return err
		}
		for _, p := range phases {
			_ = s.chunkRepo.DeleteFromPhase(p.ID)
			_ = s.changeSetRepo.DeleteFromPhase(p.ID)
			_ = s.attRepo.DeleteFromPhase(p.ID)
			_ = s.convRepo.DeleteFromPhase(p.ID)
		}
		_ = s.phaseRepo.DeleteFromCycle(cycleID)
		_ = s.artifactRepo.DeleteFromCycle(cycleID)
		return s.cycleRepo.Delete(cycleID)
	})
}

func (s *CycleService) BeginInitialization(projectID int64, cfg entities.MedeConfigModel) (*entities.Cycle, *entities.Phase, error) {
	cur, err := s.cycleRepo.GetCurrent(projectID)
	if err != nil {
		return nil, nil, err
	}
	if cur != nil {
		return nil, nil, fmt.Errorf("Já existe um ciclo em andamento.")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	readmePath := filepath.Join(s.projectRoot, cfg.DocsRoot, cfg.FileNames.Readme)
	initPath := filepath.Join(s.projectRoot, cfg.DocsRoot, cfg.FileNames.InitialUnderstanding)

	var insertedCycle entities.Cycle
	var firstPhase entities.Phase

	err = s.uow.Transactional(func() error {
		c, err := s.cycleRepo.Insert(entities.Cycle{
			ProjectID:         projectID,
			CycleNumber:       1,
			Status:            enums.CycleStatusOpen,
			CurrentPhaseIndex: 1,
			PhaseCount:        3,
			AutoMode:          enums.AutoModeNone,
			StartedAt:         now,
		})
		if err != nil {
			return err
		}
		insertedCycle = c

		if err := s.CreateBackupDocs(projectID, c.ID, cfg); err != nil {
			return err
		}

		p1, err := s.phaseRepo.Insert(entities.Phase{
			CycleID: c.ID, Name: "EXTRACT_BACKLOG", Index: 1, DocTypeOutput: "info", PromptName: "extractBacklog",
			Status: enums.PhaseStatusAwaitingSubmission, ProposalState: "NOT_GENERATED", StartedAt: now,
		})
		if err != nil {
			return err
		}
		firstPhase = p1

		for _, ph := range []entities.Phase{
			{CycleID: c.ID, Name: "GENERATE_README", Index: 2, OutputFile: readmePath, DocTypeOutput: "LIVE", PromptName: "readme", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "GENERATE_INITIAL_UNDERSTANDING", Index: 3, OutputFile: initPath, DocTypeOutput: "LIVE", PromptName: "initialUnderstanding", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
		} {
			if _, err := s.phaseRepo.Insert(ph); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &insertedCycle, &firstPhase, nil
}

func (s *CycleService) Begin(projectID int64, cfg entities.MedeConfigModel) (*entities.Cycle, *entities.Phase, error) {
	cur, err := s.cycleRepo.GetCurrent(projectID)
	if err != nil {
		return nil, nil, err
	}
	if cur != nil {
		return nil, nil, fmt.Errorf("Já existe um ciclo em andamento.")
	}

	nowTime := time.Now().UTC()
	now := nowTime.Format(time.RFC3339)
	dtStr := nowTime.Format("20060102")
	cycleNumberInt := s.phaseConvSvc.ComputeCycleNumber(cfg)
	cycleNum := fmt.Sprintf("%03d", cycleNumberInt)

	histPath := func(dir, prefix string) string {
		return filepath.Join(s.projectRoot, cfg.DocsRoot, dir, fmt.Sprintf("%s-%s-%s.md", prefix, dtStr, cycleNum))
	}
	livePath := func(name string) string {
		return filepath.Join(s.projectRoot, cfg.DocsRoot, name)
	}

	ataFile := histPath(cfg.Directories.MeetingMinutes, cfg.Prefixes.MeetingMinutes)
	adrFile := histPath(cfg.Directories.ArchitecturalDecisions, cfg.Prefixes.ArchitecturalDecisions)
	esmFile := histPath(cfg.Directories.SystemMaintenanceSpecifications, cfg.Prefixes.SystemMaintenanceSpecifications)
	legFile := histPath(cfg.Directories.DeliveryLog, cfg.Prefixes.DeliveryLog)

	rfFile := livePath(cfg.FileNames.FunctionalRequirements)
	nfFile := livePath(cfg.FileNames.NonFunctionalRequirements)
	dmFile := livePath(cfg.FileNames.DataModel)
	tlFile := livePath(cfg.FileNames.Timeline)
	svFile := livePath(cfg.FileNames.ScopeAndVision)
	rmFile := livePath(cfg.FileNames.Readme)
	csFile := livePath(cfg.FileNames.CurrentState)

	var insertedCycle entities.Cycle
	var firstPhase entities.Phase

	err = s.uow.Transactional(func() error {
		c, err := s.cycleRepo.Insert(entities.Cycle{
			ProjectID:         projectID,
			CycleNumber:       cycleNumberInt,
			Status:            enums.CycleStatusOpen,
			CurrentPhaseIndex: 1,
			PhaseCount:        12,
			AutoMode:          enums.AutoModeNone,
			StartedAt:         now,
		})
		if err != nil {
			return err
		}
		insertedCycle = c

		if err := s.CreateBackupDocs(projectID, c.ID, cfg); err != nil {
			return err
		}

		phases := []entities.Phase{
			{CycleID: c.ID, Name: "EXTRACT_BACKLOG", Index: 1, InputFiles: []string{}, OutputFile: "", DocTypeOutput: "info", PromptName: "extractBacklog", Status: enums.PhaseStatusAwaitingSubmission, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "GENERATE_MEETING", Index: 2, InputFiles: []string{csFile}, OutputFile: ataFile, DocTypeOutput: "HISTORICAL", PromptName: "meeting", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "GENERATE_ADR", Index: 3, InputFiles: []string{ataFile}, OutputFile: adrFile, DocTypeOutput: "HISTORICAL", PromptName: "architecturalDecisions", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "GENERATE_ESM", Index: 4, InputFiles: []string{ataFile}, OutputFile: esmFile, DocTypeOutput: "HISTORICAL", PromptName: "systemMaintenanceSpecifications", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "GENERATE_DELIVERY_LOG", Index: 5, InputFiles: []string{ataFile, esmFile}, OutputFile: legFile, DocTypeOutput: "HISTORICAL", PromptName: "deliveryLog", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_FUNCTIONAL_REQUIREMENTS", Index: 6, InputFiles: []string{ataFile, adrFile}, OutputFile: rfFile, DocTypeOutput: "LIVE", PromptName: "functionalRequirements", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_NON_FUNCTIONAL_REQUIREMENTS", Index: 7, InputFiles: []string{ataFile, adrFile}, OutputFile: nfFile, DocTypeOutput: "LIVE", PromptName: "nonFunctionalRequirements", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_DATA_MODEL", Index: 8, InputFiles: []string{ataFile, adrFile, rfFile, nfFile}, OutputFile: dmFile, DocTypeOutput: "LIVE", PromptName: "dataModel", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_TIMELINE", Index: 9, InputFiles: []string{ataFile, adrFile, esmFile, rfFile, nfFile, dmFile}, OutputFile: tlFile, DocTypeOutput: "LIVE", PromptName: "timeline", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_SCOPE_AND_VISION", Index: 10, InputFiles: []string{ataFile, adrFile, rfFile, nfFile, dmFile}, OutputFile: svFile, DocTypeOutput: "LIVE", PromptName: "scopeAndVision", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_PROJECT_README", Index: 11, InputFiles: []string{ataFile, adrFile, svFile}, OutputFile: rmFile, DocTypeOutput: "LIVE", PromptName: "readme", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
			{CycleID: c.ID, Name: "UPDATE_CURRENT_STATE", Index: 12, InputFiles: []string{ataFile, adrFile, rfFile, nfFile, dmFile, svFile}, OutputFile: csFile, DocTypeOutput: "LIVE", PromptName: "currentState", Status: enums.PhaseStatusPending, ProposalState: "NOT_GENERATED", StartedAt: now},
		}

		for idx, ph := range phases {
			ins, err := s.phaseRepo.Insert(ph)
			if err != nil {
				return err
			}
			if idx == 0 {
				firstPhase = ins
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &insertedCycle, &firstPhase, nil
}

func (s *CycleService) next(cycle *entities.Cycle) (*entities.Cycle, *entities.Phase, error) {
	if cycle.CurrentPhaseIndex < cycle.PhaseCount {
		nextIdx := cycle.CurrentPhaseIndex + 1
		if err := s.cycleRepo.UpdatePhaseIndex(cycle.ID, nextIdx); err != nil {
			return nil, nil, err
		}
	} else {
		if err := s.cycleRepo.UpdateStatus(cycle.ID, enums.CycleStatusAwaiting, ""); err != nil {
			return nil, nil, err
		}
	}
	updatedCycle, err := s.cycleRepo.GetByID(cycle.ID)
	if err != nil || updatedCycle == nil {
		return nil, nil, fmt.Errorf("Ciclo não encontrado após transição")
	}
	phase, err := s.phaseRepo.GetByIndex(updatedCycle.ID, updatedCycle.CurrentPhaseIndex)
	if err != nil {
		return nil, nil, err
	}
	return updatedCycle, phase, nil
}

func (s *CycleService) StartInit(ctx context.Context, prompt string, files []string, forceGuided, autoApprove bool) (*CycleActionResult, error) {
	return s.startCycleInternal(ctx, true, prompt, files, forceGuided, autoApprove)
}

func (s *CycleService) StartCycle(ctx context.Context, prompt string, files []string, forceGuided, autoApprove bool) (*CycleActionResult, error) {
	return s.startCycleInternal(ctx, false, prompt, files, forceGuided, autoApprove)
}

func (s *CycleService) startCycleInternal(ctx context.Context, isInit bool, prompt string, files []string, forceGuided, autoApprove bool) (*CycleActionResult, error) {
	if _, err := s.reconstructor.Reconstruct(); err != nil {
		return nil, err
	}
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}

	var cycle *entities.Cycle
	var phase *entities.Phase
	if isInit {
		cycle, phase, err = s.BeginInitialization(project.ID, cfg)
	} else {
		cycle, phase, err = s.Begin(project.ID, cfg)
	}
	if err != nil {
		return nil, err
	}

	if autoApprove {
		_ = s.cycleRepo.UpdateAutoMode(cycle.ID, enums.AutoModeApproveAll)
		cycle.AutoMode = enums.AutoModeApproveAll
	}

	if strings.TrimSpace(prompt) != "" {
		now := time.Now().UTC().Format(time.RFC3339)
		_, _ = s.artifactRepo.Insert(entities.CycleArtifact{
			CycleID:        cycle.ID,
			CanonicalName:  "prompt",
			CanonicalType:  "info",
			CurrentContent: prompt,
			StartedAt:      now,
			UpdatedAt:      now,
		})
	}

	return s.executeOrGuidePhase(ctx, project, cfg, cycle, phase, "", files, forceGuided)
}

func (s *CycleService) executeOrGuidePhase(
	ctx context.Context,
	project *entities.Project,
	cfg entities.MedeConfigModel,
	cycle *entities.Cycle,
	phase *entities.Phase,
	customPrompt string,
	files []string,
	forceGuided bool,
) (*CycleActionResult, error) {
	if cycle.Status != enums.CycleStatusOpen || phase == nil {
		txt := s.statusSvc.Generate(project, cycle, phase, nil)
		return &CycleActionResult{Text: txt, CycleStatus: cycle.Status}, nil
	}

	guided, req, err := s.phaseConvSvc.PreparePhasePrompt(project, cfg, cycle, phase, customPrompt, files)
	if err != nil {
		return nil, err
	}

	if s.IsGuidedMode(cfg, forceGuided) {
		_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingSubmission, "")
		txt := s.formatGuidedText(project, cycle, phase, guided)
		return &CycleActionResult{
			Text:         txt,
			GuidedPrompt: guided,
			CycleStatus:  cycle.Status,
		}, nil
	}

	rawResp, err := s.phaseConvSvc.llmRunner.GenerateText(ctx, cfg, req)
	if err != nil {
		return nil, err
	}

	cs, err := s.phaseConvSvc.ProcessPhaseResponse(project, cfg, cycle, phase, req.UserPrompt, rawResp)
	if err != nil {
		return nil, err
	}
	refreshedPhase, _ := s.phaseRepo.GetByID(phase.ID)
	if refreshedPhase == nil {
		refreshedPhase = phase
	}
	txt := s.statusSvc.Generate(project, cycle, refreshedPhase, cs)
	return &CycleActionResult{Text: txt, CycleStatus: cycle.Status}, nil
}

// SubmitProposal validates a proposal generated by the calling LLM in Guided
// Mode, computes diffs/deterministic blocks, and if autoApprove/APPROVE_ALL is
// active, applies, approves, advances, and returns the next GuidedPhasePrompt.
func (s *CycleService) SubmitProposal(ctx context.Context, rawContent string, autoApprove bool) (*CycleActionResult, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return nil, fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	if cycle.Status != enums.CycleStatusOpen {
		return nil, fmt.Errorf("O ciclo atual não está aberto (status: %s)", cycle.Status)
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return nil, fmt.Errorf("Fase não encontrada")
	}

	if autoApprove && cycle.AutoMode != enums.AutoModeApproveAll {
		_ = s.cycleRepo.UpdateAutoMode(cycle.ID, enums.AutoModeApproveAll)
		cycle.AutoMode = enums.AutoModeApproveAll
	}

	cs, err := s.phaseConvSvc.ProcessPhaseResponse(project, cfg, cycle, phase, "", rawContent)
	if err != nil {
		return nil, err
	}

	refreshedPhase, _ := s.phaseRepo.GetByID(phase.ID)
	if refreshedPhase == nil {
		refreshedPhase = phase
	}

	if cycle.AutoMode == enums.AutoModeApproveAll || autoApprove {
		if cs != nil && refreshedPhase.Status == enums.PhaseStatusRefining {
			if _, err := s.phaseConvSvc.ApplyAll(refreshedPhase, cs); err != nil {
				return nil, err
			}
		}
		if err := s.phaseConvSvc.ApplyExtractBacklog(refreshedPhase); err != nil {
			return nil, err
		}
		_ = s.phaseRepo.UpdateStatus(refreshedPhase.ID, enums.PhaseStatusApproved, time.Now().UTC().Format(time.RFC3339))
		s.recordEvent(project.ID, cycle.ID, refreshedPhase.ID, "phase.approve", fmt.Sprintf("Fase %s aprovada (auto-loop)", refreshedPhase.Name))

		nextCycle, nextPhase, err := s.next(cycle)
		if err != nil {
			return nil, err
		}
		if nextCycle.Status == enums.CycleStatusOpen && nextPhase != nil {
			return s.executeOrGuidePhase(ctx, project, cfg, nextCycle, nextPhase, "", nil, true)
		}
		txt := s.statusSvc.Generate(project, nextCycle, nextPhase, nil)
		return &CycleActionResult{Text: txt, CycleStatus: nextCycle.Status}, nil
	}

	txt := s.statusSvc.Generate(project, cycle, refreshedPhase, cs)
	return &CycleActionResult{Text: txt, CycleStatus: cycle.Status}, nil
}

func (s *CycleService) GetCurrentGuidedPrompt() (*entities.GuidedPhasePrompt, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return nil, fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return nil, fmt.Errorf("Fase não encontrada")
	}
	guided, _, err := s.phaseConvSvc.PreparePhasePrompt(project, cfg, cycle, phase, "", nil)
	return guided, err
}

func (s *CycleService) Approve(ctx context.Context, all bool, forceGuided bool) (*CycleActionResult, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return nil, fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return nil, fmt.Errorf("Fase não encontrada")
	}
	cs, _ := s.changeSetRepo.GetCurrent(phase.ID)

	if all {
		if phase.Status != enums.PhaseStatusRefining && phase.Status != enums.PhaseStatusAwaitingApproval && phase.Status != enums.PhaseStatusAwaitingSubmission {
			return nil, fmt.Errorf("Status da fase inválido: %s", phase.Status)
		}
		_ = s.cycleRepo.UpdateAutoMode(cycle.ID, enums.AutoModeApproveAll)
		cycle.AutoMode = enums.AutoModeApproveAll

		if s.IsGuidedMode(cfg, forceGuided) {
			if phase.Status == enums.PhaseStatusAwaitingSubmission {
				return s.executeOrGuidePhase(ctx, project, cfg, cycle, phase, "", nil, true)
			}
			if cs != nil && phase.Status == enums.PhaseStatusRefining {
				if _, err := s.phaseConvSvc.ApplyAll(phase, cs); err != nil {
					return nil, err
				}
			}
			_ = s.phaseConvSvc.ApplyExtractBacklog(phase)
			_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusApproved, time.Now().UTC().Format(time.RFC3339))
			nextCycle, nextPhase, err := s.next(cycle)
			if err != nil {
				return nil, err
			}
			return s.executeOrGuidePhase(ctx, project, cfg, nextCycle, nextPhase, "", nil, true)
		}

		for i := cycle.CurrentPhaseIndex; i <= cycle.PhaseCount; i++ {
			if cs != nil && phase.Status == enums.PhaseStatusRefining {
				if _, err := s.phaseConvSvc.ApplyAll(phase, cs); err != nil {
					return nil, err
				}
			}
			_ = s.phaseConvSvc.ApplyExtractBacklog(phase)
			_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusApproved, time.Now().UTC().Format(time.RFC3339))
			nextCycle, nextPhase, err := s.next(cycle)
			if err != nil {
				return nil, err
			}
			cycle, phase = nextCycle, nextPhase
			if cycle.Status == enums.CycleStatusOpen && phase != nil {
				res, err := s.executeOrGuidePhase(ctx, project, cfg, cycle, phase, "", nil, false)
				if err != nil {
					return nil, err
				}
				_ = res
				cs, _ = s.changeSetRepo.GetCurrent(phase.ID)
				phase, _ = s.phaseRepo.GetByID(phase.ID)
			} else {
				cs = nil
			}
		}
		txt := s.statusSvc.Generate(project, cycle, phase, cs)
		return &CycleActionResult{Text: txt, CycleStatus: cycle.Status}, nil
	}

	if phase.Status != enums.PhaseStatusAwaitingApproval {
		return nil, fmt.Errorf("A fase não está aguardando aprovação (status atual: %s)", phase.Status)
	}
	if err := s.phaseConvSvc.ApplyExtractBacklog(phase); err != nil {
		return nil, err
	}
	_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusApproved, time.Now().UTC().Format(time.RFC3339))
	s.recordEvent(project.ID, cycle.ID, phase.ID, "phase.approve", fmt.Sprintf("Fase %s aprovada", phase.Name))

	nextCycle, nextPhase, err := s.next(cycle)
	if err != nil {
		return nil, err
	}
	return s.executeOrGuidePhase(ctx, project, cfg, nextCycle, nextPhase, "", nil, forceGuided)
}

func (s *CycleService) Reject(ctx context.Context, all bool, forceGuided bool) (*CycleActionResult, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return nil, fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return nil, fmt.Errorf("Fase não encontrada")
	}

	// Special ATA rule: rejecting GENERATE_MEETING aborts the entire cycle and restores snapshot.
	if phase.PromptName == "meeting" {
		if err := s.RestoreBackup(cycle.ID); err != nil {
			return nil, err
		}
		if err := s.ClearCycle(cycle.ID); err != nil {
			return nil, err
		}
		return &CycleActionResult{
			Text:        "Ata rejeitada: ciclo encerrado e snapshot restaurado.",
			CycleStatus: enums.CycleStatusClosed,
		}, nil
	}

	if all {
		_ = s.cycleRepo.UpdateAutoMode(cycle.ID, enums.AutoModeRejectAll)
		for i := cycle.CurrentPhaseIndex; i <= cycle.PhaseCount; i++ {
			cs, _ := s.changeSetRepo.GetCurrent(phase.ID)
			if cs != nil && phase.Status == enums.PhaseStatusRefining {
				_, _ = s.phaseConvSvc.DiscardAll(phase, cs)
			}
			_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusRejected, time.Now().UTC().Format(time.RFC3339))
			nextCycle, nextPhase, err := s.next(cycle)
			if err != nil {
				return nil, err
			}
			cycle, phase = nextCycle, nextPhase
			if cycle.Status != enums.CycleStatusOpen || phase == nil {
				break
			}
		}
		txt := s.statusSvc.Generate(project, cycle, phase, nil)
		return &CycleActionResult{Text: txt, CycleStatus: cycle.Status}, nil
	}

	cs, _ := s.changeSetRepo.GetCurrent(phase.ID)
	if cs != nil && phase.Status == enums.PhaseStatusRefining {
		_, _ = s.phaseConvSvc.DiscardAll(phase, cs)
	}
	_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusRejected, time.Now().UTC().Format(time.RFC3339))
	s.recordEvent(project.ID, cycle.ID, phase.ID, "phase.reject", fmt.Sprintf("Fase %s rejeitada", phase.Name))

	nextCycle, nextPhase, err := s.next(cycle)
	if err != nil {
		return nil, err
	}
	return s.executeOrGuidePhase(ctx, project, cfg, nextCycle, nextPhase, "", nil, forceGuided)
}

func (s *CycleService) Refine(ctx context.Context, prompt string, files []string, forceGuided bool) (*CycleActionResult, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return nil, fmt.Errorf("Projeto não encontrado")
	}
	cfg, err := s.getConfig(project.ID)
	if err != nil {
		return nil, err
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return nil, fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return nil, fmt.Errorf("Fase não encontrada")
	}
	return s.executeOrGuidePhase(ctx, project, cfg, cycle, phase, prompt, files, forceGuided)
}

func (s *CycleService) Reset(ctx context.Context) (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	phase, err := s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
	if err != nil || phase == nil {
		return "", fmt.Errorf("Fase não encontrada")
	}

	err = s.uow.Transactional(func() error {
		_ = s.chunkRepo.DeleteFromPhase(phase.ID)
		_ = s.changeSetRepo.DeleteFromPhase(phase.ID)
		_ = s.attRepo.DeleteFromPhase(phase.ID)
		_ = s.convRepo.DeleteFromPhase(phase.ID)
		if phase.OutputFile != "" {
			if art, _ := s.artifactRepo.GetFromPath(cycle.ID, phase.OutputFile); art != nil {
				_ = s.artifactRepo.UpdateContent(art.ID, art.BackupContent)
				if strings.TrimSpace(art.BackupContent) == "" && art.CanonicalType == "HISTORICAL" {
					_ = s.fsRepo.DeleteFile(art.ArtifactPath)
				} else if art.BackupContent != "" {
					_ = s.fsRepo.WriteFile(art.ArtifactPath, art.BackupContent)
				}
			}
		}
		_ = s.phaseRepo.UpdateProposalState(phase.ID, "NOT_GENERATED")
		return s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingSubmission, "")
	})
	if err != nil {
		return "", err
	}
	refreshed, _ := s.phaseRepo.GetByID(phase.ID)
	return s.statusSvc.Generate(project, cycle, refreshed, nil), nil
}

func (s *CycleService) Retry(ctx context.Context, forceGuided bool) (*CycleActionResult, error) {
	return s.Refine(ctx, "", nil, forceGuided)
}

func (s *CycleService) Commit() (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	if cycle.Status != enums.CycleStatusAwaiting {
		return "", fmt.Errorf("O ciclo ainda não concluiu todas as fases (status: %s)", cycle.Status)
	}
	if err := s.ClearCycle(cycle.ID); err != nil {
		return "", err
	}
	cycle.Status = enums.CycleStatusClosed
	return s.statusSvc.SuccessCommit(project, cycle), nil
}

func (s *CycleService) Rollback() (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil || project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil || cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}
	if err := s.RestoreBackup(cycle.ID); err != nil {
		return "", err
	}
	if err := s.ClearCycle(cycle.ID); err != nil {
		return "", err
	}
	cycle.Status = enums.CycleStatusClosed
	return s.statusSvc.SuccessRollback(project, cycle), nil
}

func (s *CycleService) recordEvent(projectID, cycleID, phaseID int64, eventType, message string) {
	if s.eventRepo == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{"cycleId": cycleID, "phaseId": phaseID})
	_, _ = s.eventRepo.Insert(entities.OperationalEvent{
		ProjectID:   projectID,
		CycleID:     &cycleID,
		PhaseID:     &phaseID,
		EventType:   eventType,
		Message:     message,
		PayloadJSON: string(payload),
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *CycleService) formatGuidedText(project *entities.Project, cycle *entities.Cycle, phase *entities.Phase, g *entities.GuidedPhasePrompt) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("=== MODO GUIADO (SEM API KEY) — FASE %d/%d: %s ===\n", g.PhaseIndex, g.PhaseCount, g.PhaseName))
	sb.WriteString(fmt.Sprintf("Projeto: %s | Arquivo Alvo: %s | Formato Esperado: %s\n\n", project.Name, g.TargetFile, g.ExpectedFormat))
	sb.WriteString("[DIRETIVA DE EXECUÇÃO]\n" + g.ExecutionDirective + "\n\n")
	sb.WriteString("[ISOLAMENTO DE CONTEXTO]\n" + g.ContextIsolationDirective + "\n\n")
	if g.AutoLoopDirective != "" {
		sb.WriteString("[AUTO-LOOP]\n" + g.AutoLoopDirective + "\n\n")
	}
	sb.WriteString("--- SYSTEM PROMPT ---\n" + g.SystemPrompt + "\n\n")
	sb.WriteString("--- USER PROMPT ---\n" + g.UserPrompt + "\n")
	return sb.String()
}
