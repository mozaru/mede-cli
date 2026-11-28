package services

import (
	"fmt"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

type StatusService struct {
	projectRepo   interfaces.IProjectRepository
	cycleRepo     interfaces.ICycleRepository
	phaseRepo     interfaces.IPhaseRepository
	changeSetRepo interfaces.IChangeSetRepository
	artifactRepo  interfaces.ICycleArtifactRepository
	reconstructor *ProjectReconstructionService
}

func NewStatusService(
	projectRepo interfaces.IProjectRepository,
	cycleRepo interfaces.ICycleRepository,
	phaseRepo interfaces.IPhaseRepository,
	changeSetRepo interfaces.IChangeSetRepository,
	artifactRepo interfaces.ICycleArtifactRepository,
	reconstructor *ProjectReconstructionService,
) *StatusService {
	return &StatusService{
		projectRepo:   projectRepo,
		cycleRepo:     cycleRepo,
		phaseRepo:     phaseRepo,
		changeSetRepo: changeSetRepo,
		artifactRepo:  artifactRepo,
		reconstructor: reconstructor,
	}
}

func (s *StatusService) ShowStatus() (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil {
		return "", err
	}
	if project == nil && s.reconstructor != nil {
		if _, err := s.reconstructor.Reconstruct(); err != nil {
			return "", err
		}
		project, err = s.projectRepo.GetFirst()
		if err != nil {
			return "", err
		}
	}
	if project == nil {
		return shared.T("Projeto não iniciado!"), nil
	}

	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil {
		return "", err
	}
	var phase *entities.Phase
	var changeSet *entities.ChangeSet
	if cycle != nil {
		phase, err = s.phaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex)
		if err != nil {
			return "", err
		}
		if phase != nil {
			changeSet, err = s.changeSetRepo.GetCurrent(phase.ID)
			if err != nil {
				return "", err
			}
		}
	}

	return s.Generate(project, cycle, phase, changeSet), nil
}

func (s *StatusService) Generate(project *entities.Project, cycle *entities.Cycle, phase *entities.Phase, changeSet *entities.ChangeSet) string {
	origLang := shared.Language()
	if project.DocumentationLanguage != "" {
		shared.SetLanguage(project.DocumentationLanguage)
	}
	defer shared.SetLanguage(origLang)

	phaseState := "--"
	proposalState := "--"
	if phase != nil {
		phaseState = s.phaseStateText(phase)
		proposalState = s.proposalStateText(phase)
	}

	autoMode := "--"
	stepStr := "--"
	cycleStatusStr := "--"
	changedFiles := "--"
	createdFiles := "--"
	actions := ""
	if cycle != nil {
		autoMode = s.autoModeText(cycle)
		stepStr = fmt.Sprintf("%d/%d", cycle.CurrentPhaseIndex, cycle.PhaseCount)
		cycleStatusStr = cycle.Status
		changed, created := s.countModifiedArtifacts(cycle.ID)
		changedFiles = fmt.Sprintf("%d", changed)
		createdFiles = fmt.Sprintf("%d", created)
		actions = s.availableActions(cycle, phase)
	}

	artifactName := "-"
	changeSetInfo := "-"
	if changeSet != nil {
		artifactName = changeSet.FileName
		changeSetInfo = fmt.Sprintf("%d/%d", changeSet.CurrentChangeChunkIndex, changeSet.ChangeChunkCount)
	}

	var sb strings.Builder
	if cycle != nil && phase != nil {
		sb.WriteString("\n")
		sb.WriteString(fmt.Sprintf("    %s        : %s\n", shared.T("Cycle"), cycle.Status))
		sb.WriteString(fmt.Sprintf("    %s        : %s\n", shared.T("Phase"), phase.Name))
		sb.WriteString(fmt.Sprintf("    %s     : %s\n", shared.T("Artifact"), artifactName))
		sb.WriteString(fmt.Sprintf("    %s        : %s\n", shared.T("State"), phaseState))
		sb.WriteString(fmt.Sprintf("    %s     : %s\n", shared.T("Proposal"), proposalState))
		sb.WriteString(fmt.Sprintf("    %s: %s\n", shared.T("Changed files"), changedFiles))
		sb.WriteString(fmt.Sprintf("    %s: %s\n", shared.T("Created files"), createdFiles))
		sb.WriteString(fmt.Sprintf("    %s    : %s\n\n", shared.T("Auto-mode"), autoMode))
	}

	sb.WriteString(fmt.Sprintf("      %s : %s\n", shared.T("Project"), project.Name))
	sb.WriteString(fmt.Sprintf("      %s     : %s\n", shared.T("RootPath"), project.RootProjectPath))
	sb.WriteString(fmt.Sprintf("      %s     : %s\n", shared.T("DocsPath"), project.DocsRootPath))
	sb.WriteString(fmt.Sprintf("      %s     : %s\n", shared.T("Language"), project.DocumentationLanguage))
	sb.WriteString(fmt.Sprintf("      %s        : %s\n", shared.T("Cycle"), cycleStatusStr))
	sb.WriteString(fmt.Sprintf("      %s         : %s\n", shared.T("Step"), stepStr))
	sb.WriteString(fmt.Sprintf("      %s    : %s\n\n", shared.T("ChangeSet"), changeSetInfo))
	sb.WriteString(fmt.Sprintf("    %s\n", shared.T("Available actions:")))
	sb.WriteString(actions)
	return sb.String()
}

func (s *StatusService) phaseStateText(phase *entities.Phase) string {
	switch phase.Status {
	case enums.PhaseStatusAwaitingSubmission:
		return "aguardando submissão da LLM (submit)"
	case enums.PhaseStatusRefining:
		return shared.T("aguardando refine")
	case enums.PhaseStatusAwaitingApproval:
		return shared.T("aguardando approve/reject")
	case enums.PhaseStatusApproved:
		return shared.T("aprovada")
	case enums.PhaseStatusRejected:
		return shared.T("rejeitada")
	default:
		return phase.Status
	}
}

func (s *StatusService) proposalStateText(phase *entities.Phase) string {
	switch phase.ProposalState {
	case "EMPTY":
		return shared.T("vazia")
	case "NON_EMPTY":
		return shared.T("não vazia")
	default:
		return shared.T("não gerada")
	}
}

func (s *StatusService) autoModeText(cycle *entities.Cycle) string {
	switch cycle.AutoMode {
	case enums.AutoModeApproveAll:
		return "approve-all"
	case enums.AutoModeRejectAll:
		return "reject-all"
	default:
		return "none"
	}
}

func (s *StatusService) countModifiedArtifacts(cycleID int64) (changed int, created int) {
	arts, err := s.artifactRepo.List(cycleID)
	if err != nil {
		return 0, 0
	}
	for _, a := range arts {
		if a.CanonicalType == "info" {
			continue
		}
		if strings.TrimSpace(a.BackupContent) == "" && strings.TrimSpace(a.CurrentContent) != "" {
			created++
		} else if strings.TrimSpace(a.BackupContent) != "" && a.BackupContent != a.CurrentContent {
			changed++
		}
	}
	return changed, created
}

func (s *StatusService) availableActions(cycle *entities.Cycle, phase *entities.Phase) string {
	var actions []string
	if cycle.Status == enums.CycleStatusOpen && phase != nil {
		switch phase.Status {
		case enums.PhaseStatusAwaitingSubmission:
			actions = append(actions, "    - submit (-f <arquivo> | --stdin)", "    - rollback")
		case enums.PhaseStatusRefining:
			actions = append(actions, "    - apply <all>", "    - discard <all>", "    - pending", "    - rollback")
		case enums.PhaseStatusAwaitingApproval:
			actions = append(actions, "    - refine", "    - approve <all>", "    - reject <all>", "    - rollback")
		}
	} else if cycle.Status == enums.CycleStatusAwaiting {
		actions = append(actions, "    - validate", "    - commit", "    - rollback")
	}
	if len(actions) == 0 {
		return ""
	}
	return strings.Join(actions, "\n") + "\n"
}

func (s *StatusService) SuccessCommit(project *entities.Project, cycle *entities.Cycle) string {
	return fmt.Sprintf("%s %s\n  %s : %s\n  %s\n", shared.T("Cycle"), cycle.Status, shared.T("Project"), project.Name, shared.T("Commit successful."))
}

func (s *StatusService) SuccessRollback(project *entities.Project, cycle *entities.Cycle) string {
	return fmt.Sprintf("%s %s\n  %s : %s\n  %s\n", shared.T("Cycle"), cycle.Status, shared.T("Project"), project.Name, shared.T("Rollback successful."))
}
