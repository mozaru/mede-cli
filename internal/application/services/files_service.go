package services

import (
	"fmt"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

type FilesService struct {
	projectRepo  interfaces.IProjectRepository
	configRepo   interfaces.IProjectConfigRepository
	cycleRepo    interfaces.ICycleRepository
	artifactRepo interfaces.ICycleArtifactRepository
}

func NewFilesService(
	projectRepo interfaces.IProjectRepository,
	configRepo interfaces.IProjectConfigRepository,
	cycleRepo interfaces.ICycleRepository,
	artifactRepo interfaces.ICycleArtifactRepository,
) *FilesService {
	return &FilesService{
		projectRepo:  projectRepo,
		configRepo:   configRepo,
		cycleRepo:    cycleRepo,
		artifactRepo: artifactRepo,
	}
}

func (s *FilesService) List(backup bool) (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil {
		return "", err
	}
	if project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil {
		return "", err
	}
	if cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}

	arts, err := s.artifactRepo.List(cycle.ID)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, a := range arts {
		if a.CanonicalType == "info" {
			continue
		}
		if backup {
			if strings.TrimSpace(a.BackupContent) != "" {
				sb.WriteString(a.ArtifactPath + "\n")
			}
		} else if a.BackupContent != a.CurrentContent {
			sb.WriteString(a.ArtifactPath + "\n")
		}
	}
	return sb.String(), nil
}

func (s *FilesService) Diff(file string) (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil {
		return "", err
	}
	if project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil {
		return "", err
	}
	if cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}

	arts, err := s.artifactRepo.List(cycle.ID)
	if err != nil {
		return "", err
	}
	for _, a := range arts {
		if a.ArtifactPath == file {
			if a.BackupContent == a.CurrentContent {
				return "No diffs found", nil
			}
			chunks := shared.GenerateDiff(a.BackupContent, a.CurrentContent)
			if len(chunks) == 0 {
				return "No diffs found", nil
			}
			var parts []string
			for _, c := range chunks {
				parts = append(parts, c.Location+"\n"+c.Content)
			}
			return strings.Join(parts, "\n\n"), nil
		}
	}
	return "", fmt.Errorf("arquivo não encontrado: %s", file)
}

func (s *FilesService) Cat(file string, backup bool) (string, error) {
	project, err := s.projectRepo.GetFirst()
	if err != nil {
		return "", err
	}
	if project == nil {
		return "", fmt.Errorf("Projeto não encontrado")
	}
	cycle, err := s.cycleRepo.GetCurrent(project.ID)
	if err != nil {
		return "", err
	}
	if cycle == nil {
		return "", fmt.Errorf("Nenhum ciclo ativo no projeto atual")
	}

	arts, err := s.artifactRepo.List(cycle.ID)
	if err != nil {
		return "", err
	}
	for _, a := range arts {
		if a.ArtifactPath == file {
			if backup && strings.TrimSpace(a.BackupContent) == "" {
				return "O arquivo não existia no snapshot inicial", nil
			}
			if backup {
				return a.BackupContent, nil
			}
			return a.CurrentContent, nil
		}
	}
	return "", fmt.Errorf("arquivo não encontrado: %s", file)
}
