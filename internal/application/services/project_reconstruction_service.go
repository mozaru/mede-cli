package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

type ReconstructionResult struct {
	ConfigCreated                  bool   `json:"configCreated"`
	ConfigPath                     string `json:"configPath"`
	ProjectID                      int64  `json:"projectId"`
	ProjectName                    string `json:"projectName"`
	ProjectCreated                 bool   `json:"projectCreated"`
	ProjectUpdated                 bool   `json:"projectUpdated"`
	ReadmeFound                    bool   `json:"readmeFound"`
	InitialUnderstandingFound      bool   `json:"initialUnderstandingFound"`
	CurrentStateFound              bool   `json:"currentStateFound"`
	BacklogItemsRebuilt            int    `json:"backlogItemsRebuilt"`
	BacklogSequenceCountersRebuilt int    `json:"backlogSequenceCountersRebuilt"`
	ProjectNameSource              string `json:"projectNameSource"`
}

type ProjectReconstructionService struct {
	projectRoot    string
	fsRepo         interfaces.IFileSystemRepository
	projectRepo    interfaces.IProjectRepository
	configRepo     interfaces.IProjectConfigRepository
	backlogRepo    interfaces.IBacklogRepository
	countersRepo   interfaces.IBacklogInterventionCountersRepository
	currentParser  *shared.CurrentStateParser
	initialParser  *shared.InitialUnderstandingParser
}

func NewProjectReconstructionService(
	projectRoot string,
	fsRepo interfaces.IFileSystemRepository,
	projectRepo interfaces.IProjectRepository,
	configRepo interfaces.IProjectConfigRepository,
	backlogRepo interfaces.IBacklogRepository,
	countersRepo interfaces.IBacklogInterventionCountersRepository,
) *ProjectReconstructionService {
	return &ProjectReconstructionService{
		projectRoot:   projectRoot,
		fsRepo:        fsRepo,
		projectRepo:   projectRepo,
		configRepo:    configRepo,
		backlogRepo:   backlogRepo,
		countersRepo:  countersRepo,
		currentParser: shared.NewCurrentStateParser(fsRepo),
		initialParser: shared.NewInitialUnderstandingParser(fsRepo),
	}
}

var h1TitleRe = regexp.MustCompile(`(?m)^#\s+(.+)$`)

func (s *ProjectReconstructionService) Reconstruct() (*ReconstructionResult, error) {
	configPath := filepath.Join(s.projectRoot, "mede.config.json")
	configCreated := !s.fsRepo.Exists(configPath)

	var rawConfig string
	var cfg entities.MedeConfigModel
	if !configCreated {
		var err error
		rawConfig, err = s.fsRepo.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("read mede.config.json: %w", err)
		}
		cfg, err = shared.ParseMedeConfig(rawConfig)
		if err != nil {
			return nil, err
		}
	} else {
		cfg = shared.DefaultMedeConfig()
		b, _ := json.MarshalIndent(cfg, "", "  ")
		rawConfig = string(b)
	}

	shared.SetLanguage(cfg.Language)

	docsRootPath := filepath.Join(s.projectRoot, cfg.DocsRoot)
	readmePath := filepath.Join(docsRootPath, cfg.FileNames.Readme)
	initialPath := filepath.Join(docsRootPath, cfg.FileNames.InitialUnderstanding)
	currentStatePath := filepath.Join(docsRootPath, cfg.FileNames.CurrentState)

	readmeFound := s.fsRepo.Exists(readmePath)
	initialFound := s.fsRepo.Exists(initialPath)
	currentStateFound := s.fsRepo.Exists(currentStatePath)

	now := time.Now().UTC().Format(time.RFC3339)
	project, err := s.projectRepo.GetFirst()
	if err != nil {
		return nil, err
	}

	projectCreated := false
	projectUpdated := false
	if project == nil {
		inserted, err := s.projectRepo.Insert(entities.Project{
			Name:                  cfg.ProjectName,
			RootProjectPath:       s.projectRoot,
			DocsRootPath:          docsRootPath,
			DocumentationLanguage: cfg.Language,
			CreatedAt:             now,
			UpdatedAt:             now,
		})
		if err != nil {
			return nil, err
		}
		project = &inserted
		projectCreated = true
	}

	sum := sha256.Sum256([]byte(rawConfig))
	hashHex := hex.EncodeToString(sum[:])

	existingCfg, err := s.configRepo.GetCurrent(project.ID)
	if err != nil {
		return nil, err
	}
	if existingCfg != nil {
		existingCfg.MedeConfigPath = configPath
		existingCfg.Content = rawConfig
		existingCfg.HashContent = hashHex
		existingCfg.UpdatedAt = now
		if err := s.configRepo.Update(*existingCfg); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.configRepo.Insert(entities.ProjectConfig{
			ProjectID:      project.ID,
			MedeConfigPath: configPath,
			HashContent:    hashHex,
			Content:        rawConfig,
			CreatedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return nil, err
		}
	}

	var backlogItems []entities.BacklogItem
	var counters []entities.BacklogInterventionCounters
	var nameInitial, nameCurrent, nameReadme string

	if initialFound {
		res := s.initialParser.Parse(initialPath)
		nameInitial = strings.TrimSpace(res.Metadata.SystemName)
		backlogItems = res.BacklogItems
	}
	if currentStateFound {
		res := s.currentParser.Parse(currentStatePath)
		nameCurrent = strings.TrimSpace(res.Metadata.SystemName)
		backlogItems = res.BacklogItems
		for _, c := range res.Metadata.ClassificationCounters {
			counters = append(counters, entities.BacklogInterventionCounters{
				ProjectID:  project.ID,
				Name:       c.Key,
				LastNumber: c.LastSequenceNumber,
				CreatedAt:  now,
				UpdatedAt:  now,
			})
		}
	}
	if readmeFound {
		if content, err := s.fsRepo.ReadFile(readmePath); err == nil {
			if m := h1TitleRe.FindStringSubmatch(content); m != nil {
				nameReadme = strings.TrimSpace(m[1])
			}
		}
	}

	resolvedName := project.Name
	nameSource := "unknown"
	switch {
	case nameInitial != "":
		resolvedName = nameInitial
		nameSource = "initial-understanding"
	case nameReadme != "":
		resolvedName = nameReadme
		nameSource = "readme"
	case nameCurrent != "":
		resolvedName = nameCurrent
		nameSource = "current-state"
	case cfg.ProjectName != "":
		resolvedName = cfg.ProjectName
		nameSource = "config"
	}

	if project.Name != resolvedName || project.DocsRootPath != docsRootPath || project.DocumentationLanguage != cfg.Language {
		project.Name = resolvedName
		project.DocsRootPath = docsRootPath
		project.DocumentationLanguage = cfg.Language
		project.UpdatedAt = now
		if err := s.projectRepo.Update(*project); err != nil {
			return nil, err
		}
		projectUpdated = true
	}

	itemsRebuilt := 0
	countersRebuilt := 0
	if initialFound || currentStateFound {
		if err := s.backlogRepo.DeleteByProject(project.ID); err != nil {
			return nil, err
		}
		if err := s.countersRepo.DeleteByProject(project.ID); err != nil {
			return nil, err
		}
		for _, it := range backlogItems {
			it.ProjectID = project.ID
			it.CreatedAt = now
			it.UpdatedAt = now
			if _, err := s.backlogRepo.Insert(it); err != nil {
				return nil, err
			}
			itemsRebuilt++
		}
		for _, c := range counters {
			if _, err := s.countersRepo.Insert(c); err != nil {
				return nil, err
			}
			countersRebuilt++
		}
	}

	return &ReconstructionResult{
		ConfigCreated:                  configCreated,
		ConfigPath:                     configPath,
		ProjectID:                      project.ID,
		ProjectName:                    project.Name,
		ProjectCreated:                 projectCreated,
		ProjectUpdated:                 projectUpdated,
		ReadmeFound:                    readmeFound,
		InitialUnderstandingFound:      initialFound,
		CurrentStateFound:              currentStateFound,
		BacklogItemsRebuilt:            itemsRebuilt,
		BacklogSequenceCountersRebuilt: countersRebuilt,
		ProjectNameSource:              nameSource,
	}, nil
}
