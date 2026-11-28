package services

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

type ConfigService struct {
	projectRoot    string
	fsRepo         interfaces.IFileSystemRepository
	reconstructor  *ProjectReconstructionService
}

func NewConfigService(
	projectRoot string,
	fsRepo interfaces.IFileSystemRepository,
	reconstructor *ProjectReconstructionService,
) *ConfigService {
	return &ConfigService{
		projectRoot:   projectRoot,
		fsRepo:        fsRepo,
		reconstructor: reconstructor,
	}
}

func (s *ConfigService) Show() (string, error) {
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	if !s.fsRepo.Exists(cfgPath) {
		return "", fmt.Errorf("arquivo mede.config.json não encontrado em %s (use 'mede-cli config init')", s.projectRoot)
	}
	content, err := s.fsRepo.ReadFile(cfgPath)
	if err != nil {
		return "", err
	}
	if _, err := shared.ParseMedeConfig(content); err != nil {
		return "", err
	}
	return content, nil
}

func (s *ConfigService) Init() (string, error) {
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	if s.fsRepo.Exists(cfgPath) {
		return "", fmt.Errorf("mede.config.json já existe em %s", cfgPath)
	}
	def := shared.DefaultMedeConfig()
	b, err := json.MarshalIndent(def, "", "  ")
	if err != nil {
		return "", err
	}
	content := string(b) + "\n"
	if err := s.fsRepo.WriteFile(cfgPath, content); err != nil {
		return "", err
	}
	if _, err := s.reconstructor.Reconstruct(); err != nil {
		return "", err
	}
	return fmt.Sprintf("Arquivo mede.config.json criado com sucesso em %s", cfgPath), nil
}

func (s *ConfigService) Apply() (string, error) {
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	if !s.fsRepo.Exists(cfgPath) {
		return "", fmt.Errorf("arquivo mede.config.json não encontrado em %s", cfgPath)
	}
	content, err := s.fsRepo.ReadFile(cfgPath)
	if err != nil {
		return "", err
	}
	if _, err := shared.ParseMedeConfig(content); err != nil {
		return "", err
	}
	if _, err := s.reconstructor.Reconstruct(); err != nil {
		return "", err
	}
	return "Configuração aplicada e sincronizada com sucesso.", nil
}
