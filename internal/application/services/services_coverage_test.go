package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/infrastructure/db"
	"github.com/mozaru/mede-cli/internal/infrastructure/repositories"
	"github.com/mozaru/mede-cli/internal/shared"
)

func TestLlmTuiFilesAndConfigServices(t *testing.T) {
	root := t.TempDir()
	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{ProjectRootPath: root})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	uow := db.NewUnitOfWork(conn)
	fsRepo := repositories.NewFileSystemRepository(root)
	projRepo := repositories.NewProjectRepository(uow)
	cfgRepo := repositories.NewProjectConfigRepository(uow)
	backlogRepo := repositories.NewBacklogRepository(uow)
	countersRepo := repositories.NewBacklogInterventionCountersRepository(uow)
	cycleRepo := repositories.NewCycleRepository(uow)
	phaseRepo := repositories.NewPhaseRepository(uow)
	artRepo := repositories.NewCycleArtifactRepository(uow)
	convRepo := repositories.NewPhaseConversationRepository(uow)
	attRepo := repositories.NewPhaseAttachmentRepository(uow)
	csRepo := repositories.NewChangeSetRepository(uow)
	ccRepo := repositories.NewChangeChunkRepository(uow)
	evRepo := repositories.NewOperationalEventRepository(uow)

	reconstructor := NewProjectReconstructionService(root, fsRepo, projRepo, cfgRepo, backlogRepo, countersRepo)
	cfgSvc := NewConfigService(root, fsRepo, reconstructor)
	statusSvc := NewStatusService(projRepo, cycleRepo, phaseRepo, csRepo, artRepo, reconstructor)
	filesSvc := NewFilesService(projRepo, cfgRepo, cycleRepo, artRepo)
	backlogSyncSvc := NewBacklogSyncService(backlogRepo, countersRepo)
	phaseConvSvc := NewPhaseConversationService(root, fsRepo, convRepo, attRepo, artRepo, csRepo, ccRepo, phaseRepo, cycleRepo, backlogRepo, evRepo, backlogSyncSvc, NewHttpLlmRunner())
	changesSvc := NewChangesService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, phaseConvSvc, statusSvc)
	cycleSvc := NewCycleService(root, uow, fsRepo, projRepo, cfgRepo, cycleRepo, phaseRepo, artRepo, csRepo, ccRepo, attRepo, convRepo, evRepo, reconstructor, phaseConvSvc, statusSvc)
	llmSvc := NewLlmService(root, fsRepo)
	tuiSvc := NewTuiViewModelService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, backlogRepo, evRepo)

	if _, err := cfgSvc.Init(); err != nil {
		t.Fatalf("ConfigService.Init: %v", err)
	}
	if _, err := cfgSvc.Show(); err != nil {
		t.Fatalf("ConfigService.Show: %v", err)
	}

	if _, err := llmSvc.Dashboard(); err != nil {
		t.Fatalf("LlmService.Dashboard: %v", err)
	}
	if err := llmSvc.SaveOAuthToken("openai", "tok-123"); err != nil {
		t.Fatalf("SaveOAuthToken: %v", err)
	}
	if _, err := llmSvc.Logout("openai"); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	// Test without API key should return helpful error
	if _, err := llmSvc.Test(context.Background(), "ping"); err == nil {
		t.Fatal("expected LlmService.Test to fail without API key")
	}

	// Start cycle, submit phase 1 & 2, exercise FilesService, ChangesService, Refine, Reset, TuiViewModelService, Rollback
	ctx := context.Background()
	if _, err := cycleSvc.StartCycle(ctx, "Entrega", nil, true, false); err != nil {
		t.Fatalf("StartCycle: %v", err)
	}
	if _, err := cycleSvc.GetCurrentGuidedPrompt(); err != nil {
		t.Fatalf("GetCurrentGuidedPrompt: %v", err)
	}
	if _, err := cycleSvc.SubmitProposal(ctx, `{"newItems":[{"description":"Feature X","nature":"RF","interventionType":"EVO","tags":["CORE"]}],"updatedItems":[]}`, false); err != nil {
		t.Fatalf("SubmitProposal phase 1: %v", err)
	}
	if _, err := cycleSvc.Approve(ctx, false, true); err != nil {
		t.Fatalf("Approve phase 1: %v", err)
	}

	// Phase 2: ATA diff
	if _, err := cycleSvc.SubmitProposal(ctx, "@@ -0,0 +1,2 @@\n+# ATA\n+Texto", false); err != nil {
		t.Fatalf("SubmitProposal phase 2: %v", err)
	}
	if _, err := changesSvc.Pending(true); err != nil {
		t.Fatalf("ChangesService.Pending: %v", err)
	}
	if _, err := changesSvc.Apply(true); err != nil {
		t.Fatalf("ChangesService.Apply: %v", err)
	}
	if _, err := filesSvc.List(false); err != nil {
		t.Fatalf("FilesService.List: %v", err)
	}
	ataFile := filepath.Join(root, "docs", "atas-de-reuniao", "ata-"+time.Now().Format("2006-01-02")+"-001.md")
	if _, err := filesSvc.Cat(ataFile, false); err != nil {
		t.Fatalf("FilesService.Cat: %v", err)
	}
	if _, err := filesSvc.Diff(ataFile); err != nil {
		t.Fatalf("FilesService.Diff: %v", err)
	}
	if vm, err := tuiSvc.Load(); err != nil || vm == nil {
		t.Fatalf("TuiViewModelService.Load: %v", err)
	}

	// Add an attachment file and test Refine & Reset & Reject & Rollback
	attPath := filepath.Join(root, "extra.md")
	_ = os.WriteFile(attPath, []byte("extra context"), 0o644)
	if _, err := cycleSvc.Refine(ctx, "Refine ATA", []string{attPath}, true); err != nil {
		t.Fatalf("Refine: %v", err)
	}
	if _, err := cycleSvc.Reset(ctx); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if _, err := cycleSvc.Reject(ctx, false, true); err != nil {
		t.Fatalf("Reject: %v", err)
	}
}

type mockLlmRunner struct {
	calls int
}

func (m *mockLlmRunner) GenerateText(ctx context.Context, cfg entities.MedeConfigModel, req LlmExecutionRequest) (string, error) {
	m.calls++
	if strings.Contains(req.UserPrompt, "statusChanges") || strings.Contains(req.SystemPrompt, "statusChanges") {
		return `{"newItems":[{"description":"Mock RF","nature":"RF","interventionType":"EVO","tags":["CORE"]}],"updatedItems":[]}`, nil
	}
	return "@@ -0,0 +1,2 @@\n+# Documento\n+Conteudo mock", nil
}

func TestCycleWithMockLlmInitDiscardRetryRollbackAndReplay(t *testing.T) {
	root := t.TempDir()
	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{ProjectRootPath: root})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	uow := db.NewUnitOfWork(conn)
	fsRepo := repositories.NewFileSystemRepository(root)
	projRepo := repositories.NewProjectRepository(uow)
	cfgRepo := repositories.NewProjectConfigRepository(uow)
	backlogRepo := repositories.NewBacklogRepository(uow)
	countersRepo := repositories.NewBacklogInterventionCountersRepository(uow)
	cycleRepo := repositories.NewCycleRepository(uow)
	phaseRepo := repositories.NewPhaseRepository(uow)
	artRepo := repositories.NewCycleArtifactRepository(uow)
	convRepo := repositories.NewPhaseConversationRepository(uow)
	attRepo := repositories.NewPhaseAttachmentRepository(uow)
	csRepo := repositories.NewChangeSetRepository(uow)
	ccRepo := repositories.NewChangeChunkRepository(uow)
	evRepo := repositories.NewOperationalEventRepository(uow)

	reconstructor := NewProjectReconstructionService(root, fsRepo, projRepo, cfgRepo, backlogRepo, countersRepo)
	cfgSvc := NewConfigService(root, fsRepo, reconstructor)
	statusSvc := NewStatusService(projRepo, cycleRepo, phaseRepo, csRepo, artRepo, reconstructor)
	backlogSyncSvc := NewBacklogSyncService(backlogRepo, countersRepo)
	phaseConvSvc := NewPhaseConversationService(root, fsRepo, convRepo, attRepo, artRepo, csRepo, ccRepo, phaseRepo, cycleRepo, backlogRepo, evRepo, backlogSyncSvc, &mockLlmRunner{})
	changesSvc := NewChangesService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, phaseConvSvc, statusSvc)
	cycleSvc := NewCycleService(root, uow, fsRepo, projRepo, cfgRepo, cycleRepo, phaseRepo, artRepo, csRepo, ccRepo, attRepo, convRepo, evRepo, reconstructor, phaseConvSvc, statusSvc)
	valSvc := NewValidateService(root, fsRepo)

	cfg := shared.DefaultMedeConfig()
	cfg.Llm.Auth = "apiKey"
	cfg.Llm.Provider = "openai"
	cfg.Llm.Model = "gpt-4o"
	cfg.Llm.ApiKeyEnv = "MEDE_MOCK_API_KEY"
	t.Setenv("MEDE_MOCK_API_KEY", "sk-mock")
	cfgBytes, _ := json.MarshalIndent(cfg, "", "  ")
	_ = fsRepo.WriteFile(filepath.Join(root, "mede.config.json"), string(cfgBytes))
	_, _ = cfgSvc.Apply()

	ctx := context.Background()
	// StartInit with guided=false, autoApprove=true using mock LLM runner
	resInit, err := cycleSvc.StartInit(ctx, "Init baseline", nil, false, true)
	if err != nil {
		t.Fatalf("StartInit: %v", err)
	}
	for i := 0; i < 6 && resInit.CycleStatus == "OPEN"; i++ {
		resInit, err = cycleSvc.Approve(ctx, true, false)
		if err != nil {
			t.Fatalf("Approve init loop %d: %v", i, err)
		}
	}
	if _, err := cycleSvc.Commit(); err != nil {
		t.Fatalf("Commit after init (status=%s): %v", resInit.CycleStatus, err)
	}

	// StartCycle without autoApprove -> Approve Phase 1 -> Phase 2 has diff ChangeSet -> Discard -> Retry -> Rollback
	if _, err := cycleSvc.StartCycle(ctx, "Ciclo teste", nil, false, false); err != nil {
		t.Fatalf("StartCycle: %v", err)
	}
	if _, err := cycleSvc.Approve(ctx, false, false); err != nil {
		t.Fatalf("Approve phase 1: %v", err)
	}
	if _, err := changesSvc.Discard(false); err != nil {
		t.Fatalf("ChangesService.Discard(false): %v", err)
	}
	if _, err := cycleSvc.Retry(ctx, false); err != nil {
		t.Fatalf("CycleService.Retry: %v", err)
	}
	if _, err := changesSvc.Discard(true); err != nil {
		t.Fatalf("ChangesService.Discard(true): %v", err)
	}
	if _, err := cycleSvc.Rollback(); err != nil {
		t.Fatalf("CycleService.Rollback: %v", err)
	}
	_ = statusSvc.SuccessCommit(&entities.Project{Name: "P"}, &entities.Cycle{ID: 1})
	_ = statusSvc.SuccessRollback(&entities.Project{Name: "P"}, &entities.Cycle{ID: 1})

	// Replay & Validate with ESM and LEG docs
	docsRoot := filepath.Join(root, "docs")
	_ = fsRepo.WriteFile(filepath.Join(docsRoot, "entendimento-inicial.md"), "| ID | Natureza | Descrição | Tags |\n| --- | --- | --- | --- |\n| DEI-20261128-001-RF-BLI-0001 | RF | Base | [CORE] |\n")
	_ = fsRepo.WriteFile(filepath.Join(docsRoot, "especificacao-manutencao-sistema", "esm-2026-11-28-001.md"), "| ID | Tipo | Descrição | Tags |\n| --- | --- | --- | --- |\n| ESM-20261128-001-RF-EVO-0001 | RF/EVO | Nova | [CORE] |\n")
	_ = fsRepo.WriteFile(filepath.Join(docsRoot, "log-entregas", "leg-2026-11-28-001.md"), "| ID | Status |\n| --- | --- |\n| DEI-20261128-001-RF-BLI-0001 | Concluído |\n")
	_, _, _ = valSvc.Validate(false)

	// ParseExtractBacklogJSON with markdown fence and statusChanges
	parsedExt, err := ParseExtractBacklogJSON("```json\n{\"updatedItems\":[{\"id\":\"DEI-20261128-001-RF-BLI-0001\",\"status\":\"Concluído\"}],\"newItems\":[]}\n```")
	if err != nil || len(parsedExt.UpdatedItems) != 1 {
		t.Fatalf("ParseExtractBacklogJSON failed: %+v err=%v", parsedExt, err)
	}
	if _, err := ParseExtractBacklogJSON("not-json"); err == nil {
		t.Fatal("expected ParseExtractBacklogJSON error on invalid JSON")
	}

	// Non-ATA Reject (phase 3) + PhaseConversationService.SetLlmRunner + Apply(single)
	phaseConvSvc.SetLlmRunner(&mockLlmRunner{})
	if _, err := cycleSvc.StartCycle(ctx, "Ciclo reject", nil, true, false); err != nil {
		t.Fatalf("StartCycle 2: %v", err)
	}
	_, _ = cycleSvc.SubmitProposal(ctx, `{"newItems":[],"updatedItems":[]}`, false)
	_, _ = cycleSvc.Approve(ctx, false, false) // -> Phase 2 (ATA)
	_, _ = cycleSvc.SubmitProposal(ctx, "@@ -0,0 +1,2 @@\n+# ATA\n+Ok", false)
	_, _ = changesSvc.Apply(false)             // single-chunk Apply
	_, _ = cycleSvc.Approve(ctx, false, false) // -> Phase 3 (ADR)
	if _, err := cycleSvc.Reject(ctx, false, true); err != nil {
		t.Fatalf("Reject phase 3: %v", err)
	}
	_, _ = cycleSvc.Rollback()

	// Run full 12-phase cycle with mockLlmRunner to cover UPDATE_CURRENT_STATE & replaceCurrentStateIndicators
	res12, err := cycleSvc.StartCycle(ctx, "Ciclo 12 fases", nil, false, true)
	if err != nil {
		t.Fatalf("StartCycle 12: %v", err)
	}
	for i := 0; i < 15 && res12.CycleStatus == "OPEN"; i++ {
		res12, err = cycleSvc.Approve(ctx, true, false)
		if err != nil {
			t.Fatalf("Approve 12 loop %d: %v", i, err)
		}
	}
	_, _ = cycleSvc.Commit()

	// HttpLlmRunner.GenerateText against httptest OpenAI server
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "runner-ok"}},
			},
		})
	}))
	defer llmSrv.Close()
	cfg.Llm.Endpoint = llmSrv.URL
	runner := NewHttpLlmRunner()
	if out, err := runner.GenerateText(ctx, cfg, LlmExecutionRequest{SystemPrompt: "s", UserPrompt: "u", ExtraInfo: "extra"}); err != nil || out != "runner-ok" {
		t.Fatalf("HttpLlmRunner.GenerateText failed: out=%q err=%v", out, err)
	}

	// Backup list/cat + error paths
	filesSvc := NewFilesService(projRepo, cfgRepo, cycleRepo, artRepo)
	_, _ = filesSvc.List(true)
	_, _ = filesSvc.Cat("missing-file.md", true)
	_, _ = filesSvc.Diff("missing-file.md")
	_, _ = statusSvc.ShowStatus()
	if _, err := cycleSvc.Commit(); err == nil {
		t.Fatal("expected Commit error when no active cycle")
	}
	if _, err := cycleSvc.Rollback(); err == nil {
		t.Fatal("expected Rollback error when no active cycle")
	}
}
