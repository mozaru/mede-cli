package services

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/shared"
)

type ExtractBacklogNewItem struct {
	Description      string   `json:"description"`
	Nature           string   `json:"nature"`
	InterventionType string   `json:"interventionType"`
	Tags             []string `json:"tags"`
}

type ExtractBacklogUpdatedItem struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type ExtractBacklogResponse struct {
	NewItems     []ExtractBacklogNewItem     `json:"newItems"`
	UpdatedItems []ExtractBacklogUpdatedItem `json:"updatedItems"`
}

func ParseExtractBacklogJSON(raw string) (*ExtractBacklogResponse, error) {
	clean := strings.TrimSpace(raw)
	if strings.HasPrefix(clean, "```") {
		lines := strings.Split(clean, "\n")
		if len(lines) >= 2 {
			lines = lines[1:]
			if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), "```") {
				lines = lines[:len(lines)-1]
			}
			clean = strings.Join(lines, "\n")
		}
	}
	var resp ExtractBacklogResponse
	if err := json.Unmarshal([]byte(clean), &resp); err != nil {
		return nil, fmt.Errorf("JSON inválido em EXTRACT_BACKLOG: %w", err)
	}
	return &resp, nil
}

type BacklogSyncService struct {
	backlogRepo  interfaces.IBacklogRepository
	countersRepo interfaces.IBacklogInterventionCountersRepository
}

func NewBacklogSyncService(
	backlogRepo interfaces.IBacklogRepository,
	countersRepo interfaces.IBacklogInterventionCountersRepository,
) *BacklogSyncService {
	return &BacklogSyncService{backlogRepo: backlogRepo, countersRepo: countersRepo}
}

func (s *BacklogSyncService) ApplyExtraction(projectID int64, cycleNumber int, referenceDate string, resp *ExtractBacklogResponse) error {
	if resp == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	dateCompact := strings.ReplaceAll(referenceDate, "-", "")
	if len(dateCompact) != 8 {
		dateCompact = time.Now().UTC().Format("20060102")
	}
	cycleStr := fmt.Sprintf("%03d", cycleNumber)
	ataRef := fmt.Sprintf("ata-%s-%s", referenceDate, cycleStr)
	esmRef := fmt.Sprintf("esm-%s-%s", referenceDate, cycleStr)

	for _, ni := range resp.NewItems {
		nat := strings.ToUpper(strings.TrimSpace(ni.Nature))
		if !enums.AllowedNatures[nat] {
			nat = "RF"
		}
		tip := strings.ToUpper(strings.TrimSpace(ni.InterventionType))
		if !enums.AllowedInterventionTypes[tip] {
			tip = "EVO"
		}
		counterKey := fmt.Sprintf("ESM-%s-%s", nat, tip)
		counter, err := s.countersRepo.GetByName(projectID, counterKey)
		if err != nil {
			return err
		}
		seq := 1
		if counter == nil {
			_, err = s.countersRepo.Insert(entities.BacklogInterventionCounters{
				ProjectID:  projectID,
				Name:       counterKey,
				LastNumber: seq,
				CreatedAt:  now,
				UpdatedAt:  now,
			})
		} else {
			seq = counter.LastNumber + 1
			counter.LastNumber = seq
			counter.UpdatedAt = now
			err = s.countersRepo.Update(*counter)
		}
		if err != nil {
			return err
		}

		immID := fmt.Sprintf("ESM-%s-%s-%s-%s-%04d", dateCompact, cycleStr, nat, tip, seq)
		_, err = s.backlogRepo.Insert(entities.BacklogItem{
			ProjectID:        projectID,
			DocumentType:     "ESM",
			ReferenceDate:    dateCompact,
			Nature:           nat,
			InterventionType: tip,
			Sequence:         seq,
			ImmutableID:      immID,
			Description:      strings.TrimSpace(ni.Description),
			Tags:             strings.Join(ni.Tags, ", "),
			Ata:              ataRef,
			Source:           esmRef,
			Deliver:          "",
			Status:           string(enums.BacklogStatusPendente),
			CreatedAt:        now,
			UpdatedAt:        now,
		})
		if err != nil {
			return err
		}
	}

	for _, ui := range resp.UpdatedItems {
		existing, err := s.backlogRepo.GetByImmutableID(projectID, strings.TrimSpace(ui.ID))
		if err != nil {
			return err
		}
		if existing == nil {
			continue
		}
		existing.Status = strings.TrimSpace(ui.Status)
		if enums.NormalizeStatus(existing.Status) == "concluido" && existing.Deliver == "" {
			existing.Deliver = fmt.Sprintf("leg-%s-%s", referenceDate, cycleStr)
		}
		existing.UpdatedAt = now
		if err := s.backlogRepo.Update(*existing); err != nil {
			return err
		}
	}
	return nil
}

type BacklogReplayService struct {
	fsRepo interfaces.IFileSystemRepository
}

func NewBacklogReplayService(fsRepo interfaces.IFileSystemRepository) *BacklogReplayService {
	return &BacklogReplayService{fsRepo: fsRepo}
}

func (s *BacklogReplayService) Replay(docsRoot string, cfg entities.MedeConfigModel) (map[string]string, error) {
	state := make(map[string]string)

	initPath := filepath.Join(docsRoot, cfg.FileNames.InitialUnderstanding)
	if s.fsRepo.Exists(initPath) {
		parser := shared.NewInitialUnderstandingParser(s.fsRepo)
		res := parser.Parse(initPath)
		for _, it := range res.BacklogItems {
			state[it.ImmutableID] = it.Status
		}
	}

	esmDir := filepath.Join(docsRoot, cfg.Directories.SystemMaintenanceSpecifications)
	esmFiles, _ := s.fsRepo.ListFiles(esmDir, []string{".md"})
	sort.Strings(esmFiles)
	for _, f := range esmFiles {
		content, err := s.fsRepo.ReadFile(f)
		if err != nil {
			continue
		}
		for _, tbl := range shared.ExtractMarkdownTables(content) {
			if len(tbl.Headers) < 2 {
				continue
			}
			idIdx, statusIdx := -1, -1
			for i, h := range tbl.Headers {
				lh := strings.ToLower(strings.TrimSpace(h))
				if lh == "id" {
					idIdx = i
				} else if lh == "status" {
					statusIdx = i
				}
			}
			if idIdx >= 0 && statusIdx >= 0 {
				for _, r := range tbl.Rows {
					if idIdx < len(r) && statusIdx < len(r) && !shared.IsEmptyCell(r[idIdx]) {
						state[strings.TrimSpace(r[idIdx])] = strings.TrimSpace(r[statusIdx])
					}
				}
			}
		}
	}

	legDir := filepath.Join(docsRoot, cfg.Directories.DeliveryLog)
	legFiles, _ := s.fsRepo.ListFiles(legDir, []string{".md"})
	sort.Strings(legFiles)
	for _, f := range legFiles {
		content, err := s.fsRepo.ReadFile(f)
		if err != nil {
			continue
		}
		for _, tbl := range shared.ExtractMarkdownTables(content) {
			idIdx, statusIdx := -1, -1
			for i, h := range tbl.Headers {
				lh := strings.ToLower(strings.TrimSpace(h))
				if lh == "id" {
					idIdx = i
				} else if lh == "status" {
					statusIdx = i
				}
			}
			if idIdx >= 0 && statusIdx >= 0 {
				for _, r := range tbl.Rows {
					if idIdx < len(r) && statusIdx < len(r) && !shared.IsEmptyCell(r[idIdx]) {
						state[strings.TrimSpace(r[idIdx])] = strings.TrimSpace(r[statusIdx])
					}
				}
			}
		}
	}

	return state, nil
}

type ConsistencyResult struct {
	OK     bool     `json:"ok"`
	Issues []string `json:"issues"`
}

type ConsistencyCheckerService struct{}

func NewConsistencyCheckerService() *ConsistencyCheckerService {
	return &ConsistencyCheckerService{}
}

func (s *ConsistencyCheckerService) Check(replayedState map[string]string, currentStateContent string) ConsistencyResult {
	parser := shared.NewCurrentStateParser(nil)
	parsed := parser.ParseContent(currentStateContent)

	var issues []string
	seen := make(map[string]bool)
	currentState := make(map[string]string)

	for _, it := range parsed.BacklogItems {
		if seen[it.ImmutableID] {
			issues = append(issues, fmt.Sprintf("Item %s duplicado em situacao-atual.md", it.ImmutableID))
		}
		seen[it.ImmutableID] = true
		currentState[it.ImmutableID] = it.Status
	}

	issues = append(issues, s.checkIndicators(currentState, currentStateContent)...)

	var rKeys []string
	for k := range replayedState {
		rKeys = append(rKeys, k)
	}
	sort.Strings(rKeys)

	for _, id := range rKeys {
		st := replayedState[id]
		curSt, ok := currentState[id]
		if !ok {
			issues = append(issues, fmt.Sprintf("Item %s presente no replay mas ausente em situacao-atual.md", id))
		} else if enums.NormalizeStatus(curSt) != enums.NormalizeStatus(st) {
			issues = append(issues, fmt.Sprintf("Item %s: status no replay e %q mas em situacao-atual.md e %q", id, st, curSt))
		}
	}

	var cKeys []string
	for k := range currentState {
		cKeys = append(cKeys, k)
	}
	sort.Strings(cKeys)
	for _, id := range cKeys {
		if _, ok := replayedState[id]; !ok {
			issues = append(issues, fmt.Sprintf("Item %s presente em situacao-atual.md mas ausente no replay", id))
		}
	}

	return ConsistencyResult{OK: len(issues) == 0, Issues: issues}
}

func (s *ConsistencyCheckerService) checkIndicators(currentState map[string]string, content string) []string {
	concl, inProg, pend := 0, 0, 0
	for _, st := range currentState {
		switch enums.NormalizeStatus(st) {
		case "concluido":
			concl++
		case "em andamento":
			inProg++
		case "pendente", "aguardando", "aguardando formalizacao":
			pend++
		}
	}

	checks := []struct {
		label    string
		prefix   string
		expected int
	}{
		{"Itens concluidos", "Itens conclu", concl},
		{"Itens em andamento", "Itens em andamento", inProg},
		{"Itens pendentes", "Itens pendentes", pend},
	}

	var issues []string
	for _, chk := range checks {
		re := regexp.MustCompile(`(?i)\*\*` + regexp.QuoteMeta(chk.prefix) + `[^:]*:\*\*\s*(\d+)`)
		m := re.FindStringSubmatch(content)
		if m != nil {
			found, _ := strconv.Atoi(m[1])
			if found != chk.expected {
				issues = append(issues, fmt.Sprintf("%s: esperado %d, encontrado %d.", chk.label, chk.expected, found))
			}
		}
	}
	return issues
}

type ValidateService struct {
	projectRoot string
	fsRepo      interfaces.IFileSystemRepository
	replaySvc   *BacklogReplayService
	checkerSvc  *ConsistencyCheckerService
}

func NewValidateService(projectRoot string, fsRepo interfaces.IFileSystemRepository) *ValidateService {
	return &ValidateService{
		projectRoot: projectRoot,
		fsRepo:      fsRepo,
		replaySvc:   NewBacklogReplayService(fsRepo),
		checkerSvc:  NewConsistencyCheckerService(),
	}
}

func (s *ValidateService) Validate(strict bool) (ConsistencyResult, string, error) {
	cfgPath := filepath.Join(s.projectRoot, "mede.config.json")
	if !s.fsRepo.Exists(cfgPath) {
		return ConsistencyResult{}, "", fmt.Errorf("mede.config.json não encontrado")
	}
	rawCfg, err := s.fsRepo.ReadFile(cfgPath)
	if err != nil {
		return ConsistencyResult{}, "", err
	}
	cfg, err := shared.ParseMedeConfig(rawCfg)
	if err != nil {
		return ConsistencyResult{}, "", err
	}

	docsRoot := filepath.Join(s.projectRoot, cfg.DocsRoot)
	replayed, err := s.replaySvc.Replay(docsRoot, cfg)
	if err != nil {
		return ConsistencyResult{}, "", err
	}

	csPath := filepath.Join(docsRoot, cfg.FileNames.CurrentState)
	csContent := ""
	if s.fsRepo.Exists(csPath) {
		csContent, _ = s.fsRepo.ReadFile(csPath)
	}

	res := s.checkerSvc.Check(replayed, csContent)
	if res.OK {
		return res, "Consistência causal validada com sucesso (0 inconsistências).", nil
	}

	msg := "Inconsistências encontradas:\n- " + strings.Join(res.Issues, "\n- ")
	if strict {
		return res, msg, fmt.Errorf("%s", msg)
	}
	return res, msg, nil
}
