package services

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
	"github.com/mozaru/mede-cli/internal/infrastructure/llm"
	"github.com/mozaru/mede-cli/internal/shared"
)

type entitiesChangeSetAlias = entities.ChangeSet

// LlmExecutionRequest carries the assembled prompt and context for a phase.
type LlmExecutionRequest struct {
	PromptName          string
	SystemPrompt        string
	UserPrompt          string
	ExtraInfo           string
	History             []entities.PhaseConversation
	Attachments         []entities.AttachmentContext
	InputDocs           []entities.InputDocContext
	OutputDocPath       string
	CompressedOutputDoc string
}

// LlmRunner abstracts direct HTTP LLM execution (configured when API key/OAuth/ADC is active).
type LlmRunner interface {
	GenerateText(ctx context.Context, cfg entities.MedeConfigModel, req LlmExecutionRequest) (string, error)
}

type PhaseConversationService struct {
	projectRoot     string
	fsRepo          interfaces.IFileSystemRepository
	convRepo        interfaces.IPhaseConversationRepository
	attRepo         interfaces.IPhaseAttachmentRepository
	artifactRepo    interfaces.ICycleArtifactRepository
	changeSetRepo   interfaces.IChangeSetRepository
	chunkRepo       interfaces.IChangeChunkRepository
	phaseRepo       interfaces.IPhaseRepository
	cycleRepo       interfaces.ICycleRepository
	backlogRepo     interfaces.IBacklogRepository
	eventRepo       interfaces.IOperationalEventRepository
	backlogSyncSvc  *BacklogSyncService
	placeholderBldr *shared.PromptPlaceholderBuilder
	llmRunner       LlmRunner
}

func NewPhaseConversationService(
	projectRoot string,
	fsRepo interfaces.IFileSystemRepository,
	convRepo interfaces.IPhaseConversationRepository,
	attRepo interfaces.IPhaseAttachmentRepository,
	artifactRepo interfaces.ICycleArtifactRepository,
	changeSetRepo interfaces.IChangeSetRepository,
	chunkRepo interfaces.IChangeChunkRepository,
	phaseRepo interfaces.IPhaseRepository,
	cycleRepo interfaces.ICycleRepository,
	backlogRepo interfaces.IBacklogRepository,
	eventRepo interfaces.IOperationalEventRepository,
	backlogSyncSvc *BacklogSyncService,
	llmRunner LlmRunner,
) *PhaseConversationService {
	return &PhaseConversationService{
		projectRoot:     projectRoot,
		fsRepo:          fsRepo,
		convRepo:        convRepo,
		attRepo:         attRepo,
		artifactRepo:    artifactRepo,
		changeSetRepo:   changeSetRepo,
		chunkRepo:       chunkRepo,
		phaseRepo:       phaseRepo,
		cycleRepo:       cycleRepo,
		backlogRepo:     backlogRepo,
		eventRepo:       eventRepo,
		backlogSyncSvc:  backlogSyncSvc,
		placeholderBldr: shared.NewPromptPlaceholderBuilder(backlogRepo, shared.NewCurrentStateParser(fsRepo)),
		llmRunner:       llmRunner,
	}
}

func (s *PhaseConversationService) SetLlmRunner(r LlmRunner) {
	s.llmRunner = r
}

func (s *PhaseConversationService) ComputeCycleNumber(cfg entities.MedeConfigModel) int {
	ataDir := filepath.Join(s.projectRoot, cfg.DocsRoot, cfg.Directories.MeetingMinutes)
	files, err := s.fsRepo.ListFiles(ataDir, []string{".md"})
	if err != nil {
		return 1
	}
	prefix := cfg.Prefixes.MeetingMinutes + "-"
	count := 0
	for _, f := range files {
		if strings.HasPrefix(s.fsRepo.Basename(f), prefix) {
			count++
		}
	}
	return count + 1
}

var cycleNumFromPathRe = regexp.MustCompile(`-(\d{3})(?:-[^/\\]+)?\.md$`)

// resolveCycleNumber returns the cycle number locked at cycle creation, falling
// back to parsing historical phase output paths or counting ata files.
func (s *PhaseConversationService) resolveCycleNumber(cycle *entities.Cycle, cfg entities.MedeConfigModel) int {
	if cycle != nil {
		if cycle.CycleNumber > 0 {
			return cycle.CycleNumber
		}
		if phases, err := s.phaseRepo.List(cycle.ID); err == nil {
			for _, ph := range phases {
				if ph.DocTypeOutput == "HISTORICAL" && ph.OutputFile != "" {
					if m := cycleNumFromPathRe.FindStringSubmatch(ph.OutputFile); m != nil {
						if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
							return n
						}
					}
				}
			}
		}
	}
	return s.ComputeCycleNumber(cfg)
}

// PreparePhasePrompt assembles the minimal causal context and compressed output
// document for the current phase without invoking any external LLM.
func (s *PhaseConversationService) PreparePhasePrompt(
	project *entities.Project,
	cfg entities.MedeConfigModel,
	cycle *entities.Cycle,
	phase *entities.Phase,
	customPrompt string,
	attachments []string,
) (*entities.GuidedPhasePrompt, LlmExecutionRequest, error) {
	ps, err := llm.LoadPromptSet(s.projectRoot, cfg.Language)
	if err != nil {
		return nil, LlmExecutionRequest{}, err
	}

	prevCSPath := filepath.Join(s.projectRoot, cfg.DocsRoot, cfg.FileNames.CurrentState)
	cycleNum := s.resolveCycleNumber(cycle, cfg)
	refDate := time.Now().UTC().Format("2006-01-02")
	if cycle != nil && strings.Contains(cycle.StartedAt, "T") {
		refDate = strings.Split(cycle.StartedAt, "T")[0]
	}

	placeholders := s.placeholderBldr.BuildAll(project.ID, prevCSPath, &shared.PlaceholderContext{
		Config:        &cfg,
		CycleNumber:   cycleNum,
		ReferenceDate: refDate,
	})

	sysTpl := ps.System[phase.PromptName]
	usrTpl := ps.User[phase.PromptName]
	if strings.TrimSpace(customPrompt) != "" {
		usrTpl = customPrompt
	}

	systemPrompt := s.placeholderBldr.ReplacePlaceholders(sysTpl, placeholders)
	userPrompt := s.placeholderBldr.ReplacePlaceholders(usrTpl, placeholders)

	now := time.Now().UTC().Format(time.RFC3339)
	for _, attPath := range attachments {
		if strings.TrimSpace(attPath) == "" {
			continue
		}
		content, err := s.fsRepo.ReadFile(attPath)
		if err != nil {
			return nil, LlmExecutionRequest{}, fmt.Errorf("read attachment %s: %w", attPath, err)
		}
		if _, err := s.attRepo.Insert(entities.PhaseAttachment{
			PhaseID:     phase.ID,
			CreatedAt:   now,
			Actor:       "user",
			FilePath:    attPath,
			FileName:    s.fsRepo.Basename(attPath),
			Content:     []byte(content),
			ContentText: content,
		}); err != nil {
			return nil, LlmExecutionRequest{}, err
		}
	}

	history, _ := s.convRepo.List(phase.ID)
	attRows, _ := s.attRepo.List(phase.ID)
	var attContexts []entities.AttachmentContext
	for _, a := range attRows {
		attContexts = append(attContexts, entities.AttachmentContext{FileName: a.FileName, Content: a.ContentText})
	}

	var inputDocs []entities.InputDocContext
	for _, inFile := range phase.InputFiles {
		art, _ := s.artifactRepo.GetFromPath(phase.CycleID, inFile)
		if art != nil {
			inputDocs = append(inputDocs, entities.InputDocContext{Path: art.ArtifactPath, Content: art.CurrentContent})
		}
	}

	var extraInfo strings.Builder
	allArts, _ := s.artifactRepo.List(phase.CycleID)
	for _, d := range allArts {
		if d.CanonicalType == "info" && d.CanonicalName == "prompt" {
			extraInfo.WriteString(d.CurrentContent + "\n")
		}
	}

	compressedOutput := ""
	if phase.PromptName != "extractBacklog" && phase.OutputFile != "" {
		artOut, _ := s.artifactRepo.GetFromPath(phase.CycleID, phase.OutputFile)
		if artOut == nil {
			backup := ""
			if s.fsRepo.Exists(phase.OutputFile) {
				backup, _ = s.fsRepo.ReadFile(phase.OutputFile)
			}
			inserted, err := s.artifactRepo.Insert(entities.CycleArtifact{
				CycleID:        phase.CycleID,
				BackupContent:  backup,
				CurrentContent: backup,
				CanonicalName:  phase.OutputFile,
				CanonicalType:  phase.DocTypeOutput,
				ArtifactPath:   phase.OutputFile,
				StartedAt:      now,
				UpdatedAt:      now,
			})
			if err != nil {
				return nil, LlmExecutionRequest{}, err
			}
			artOut = &inserted
		}
		compressedOutput, _, err = shared.CompressDocument(artOut.CurrentContent)
		if err != nil {
			return nil, LlmExecutionRequest{}, err
		}
	}

	expectedFmt := "mede_line_diff"
	execDirective := "Execute o systemPrompt e userPrompt usando os documentos de entrada (inputDocs) e o documento alvo comprimido (compressedOutputDoc). Retorne EXCLUSIVAMENTE hunks de diff unificado válidos (@@ -a,b +c,d @@) e submeta chamando mede_submit_proposal (MCP) ou 'mede-cli submit' (CLI)."
	if phase.PromptName == "extractBacklog" {
		expectedFmt = "json_extract_backlog"
		execDirective = "Execute o systemPrompt e userPrompt e retorne EXCLUSIVAMENTE um JSON válido no formato {\"newItems\":[...],\"updatedItems\":[...]}. Submeta chamando mede_submit_proposal (MCP) ou 'mede-cli submit' (CLI)."
	}

	autoDirective := ""
	if cycle != nil && cycle.AutoMode == enums.AutoModeApproveAll {
		autoDirective = "LOOP AUTOMÁTICO ATIVO (approve -a): Ao submeter uma proposta válida para esta fase, o mede-cli irá aplicá-la, aprová-la e retornar imediatamente o prompt da próxima fase. Continue executando e submetendo em loop até que cycleStatus seja AWAITING_COMMIT."
	}

	guided := &entities.GuidedPhasePrompt{
		CycleID:                   phase.CycleID,
		CycleStatus:               cycle.Status,
		AutoMode:                  cycle.AutoMode,
		PhaseIndex:                phase.Index,
		PhaseCount:                cycle.PhaseCount,
		PhaseName:                 phase.Name,
		PromptName:                phase.PromptName,
		TargetFile:                phase.OutputFile,
		ExpectedFormat:            expectedFmt,
		SystemPrompt:              systemPrompt,
		UserPrompt:                userPrompt,
		ExtraInfo:                 extraInfo.String(),
		Attachments:               attContexts,
		InputDocs:                 inputDocs,
		CompressedOutputDoc:       compressedOutput,
		ExecutionDirective:        execDirective,
		ContextIsolationDirective: "ISOLAMENTO DE CONTEXTO: O mede-cli já forneceu exatamente os documentos necessários para esta fase. Não acumule o histórico das fases anteriores; se possível, delegue a geração desta fase para um subagente efêmero (stateless) passando apenas este payload e submeta o resultado.",
		AutoLoopDirective:         autoDirective,
	}

	req := LlmExecutionRequest{
		PromptName:          phase.PromptName,
		SystemPrompt:        systemPrompt,
		UserPrompt:          userPrompt,
		ExtraInfo:           extraInfo.String(),
		History:             history,
		Attachments:         attContexts,
		InputDocs:           inputDocs,
		OutputDocPath:       phase.OutputFile,
		CompressedOutputDoc: compressedOutput,
	}

	return guided, req, nil
}

// ProcessPhaseResponse validates the LLM response (JSON or unified diff),
// transforms compressed BEGIN-END coordinates, rebuilds deterministic blocks,
// and persists the resulting ChangeSet and ChangeChunks.
func (s *PhaseConversationService) ProcessPhaseResponse(
	project *entities.Project,
	cfg entities.MedeConfigModel,
	cycle *entities.Cycle,
	phase *entities.Phase,
	userPromptUsed string,
	rawText string,
) (*entities.ChangeSet, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	if _, err := s.convRepo.Insert(entities.PhaseConversation{
		PhaseID: phase.ID, CreatedAt: now, Actor: "user", Content: userPromptUsed,
	}); err != nil {
		return nil, err
	}
	if _, err := s.convRepo.Insert(entities.PhaseConversation{
		PhaseID: phase.ID, CreatedAt: now, Actor: "assistant", Content: rawText,
	}); err != nil {
		return nil, err
	}

	cycleNum := s.resolveCycleNumber(cycle, cfg)
	refDate := time.Now().UTC().Format("2006-01-02")
	if cycle != nil && strings.Contains(cycle.StartedAt, "T") {
		refDate = strings.Split(cycle.StartedAt, "T")[0]
	}

	if phase.PromptName == "extractBacklog" {
		parsed, err := ParseExtractBacklogJSON(rawText)
		if err != nil {
			return nil, err
		}
		metaBytes, _ := json.Marshal(map[string]any{
			"projectId":     project.ID,
			"cycleNumber":   cycleNum,
			"referenceDate": refDate,
			"applied":       false,
			"response":      parsed,
		})
		if _, err := s.artifactRepo.Insert(entities.CycleArtifact{
			CycleID:        phase.CycleID,
			CanonicalName:  "extractBacklogRaw",
			CanonicalType:  "info",
			CurrentContent: string(metaBytes),
			StartedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return nil, err
		}
		_ = s.phaseRepo.UpdateProposalState(phase.ID, "EMPTY")
		_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")
		return nil, nil
	}

	chunks, err := shared.ValidateDiffChunks(shared.ParseDiff(rawText))
	if err != nil {
		return nil, err
	}

	art, err := s.artifactRepo.GetFromPath(phase.CycleID, phase.OutputFile)
	if err != nil {
		return nil, err
	}
	if art == nil {
		backup := ""
		if s.fsRepo.Exists(phase.OutputFile) {
			backup, _ = s.fsRepo.ReadFile(phase.OutputFile)
		}
		inserted, err := s.artifactRepo.Insert(entities.CycleArtifact{
			CycleID:        phase.CycleID,
			BackupContent:  backup,
			CurrentContent: backup,
			CanonicalName:  phase.OutputFile,
			CanonicalType:  phase.DocTypeOutput,
			ArtifactPath:   phase.OutputFile,
			StartedAt:      now,
			UpdatedAt:      now,
		})
		if err != nil {
			return nil, err
		}
		art = &inserted
	}

	originalContent := art.CurrentContent
	_, blocks, err := shared.CompressDocument(originalContent)
	if err != nil {
		return nil, err
	}
	cmap := shared.BuildCompressionMap(blocks)
	transformed := shared.TransformDiffCoordinates(chunks, cmap)

	docAfterLLM := originalContent
	offset := 0
	for _, c := range transformed {
		c.Offset = offset
		res := shared.ApplyDiff(docAfterLLM, c)
		offset += res.AddedCount - res.RemovedCount
		docAfterLLM = res.NewContent
	}

	prevCSPath := filepath.Join(s.projectRoot, cfg.DocsRoot, cfg.FileNames.CurrentState)
	contentAfterDet := shared.BuildDeterministicContent(docAfterLLM, shared.DeterministicBuildOptions{
		ProjectID:                    project.ID,
		Config:                       &cfg,
		CycleNumber:                  cycleNum,
		ReferenceDate:                refDate,
		PreviousCurrentStateFilePath: prevCSPath,
	}, s.placeholderBldr)

	finalContent := contentAfterDet
	if art.CanonicalType == "LIVE" {
		finalContent = shared.CollapseDuplicateRootDocumentAppend(contentAfterDet)
	}
	if phase.PromptName == "currentState" {
		finalContent = s.replaceCurrentStateIndicators(finalContent, project.ID, prevCSPath)
	}

	finalChunks := shared.GenerateDiff(originalContent, finalContent)
	if len(finalChunks) == 0 {
		_ = s.phaseRepo.UpdateProposalState(phase.ID, "EMPTY")
		_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")
		return nil, nil
	}

	cs, err := s.changeSetRepo.Insert(entities.ChangeSet{
		PhaseID:                 phase.ID,
		CycleArtifactID:         art.ID,
		FileName:                art.ArtifactPath,
		Completed:               false,
		CurrentChangeChunkIndex: 1,
		ChangeChunkCount:        len(finalChunks),
		CurrentOffset:           0,
		StartedAt:               now,
		UpdatedAt:               now,
	})
	if err != nil {
		return nil, err
	}

	for _, fc := range finalChunks {
		if _, err := s.chunkRepo.Insert(entities.ChangeChunk{
			PhaseID:       phase.ID,
			ChangeSetID:   cs.ID,
			Index:         fc.Index,
			Status:        enums.ChunkStatusAwaitingApproval,
			BlockLocation: fc.Location,
			ChangeContent: fc.Content,
			StartedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			return nil, err
		}
	}

	_ = s.phaseRepo.UpdateProposalState(phase.ID, "NON_EMPTY")
	_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusRefining, "")
	return &cs, nil
}

func (s *PhaseConversationService) replaceCurrentStateIndicators(content string, projectID int64, prevCSPath string) string {
	indicators := s.placeholderBldr.BuildCurrentStateIndicators(projectID, prevCSPath)
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	startIdx, endIdx := -1, len(lines)
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if startIdx == -1 && strings.HasPrefix(t, "## 2. Indicadores") {
			startIdx = i
			continue
		}
		if startIdx != -1 && strings.HasPrefix(t, "## 3.") {
			endIdx = i
			break
		}
	}
	if startIdx == -1 {
		return content
	}
	var out []string
	out = append(out, lines[:startIdx]...)
	out = append(out, strings.Split(indicators, "\n")...)
	out = append(out, "")
	out = append(out, lines[endIdx:]...)
	return strings.Join(out, "\n")
}

func (s *PhaseConversationService) ApplyExtractBacklog(phase *entities.Phase) error {
	if phase.PromptName != "extractBacklog" || s.backlogSyncSvc == nil {
		return nil
	}
	arts, err := s.artifactRepo.List(phase.CycleID)
	if err != nil {
		return err
	}
	for _, a := range arts {
		if a.CanonicalName != "extractBacklogRaw" {
			continue
		}
		var meta struct {
			ProjectID     int64                  `json:"projectId"`
			CycleNumber   int                    `json:"cycleNumber"`
			ReferenceDate string                 `json:"referenceDate"`
			Applied       bool                   `json:"applied"`
			Response      ExtractBacklogResponse `json:"response"`
		}
		if err := json.Unmarshal([]byte(a.CurrentContent), &meta); err != nil || meta.Applied {
			continue
		}
		if err := s.backlogSyncSvc.ApplyExtraction(meta.ProjectID, meta.CycleNumber, meta.ReferenceDate, &meta.Response); err != nil {
			return err
		}
		meta.Applied = true
		b, _ := json.Marshal(meta)
		_ = s.artifactRepo.UpdateContent(a.ID, string(b))
	}
	return nil
}

func (s *PhaseConversationService) ApplyAll(phase *entities.Phase, cs *entities.ChangeSet) (*entities.ChangeSet, error) {
	if phase.Status != enums.PhaseStatusRefining {
		return nil, fmt.Errorf("A fase não está em refinamento")
	}
	doc, err := s.artifactRepo.GetByID(cs.CycleArtifactID)
	if err != nil || doc == nil {
		return nil, fmt.Errorf("Artefato do ciclo não encontrado")
	}

	chunks, err := s.chunkRepo.List(cs.ID)
	if err != nil {
		return nil, err
	}
	newContent := doc.CurrentContent
	for _, ch := range chunks {
		if ch.Status == enums.ChunkStatusAwaitingApproval && ch.Index >= cs.CurrentChangeChunkIndex {
			res := shared.ApplyDiff(newContent, entities.ChunkModel{
				Index:    ch.Index,
				Location: ch.BlockLocation,
				Content:  ch.ChangeContent,
				Offset:   cs.CurrentOffset,
			})
			cs.CurrentOffset += res.AddedCount - res.RemovedCount
			newContent = res.NewContent
			_ = s.chunkRepo.UpdateStatus(ch.ID, enums.ChunkStatusApproved)
		}
	}

	_ = s.artifactRepo.UpdateContent(doc.ID, newContent)
	isNewHist := doc.CanonicalType == "HISTORICAL" && strings.TrimSpace(doc.BackupContent) == ""
	if strings.TrimSpace(newContent) != "" || !isNewHist {
		if err := s.fsRepo.WriteFile(cs.FileName, newContent); err != nil {
			return nil, err
		}
	}

	_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.ChangeChunkCount, cs.CurrentOffset)
	_ = s.changeSetRepo.UpdateComplete(cs.ID)
	_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")

	return s.changeSetRepo.GetByID(cs.ID)
}

func (s *PhaseConversationService) Apply(phase *entities.Phase, cs *entities.ChangeSet) (*entities.ChangeSet, error) {
	if phase.Status != enums.PhaseStatusRefining {
		return nil, fmt.Errorf("A fase não está em refinamento")
	}
	ch, err := s.chunkRepo.GetByIndex(cs.ID, cs.CurrentChangeChunkIndex)
	if err != nil || ch == nil {
		return nil, fmt.Errorf("Trecho-diff não encontrado")
	}
	if ch.Status != enums.ChunkStatusAwaitingApproval {
		return nil, fmt.Errorf("trecho-diff não está aguardando aprovação")
	}
	doc, err := s.artifactRepo.GetByID(cs.CycleArtifactID)
	if err != nil || doc == nil {
		return nil, fmt.Errorf("Artefato do ciclo não encontrado")
	}

	res := shared.ApplyDiff(doc.CurrentContent, entities.ChunkModel{
		Index:    ch.Index,
		Location: ch.BlockLocation,
		Content:  ch.ChangeContent,
		Offset:   cs.CurrentOffset,
	})
	cs.CurrentOffset += res.AddedCount - res.RemovedCount

	_ = s.artifactRepo.UpdateContent(doc.ID, res.NewContent)
	_ = s.chunkRepo.UpdateStatus(ch.ID, enums.ChunkStatusApproved)

	if cs.CurrentChangeChunkIndex >= cs.ChangeChunkCount {
		_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.ChangeChunkCount, cs.CurrentOffset)
		_ = s.changeSetRepo.UpdateComplete(cs.ID)
		_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")
	} else {
		_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.CurrentChangeChunkIndex+1, cs.CurrentOffset)
	}

	if err := s.fsRepo.WriteFile(cs.FileName, res.NewContent); err != nil {
		return nil, err
	}
	return s.changeSetRepo.GetCurrent(phase.ID)
}

func (s *PhaseConversationService) DiscardAll(phase *entities.Phase, cs *entities.ChangeSet) (*entities.ChangeSet, error) {
	if phase.Status != enums.PhaseStatusRefining {
		return nil, fmt.Errorf("A fase não está em refinamento")
	}
	chunks, err := s.chunkRepo.List(cs.ID)
	if err != nil {
		return nil, err
	}
	for _, ch := range chunks {
		if ch.Status == enums.ChunkStatusAwaitingApproval && ch.Index >= cs.CurrentChangeChunkIndex {
			_ = s.chunkRepo.UpdateStatus(ch.ID, enums.ChunkStatusRejected)
		}
	}
	_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.ChangeChunkCount, cs.CurrentOffset)
	_ = s.changeSetRepo.UpdateComplete(cs.ID)
	_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")
	return s.changeSetRepo.GetByID(cs.ID)
}

func (s *PhaseConversationService) Discard(phase *entities.Phase, cs *entities.ChangeSet) (*entities.ChangeSet, error) {
	if phase.Status != enums.PhaseStatusRefining {
		return nil, fmt.Errorf("A fase não está em refinamento")
	}
	ch, err := s.chunkRepo.GetByIndex(cs.ID, cs.CurrentChangeChunkIndex)
	if err != nil || ch == nil {
		return nil, fmt.Errorf("Trecho-diff não encontrado")
	}
	_ = s.chunkRepo.UpdateStatus(ch.ID, enums.ChunkStatusRejected)
	if cs.CurrentChangeChunkIndex >= cs.ChangeChunkCount {
		_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.ChangeChunkCount, cs.CurrentOffset)
		_ = s.changeSetRepo.UpdateComplete(cs.ID)
		_ = s.phaseRepo.UpdateStatus(phase.ID, enums.PhaseStatusAwaitingApproval, "")
	} else {
		_ = s.changeSetRepo.UpdateChunkIndex(cs.ID, cs.CurrentChangeChunkIndex+1, cs.CurrentOffset)
	}
	return s.changeSetRepo.GetCurrent(phase.ID)
}
