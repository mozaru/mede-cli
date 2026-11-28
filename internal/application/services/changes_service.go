package services

import (
	"fmt"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type ChangesService struct {
	projectRepo   interfaces.IProjectRepository
	cycleRepo     interfaces.ICycleRepository
	phaseRepo     interfaces.IPhaseRepository
	changeSetRepo interfaces.IChangeSetRepository
	chunkRepo     interfaces.IChangeChunkRepository
	phaseConvSvc  *PhaseConversationService
	statusSvc     *StatusService
}

func NewChangesService(
	projectRepo interfaces.IProjectRepository,
	cycleRepo interfaces.ICycleRepository,
	phaseRepo interfaces.IPhaseRepository,
	changeSetRepo interfaces.IChangeSetRepository,
	chunkRepo interfaces.IChangeChunkRepository,
	phaseConvSvc *PhaseConversationService,
	statusSvc *StatusService,
) *ChangesService {
	return &ChangesService{
		projectRepo:   projectRepo,
		cycleRepo:     cycleRepo,
		phaseRepo:     phaseRepo,
		changeSetRepo: changeSetRepo,
		chunkRepo:     chunkRepo,
		phaseConvSvc:  phaseConvSvc,
		statusSvc:     statusSvc,
	}
}

func (s *ChangesService) Pending(all bool) (string, error) {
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
	cs, err := s.changeSetRepo.GetCurrent(phase.ID)
	if err != nil || cs == nil {
		return "Nenhum trecho-diff pendente.", nil
	}

	chunks, err := s.chunkRepo.List(cs.ID)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, c := range chunks {
		if c.Status != enums.ChunkStatusAwaitingApproval {
			continue
		}
		if !all && c.Index != cs.CurrentChangeChunkIndex {
			continue
		}
		sb.WriteString(fmt.Sprintf("[%d] %s\n%s\nstatus: %s\n%s\n\n", c.Index, cs.FileName, c.BlockLocation, c.Status, c.ChangeContent))
	}
	if sb.Len() == 0 {
		return "Nenhum trecho-diff pendente.", nil
	}
	return sb.String(), nil
}

func (s *ChangesService) Apply(all bool) (string, error) {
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
	cs, err := s.changeSetRepo.GetCurrent(phase.ID)
	if err != nil || cs == nil {
		return "", fmt.Errorf("Nenhum change-set pendente")
	}

	var updatedCS *entitiesChangeSetAlias
	if all {
		updatedCS, err = s.phaseConvSvc.ApplyAll(phase, cs)
	} else {
		updatedCS, err = s.phaseConvSvc.Apply(phase, cs)
	}
	if err != nil {
		return "", err
	}
	refreshedPhase, _ := s.phaseRepo.GetByID(phase.ID)
	if refreshedPhase == nil {
		refreshedPhase = phase
	}
	return s.statusSvc.Generate(project, cycle, refreshedPhase, updatedCS), nil
}

func (s *ChangesService) Discard(all bool) (string, error) {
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
	cs, err := s.changeSetRepo.GetCurrent(phase.ID)
	if err != nil || cs == nil {
		return "", fmt.Errorf("Nenhum change-set pendente")
	}

	var updatedCS *entitiesChangeSetAlias
	if all {
		updatedCS, err = s.phaseConvSvc.DiscardAll(phase, cs)
	} else {
		updatedCS, err = s.phaseConvSvc.Discard(phase, cs)
	}
	if err != nil {
		return "", err
	}
	refreshedPhase, _ := s.phaseRepo.GetByID(phase.ID)
	if refreshedPhase == nil {
		refreshedPhase = phase
	}
	return s.statusSvc.Generate(project, cycle, refreshedPhase, updatedCS), nil
}
