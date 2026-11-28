package repositories

import (
	"path/filepath"
	"testing"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/infrastructure/db"
)

func openTestUoW(t *testing.T) *db.UnitOfWork {
	t.Helper()
	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{InMemory: true})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return db.NewUnitOfWork(conn)
}

func TestFileSystemRepositoryFull(t *testing.T) {
	root := t.TempDir()
	fsRepo := NewFileSystemRepository(root)

	docPath := fsRepo.CombinePath(root, "docs", "readme.md")
	if fsRepo.Basename(docPath) != "readme.md" {
		t.Fatalf("unexpected basename: %s", fsRepo.Basename(docPath))
	}
	if fsRepo.Exists(docPath) {
		t.Fatal("expected Exists=false before write")
	}

	if err := fsRepo.WriteFile(docPath, "# Test"); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if !fsRepo.Exists(docPath) {
		t.Fatal("expected Exists=true after write")
	}
	content, err := fsRepo.ReadFile(docPath)
	if err != nil || content != "# Test" {
		t.Fatalf("ReadFile mismatch: %q err=%v", content, err)
	}

	_ = fsRepo.WriteFile(filepath.Join(root, "docs", "a.txt"), "txt")
	files, err := fsRepo.ListFiles(filepath.Join(root, "docs"), []string{".md"})
	if err != nil || len(files) != 1 {
		t.Fatalf("ListFiles(.md) expected 1, got %v err=%v", files, err)
	}

	if err := fsRepo.DeleteFile(docPath); err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}
	if fsRepo.Exists(docPath) {
		t.Fatal("expected Exists=false after delete")
	}

	if err := fsRepo.WriteFile(filepath.Join(root, "..", "escape.md"), "bad"); err == nil {
		t.Fatal("expected path traversal write to fail")
	}
	if _, err := fsRepo.ReadFile(filepath.Join(root, "..", "escape.md")); err == nil {
		t.Fatal("expected path traversal read to fail")
	}
	if err := fsRepo.DeleteFile(filepath.Join(root, "..", "escape.md")); err == nil {
		t.Fatal("expected path traversal delete to fail")
	}
}

func TestProjectConfigBacklogAndEventsRepositories(t *testing.T) {
	uow := openTestUoW(t)
	projRepo := NewProjectRepository(uow)
	cfgRepo := NewProjectConfigRepository(uow)
	llmRepo := NewLlmProfileRepository(uow)
	backlogRepo := NewBacklogRepository(uow)
	countersRepo := NewBacklogInterventionCountersRepository(uow)
	evRepo := NewOperationalEventRepository(uow)

	if first, err := projRepo.GetFirst(); err != nil || first != nil {
		t.Fatalf("expected nil first project, got %+v err=%v", first, err)
	}

	p, err := projRepo.Insert(entities.Project{Name: "11Mede", CreatedAt: "2026-11-28", UpdatedAt: "2026-11-28"})
	if err != nil || p.ID == 0 {
		t.Fatalf("Insert project failed: %v", err)
	}
	if got, err := projRepo.GetByID(p.ID); err != nil || got == nil || got.Name != "11Mede" {
		t.Fatalf("GetByID failed: %+v err=%v", got, err)
	}
	p.Name = "11Mede v2"
	if err := projRepo.Update(p); err != nil {
		t.Fatalf("Update project failed: %v", err)
	}
	if first, err := projRepo.GetFirst(); err != nil || first == nil || first.Name != "11Mede v2" {
		t.Fatalf("GetFirst after update mismatch: %+v err=%v", first, err)
	}

	cfg, err := cfgRepo.Insert(entities.ProjectConfig{
		ProjectID:      p.ID,
		MedeConfigPath: "mede.config.json",
		HashContent:    "abc",
		Content:        `{"docsRoot":"docs"}`,
		CreatedAt:      "2026-11-28",
		UpdatedAt:      "2026-11-28",
	})
	if err != nil || cfg.ID == 0 {
		t.Fatalf("Insert config failed: %v", err)
	}
	cfg.HashContent = "def"
	if err := cfgRepo.Update(cfg); err != nil {
		t.Fatalf("Update config failed: %v", err)
	}
	if gotCfg, err := cfgRepo.GetCurrent(p.ID); err != nil || gotCfg == nil || gotCfg.HashContent != "def" {
		t.Fatalf("GetCurrent config mismatch: %+v err=%v", gotCfg, err)
	}

	prof, err := llmRepo.Insert(entities.LlmProfile{
		ProjectID:   p.ID,
		ProfileName: "default",
		Provider:    "openai",
		Model:       "gpt-4o",
		ApiKeyEnv:   "OPENAI_API_KEY",
		Active:      true,
	})
	if err != nil || prof.ID == 0 {
		t.Fatalf("Insert llm profile failed: %v", err)
	}
	if profs, err := llmRepo.List(p.ID); err != nil || len(profs) != 1 {
		t.Fatalf("List llm profiles mismatch: %+v err=%v", profs, err)
	}
	if err := llmRepo.DeleteByProject(p.ID); err != nil {
		t.Fatalf("DeleteByProject llm failed: %v", err)
	}

	item, err := backlogRepo.Insert(entities.BacklogItem{
		ProjectID:        p.ID,
		DocumentType:     "BL",
		ReferenceDate:    "2026-11-28",
		ImmutableID:      "EVO-001",
		InterventionType: "EVO",
		Sequence:         1,
		Nature:           "RF",
		Description:      "MCP",
		Tags:             `["MCP"]`,
		Status:           "Pendente",
		CreatedAt:        "2026-11-28",
		UpdatedAt:        "2026-11-28",
	})
	if err != nil || item.ID == 0 {
		t.Fatalf("Insert backlog failed: %v", err)
	}
	item.Status = "Concluído"
	if err := backlogRepo.Update(item); err != nil {
		t.Fatalf("Update backlog failed: %v", err)
	}
	if gotItem, err := backlogRepo.GetByImmutableID(p.ID, "EVO-001"); err != nil || gotItem == nil || gotItem.Status != "Concluído" {
		t.Fatalf("GetByImmutableID mismatch: %+v err=%v", gotItem, err)
	}
	if items, err := backlogRepo.List(p.ID); err != nil || len(items) != 1 {
		t.Fatalf("List backlog mismatch: %+v err=%v", items, err)
	}
	if err := backlogRepo.DeleteByProject(p.ID); err != nil {
		t.Fatalf("DeleteByProject backlog failed: %v", err)
	}

	cnt, err := countersRepo.Insert(entities.BacklogInterventionCounters{
		ProjectID:  p.ID,
		Name:       "EVO",
		LastNumber: 1,
		CreatedAt:  "2026-11-28",
		UpdatedAt:  "2026-11-28",
	})
	if err != nil || cnt.ID == 0 {
		t.Fatalf("Insert counter failed: %v", err)
	}
	cnt.LastNumber = 2
	if err := countersRepo.Update(cnt); err != nil {
		t.Fatalf("Update counter failed: %v", err)
	}
	if gotCnt, err := countersRepo.GetByName(p.ID, "EVO"); err != nil || gotCnt == nil || gotCnt.LastNumber != 2 {
		t.Fatalf("GetByName counter mismatch: %+v err=%v", gotCnt, err)
	}
	if err := countersRepo.DeleteByProject(p.ID); err != nil {
		t.Fatalf("DeleteByProject counter failed: %v", err)
	}

	ev, err := evRepo.Insert(entities.OperationalEvent{
		ProjectID:   p.ID,
		EventType:   "CYCLE_START",
		Message:     "Started",
		PayloadJSON: "{}",
		CreatedAt:   "2026-11-28",
	})
	if err != nil || ev.ID == 0 {
		t.Fatalf("Insert event failed: %v", err)
	}
	if evs, err := evRepo.ListByProject(p.ID, 10); err != nil || len(evs) != 1 {
		t.Fatalf("ListByProject events mismatch: %+v err=%v", evs, err)
	}
}

func TestCyclePhaseArtifactAndChangesRepositories(t *testing.T) {
	uow := openTestUoW(t)
	projRepo := NewProjectRepository(uow)
	cycleRepo := NewCycleRepository(uow)
	phaseRepo := NewPhaseRepository(uow)
	artRepo := NewCycleArtifactRepository(uow)
	convRepo := NewPhaseConversationRepository(uow)
	attRepo := NewPhaseAttachmentRepository(uow)
	csRepo := NewChangeSetRepository(uow)
	ccRepo := NewChangeChunkRepository(uow)

	p, _ := projRepo.Insert(entities.Project{Name: "11Mede", CreatedAt: "2026-11-28", UpdatedAt: "2026-11-28"})
	c, err := cycleRepo.Insert(entities.Cycle{
		ProjectID:         p.ID,
		Status:            "OPEN",
		CurrentPhaseIndex: 1,
		PhaseCount:        12,
		AutoMode:          "NONE",
		StartedAt:         "2026-11-28T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("Insert cycle failed: %v", err)
	}
	if cur, err := cycleRepo.GetCurrent(p.ID); err != nil || cur == nil || cur.ID != c.ID {
		t.Fatalf("GetCurrent cycle mismatch: %+v err=%v", cur, err)
	}
	if got, err := cycleRepo.GetByID(c.ID); err != nil || got == nil || got.ID != c.ID {
		t.Fatalf("GetByID cycle mismatch: %+v err=%v", got, err)
	}
	_ = cycleRepo.UpdatePhaseIndex(c.ID, 2)
	_ = cycleRepo.UpdateAutoMode(c.ID, "APPROVE_ALL")
	_ = cycleRepo.UpdateStatus(c.ID, "AWAITING_COMMIT", "2026-11-28T01:00:00Z")

	ph, err := phaseRepo.Insert(entities.Phase{
		CycleID:       c.ID,
		Name:          "ATA",
		Index:         1,
		InputFiles:    []string{"README.md"},
		OutputFile:    "ata.md",
		DocTypeOutput: "ATA",
		Status:        "PENDING",
		ProposalState: "NONE",
		StartedAt:     "2026-11-28T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("Insert phase failed: %v", err)
	}
	if _, err := phaseRepo.GetByID(ph.ID); err != nil {
		t.Fatalf("GetByID phase failed: %v", err)
	}
	if _, err := phaseRepo.GetByIndex(c.ID, 1); err != nil {
		t.Fatalf("GetByIndex phase failed: %v", err)
	}
	if list, err := phaseRepo.List(c.ID); err != nil || len(list) != 1 {
		t.Fatalf("List phases mismatch: %+v err=%v", list, err)
	}
	_ = phaseRepo.UpdateStatus(ph.ID, "APPROVED", "2026-11-28T00:10:00Z")
	_ = phaseRepo.UpdateProposalState(ph.ID, "GENERATED")
	_ = phaseRepo.UpdateOutputFile(ph.ID, "ata-v2.md")

	art, err := artRepo.Insert(entities.CycleArtifact{
		CycleID:        c.ID,
		ArtifactPath:   "docs/ata.md",
		CanonicalName:  "ata.md",
		CanonicalType:  "ATA",
		BackupContent:  "old",
		CurrentContent: "old",
		StartedAt:      "2026-11-28",
		UpdatedAt:      "2026-11-28",
	})
	if err != nil {
		t.Fatalf("Insert artifact failed: %v", err)
	}
	if exists, err := artRepo.ExistAnyByCycle(c.ID); err != nil || !exists {
		t.Fatalf("ExistAnyByCycle failed: %v err=%v", exists, err)
	}
	if _, err := artRepo.GetByID(art.ID); err != nil {
		t.Fatalf("GetByID artifact failed: %v", err)
	}
	if _, err := artRepo.GetFromPath(c.ID, "docs/ata.md"); err != nil {
		t.Fatalf("GetFromPath artifact failed: %v", err)
	}
	if arts, err := artRepo.List(c.ID); err != nil || len(arts) != 1 {
		t.Fatalf("List artifacts mismatch: %+v err=%v", arts, err)
	}
	_ = artRepo.UpdateContent(art.ID, "new")
	_ = artRepo.UpdatePathAndName(art.ID, "docs/ata2.md", "ata2.md")

	conv, err := convRepo.Insert(entities.PhaseConversation{
		PhaseID:   ph.ID,
		Actor:     "user",
		Content:   "prompt",
		CreatedAt: "2026-11-28",
	})
	if err != nil || conv.ID == 0 {
		t.Fatalf("Insert conversation failed: %v", err)
	}
	if convs, err := convRepo.List(ph.ID); err != nil || len(convs) != 1 {
		t.Fatalf("List conversations mismatch: %+v err=%v", convs, err)
	}

	att, err := attRepo.Insert(entities.PhaseAttachment{
		PhaseID:     ph.ID,
		Actor:       "user",
		FilePath:    "notes.md",
		FileName:    "notes.md",
		Content:     []byte("notes"),
		ContentText: "notes",
		CreatedAt:   "2026-11-28",
	})
	if err != nil || att.ID == 0 {
		t.Fatalf("Insert attachment failed: %v", err)
	}
	if atts, err := attRepo.List(ph.ID); err != nil || len(atts) != 1 {
		t.Fatalf("List attachments mismatch: %+v err=%v", atts, err)
	}

	cs, err := csRepo.Insert(entities.ChangeSet{
		PhaseID:         ph.ID,
		CycleArtifactID: art.ID,
		FileName:        "docs/ata.md",
		StartedAt:       "2026-11-28",
		UpdatedAt:       "2026-11-28",
	})
	if err != nil || cs.ID == 0 {
		t.Fatalf("Insert changeset failed: %v", err)
	}
	if _, err := csRepo.GetByID(cs.ID); err != nil {
		t.Fatalf("GetByID changeset failed: %v", err)
	}
	if _, err := csRepo.GetCurrent(ph.ID); err != nil {
		t.Fatalf("GetCurrent changeset failed: %v", err)
	}
	_ = csRepo.UpdateChunkIndex(cs.ID, 1, 10)
	_ = csRepo.UpdateFileName(cs.ID, "docs/ata2.md")
	_ = csRepo.UpdateComplete(cs.ID)

	cc, err := ccRepo.Insert(entities.ChangeChunk{
		PhaseID:       ph.ID,
		ChangeSetID:   cs.ID,
		Index:         1,
		BlockLocation: "@@ -1,1 +1,1 @@",
		ChangeContent: "+new",
		Status:        "AWAITING_APPROVAL",
		StartedAt:     "2026-11-28",
		UpdatedAt:     "2026-11-28",
	})
	if err != nil || cc.ID == 0 {
		t.Fatalf("Insert changechunk failed: %v", err)
	}
	if _, err := ccRepo.GetByIndex(cs.ID, 1); err != nil {
		t.Fatalf("GetByIndex changechunk failed: %v", err)
	}
	if ccs, err := ccRepo.List(cs.ID); err != nil || len(ccs) != 1 {
		t.Fatalf("List changechunks mismatch: %+v err=%v", ccs, err)
	}
	_ = ccRepo.UpdateStatus(cc.ID, "APPROVED")

	_ = ccRepo.DeleteFromPhase(ph.ID)
	_ = csRepo.DeleteFromPhase(ph.ID)
	_ = attRepo.DeleteFromPhase(ph.ID)
	_ = convRepo.DeleteFromPhase(ph.ID)
	_ = artRepo.DeleteFromCycle(c.ID)
	_ = phaseRepo.DeleteFromCycle(c.ID)
	_ = cycleRepo.Delete(c.ID)
}
