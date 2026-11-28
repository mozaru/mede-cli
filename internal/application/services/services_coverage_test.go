package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mozaru/mede-cli/internal/infrastructure/db"
	"github.com/mozaru/mede-cli/internal/infrastructure/repositories"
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
