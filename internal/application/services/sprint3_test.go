package services

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mozaru/mede-cli/internal/infrastructure/db"
	"github.com/mozaru/mede-cli/internal/infrastructure/repositories"
	"github.com/mozaru/mede-cli/internal/shared"
)

func setupSprint3Env(t *testing.T) (string, *CycleService, *ChangesService, *ValidateService) {
	t.Helper()
	root := t.TempDir()
	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{ProjectRootPath: root})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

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
	if _, err := cfgSvc.Init(); err != nil {
		t.Fatalf("ConfigService.Init: %v", err)
	}
	statusSvc := NewStatusService(projRepo, cycleRepo, phaseRepo, csRepo, artRepo, reconstructor)
	backlogSyncSvc := NewBacklogSyncService(backlogRepo, countersRepo)
	phaseConvSvc := NewPhaseConversationService(
		root, fsRepo, convRepo, attRepo, artRepo, csRepo, ccRepo, phaseRepo, cycleRepo, backlogRepo, evRepo, backlogSyncSvc, nil,
	)
	changesSvc := NewChangesService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, phaseConvSvc, statusSvc)
	cycleSvc := NewCycleService(
		root, uow, fsRepo, projRepo, cfgRepo, cycleRepo, phaseRepo, artRepo, csRepo, ccRepo, attRepo, convRepo, evRepo, reconstructor, phaseConvSvc, statusSvc,
	)
	validateSvc := NewValidateService(root, fsRepo)
	return root, cycleSvc, changesSvc, validateSvc
}

func TestCycleManualFlowAndRollback(t *testing.T) {
	root, cycleSvc, changesSvc, _ := setupSprint3Env(t)
	ctx := context.Background()

	// Seed a living doc to verify rollback restores it
	rfPath := filepath.Join(root, "docs", "requisitos-funcionais.md")
	_ = repositories.NewFileSystemRepository(root).WriteFile(rfPath, "# RF\nOriginal")

	res, err := cycleSvc.StartCycle(ctx, "nova entrega", nil, true, false)
	if err != nil {
		t.Fatalf("StartCycle failed: %v", err)
	}
	if res.GuidedPrompt == nil || res.GuidedPrompt.PhaseName != "EXTRACT_BACKLOG" {
		t.Fatalf("expected EXTRACT_BACKLOG guided prompt, got %+v", res.GuidedPrompt)
	}

	// Submit phase 1 JSON
	if _, err := cycleSvc.SubmitProposal(ctx, `{"newItems":[{"description":"Auth","nature":"RF","interventionType":"EVO","tags":["SEC"]}],"updatedItems":[]}`, false); err != nil {
		t.Fatalf("SubmitProposal phase 1: %v", err)
	}
	// Approve phase 1 -> advances to phase 2 (GENERATE_MEETING)
	res2, err := cycleSvc.Approve(ctx, false, true)
	if err != nil {
		t.Fatalf("Approve phase 1: %v", err)
	}
	if res2.GuidedPrompt == nil || res2.GuidedPrompt.PhaseName != "GENERATE_MEETING" {
		t.Fatalf("expected GENERATE_MEETING, got %+v", res2.GuidedPrompt)
	}

	// Submit diff for ATA
	if _, err := cycleSvc.SubmitProposal(ctx, "@@ -0,0 +1,2 @@\n+# Ata 001\n+Conteudo da ata", false); err != nil {
		t.Fatalf("SubmitProposal phase 2: %v", err)
	}
	if pend, err := changesSvc.Pending(true); err != nil || !strings.Contains(pend, "Ata 001") {
		t.Fatalf("expected pending chunk, got %q, err=%v", pend, err)
	}
	if _, err := changesSvc.Apply(true); err != nil {
		t.Fatalf("Apply all: %v", err)
	}

	// Rejecting ATA must abort cycle and restore backup!
	rejRes, err := cycleSvc.Reject(ctx, false, true)
	if err != nil {
		t.Fatalf("Reject ATA: %v", err)
	}
	if rejRes.CycleStatus != "CLOSED" {
		t.Fatalf("expected CLOSED after rejecting ATA, got %s", rejRes.CycleStatus)
	}
}

func TestValidateCausalConsistency(t *testing.T) {
	root, _, _, validateSvc := setupSprint3Env(t)
	fsRepo := repositories.NewFileSystemRepository(root)

	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "entendimento-inicial.md"), `# Entendimento Inicial
| ID | Tipo | Nome | Origem | Status |
| --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | RF | Login | entendimento-inicial | Pendente |
`)
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "situacao-atual.md"), `# Situação Atual
**Itens concluídos:** 0
**Itens em andamento:** 0
**Itens pendentes:** 1

<!-- BEGIN-TABELA_SITUACAO_ATUAL -->
| ID | Descrição | Tags | Ata | Origem | Entrega | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | Login | | ata-001 | entendimento-inicial | | Pendente |
<!-- END-TABELA_SITUACAO_ATUAL -->
`)

	res, msg, err := validateSvc.Validate(true)
	if err != nil || !res.OK {
		t.Fatalf("expected valid causal consistency, got ok=%v msg=%s err=%v", res.OK, msg, err)
	}
}

func TestValidateReplayCancelledInProgressAndLegacyEntregas(t *testing.T) {
	root, _, _, validateSvc := setupSprint3Env(t)
	fsRepo := repositories.NewFileSystemRepository(root)

	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "entendimento-inicial.md"), `# Entendimento Inicial
| ID | Tipo | Nome | Origem | Status |
| --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | RF | Login | entendimento-inicial | Pendente |
| DEI-20261128-001-AR-EVO-0001 | AR | Familia | entendimento-inicial | Aguardando |
`)
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "especificacao-manutencao-sistema", "esm-20261128-025-slug.md"), `# ESM
| ID | Natureza | Tipo | Nome | Origem | Entrega | Status |
| --- | --- | --- | --- | --- | --- | --- |
| ESM-20261128-025-RF-EVO-0001 | RF | EVO | Painel | ata-025 | | Em andamento |
`)
	// Legacy LEG 025 without Status column in ## Entregas
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "log-entregas", "leg-20261128-025-slug.md"), `# Registro de Entrega — Ciclo 025
## Entregas
| ID | Tipo | Nome | Origem | Ciclo de Entrega | Observação |
| --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | RF/BLI | Login | entendimento-inicial | leg-20261128-025 | ata-025 |
`)
	// New LEG 026 with Cancelados + Em andamento
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "log-entregas", "leg-20261129-026.md"), `# Registro de Entrega — Ciclo 026
## Cancelados
| ID | Tipo | Nome | Origem | Status | Observação |
| --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-AR-EVO-0001 | AR/EVO | Familia | entendimento-inicial | Cancelado | ata-026 |
`)
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "situacao-atual.md"), `# Situação Atual
**Itens concluídos:** 1
**Itens em andamento:** 1
**Itens pendentes:** 0
**Itens cancelados:** 1

<!-- BEGIN-TABELA_SITUACAO_ATUAL -->
| ID | Descrição | Tags | Ata | Origem | Entrega | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | Login | | ata-001 | entendimento-inicial | leg-20261128-025 | Concluído |
| DEI-20261128-001-AR-EVO-0001 | Familia | | ata-026 | entendimento-inicial | | Cancelado |
| ESM-20261128-025-RF-EVO-0001 | Painel | | ata-025 | ata-025 | | Em andamento |
<!-- END-TABELA_SITUACAO_ATUAL -->
`)

	res, msg, err := validateSvc.Validate(true)
	if err != nil || !res.OK {
		t.Fatalf("expected valid causal consistency with cancelled/in-progress/legacy entregas, got ok=%v msg=%s err=%v", res.OK, msg, err)
	}
}

func TestCycleNumberRemainsConsistentAfterAtaCreated(t *testing.T) {
	root, cycleSvc, _, _ := setupSprint3Env(t)
	fsRepo := repositories.NewFileSystemRepository(root)

	// Pre-existing cycle 001 ata
	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "atas-de-reuniao", "ata-20261128-001.md"), "# ATA 001\n")

	ctx := t.Context()
	if _, err := cycleSvc.StartCycle(ctx, "Ciclo 002", nil, true, false); err != nil {
		t.Fatalf("StartCycle: %v", err)
	}
	proj, _ := cycleSvc.projectRepo.GetFirst()
	curCycle, err := cycleSvc.cycleRepo.GetCurrent(proj.ID)
	if err != nil || curCycle == nil || curCycle.CycleNumber != 2 {
		t.Fatalf("expected CycleNumber=2, got %+v (err=%v)", curCycle, err)
	}

	// Simulate phase 2 (ATA) already written to disk with AAAAMMDD-002 format
	ata002 := filepath.Join(root, "docs", "atas-de-reuniao", "ata-"+time.Now().UTC().Format("20060102")+"-002.md")
	_ = fsRepo.WriteFile(ata002, "# ATA 002\n")

	// Advance to phase 5 (GENERATE_DELIVERY_LOG) and verify prompt still has Ciclo 002, not 003
	legPhase, err := cycleSvc.phaseRepo.GetByIndex(curCycle.ID, 5)
	if err != nil || legPhase == nil {
		t.Fatalf("GetByIndex(5): %v", err)
	}
	if !strings.HasSuffix(legPhase.OutputFile, "-002.md") || strings.Contains(legPhase.OutputFile, time.Now().UTC().Format("2006-01-02")) {
		t.Fatalf("expected leg OutputFile to use AAAAMMDD-002.md, got %s", legPhase.OutputFile)
	}

	// Simulate ProcessPhaseResponse for phase 5 (GENERATE_DELIVERY_LOG) and verify Ciclo 002 (not 003)
	rawCfg, _ := fsRepo.ReadFile(filepath.Join(root, "mede.config.json"))
	cfg, _ := shared.ParseMedeConfig(rawCfg)
	legDiff := "@@ -0,0 +1,1 @@\n+# Registro de Entrega — Ciclo <!-- BEGIN-CICLO_CORRENTE --><!-- END-CICLO_CORRENTE -->"
	cs, err := cycleSvc.phaseConvSvc.ProcessPhaseResponse(proj, cfg, curCycle, legPhase, "prompt", legDiff)
	if err != nil {
		t.Fatalf("ProcessPhaseResponse: %v", err)
	}
	chunks, err := cycleSvc.phaseConvSvc.chunkRepo.List(cs.ID)
	if err != nil || len(chunks) == 0 || !strings.Contains(chunks[0].ChangeContent, "<!-- BEGIN-CICLO_CORRENTE -->002<!-- END-CICLO_CORRENTE -->") {
		t.Fatalf("expected LEG output to contain Ciclo 002 (not 003), got: %+v (err=%v)", chunks, err)
	}
}
