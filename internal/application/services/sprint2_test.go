package services

import (
	"path/filepath"
	"testing"

	"github.com/mozaru/mede-cli/internal/infrastructure/db"
	"github.com/mozaru/mede-cli/internal/infrastructure/repositories"
)

func TestReconstructionConfigAndStatus(t *testing.T) {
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
	csRepo := repositories.NewChangeSetRepository(uow)
	artRepo := repositories.NewCycleArtifactRepository(uow)

	reconstructor := NewProjectReconstructionService(root, fsRepo, projRepo, cfgRepo, backlogRepo, countersRepo)
	cfgSvc := NewConfigService(root, fsRepo, reconstructor)
	statusSvc := NewStatusService(projRepo, cycleRepo, phaseRepo, csRepo, artRepo, reconstructor)

	if _, err := cfgSvc.Init(); err != nil {
		t.Fatalf("ConfigService.Init failed: %v", err)
	}

	csPath := filepath.Join(root, "docs", "situacao-atual.md")
	_ = fsRepo.WriteFile(csPath, `# Situação Atual
**Sistema:** TestProj

| ID | Descrição | Tags | Ata | Origem | Entrega | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | Item A | | ata-001 | entendimento-inicial | | Pendente |
`)

	res, err := reconstructor.Reconstruct()
	if err != nil {
		t.Fatalf("Reconstruct failed: %v", err)
	}
	if res.BacklogItemsRebuilt != 1 {
		t.Fatalf("expected 1 rebuilt backlog item, got %d", res.BacklogItemsRebuilt)
	}

	status, err := statusSvc.ShowStatus()
	if err != nil || status == "" {
		t.Fatalf("ShowStatus failed: %v", err)
	}
}
