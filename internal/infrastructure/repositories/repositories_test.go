package repositories

import (
	"path/filepath"
	"testing"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/infrastructure/db"
)

func TestRepositoriesAndFileSystem(t *testing.T) {
	root := t.TempDir()
	fsRepo := NewFileSystemRepository(root)

	if err := fsRepo.WriteFile(filepath.Join(root, "docs", "readme.md"), "# Test"); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if err := fsRepo.WriteFile(filepath.Join(root, "..", "escape.md"), "bad"); err == nil {
		t.Fatal("expected path traversal write to fail")
	}

	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{InMemory: true})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	uow := db.NewUnitOfWork(conn)
	projRepo := NewProjectRepository(uow)
	p, err := projRepo.Insert(entities.Project{Name: "11Mede", CreatedAt: "2026-11-28", UpdatedAt: "2026-11-28"})
	if err != nil || p.ID == 0 {
		t.Fatalf("Insert project failed: %v", err)
	}

	cycleRepo := NewCycleRepository(uow)
	c, err := cycleRepo.Insert(entities.Cycle{
		ProjectID:         p.ID,
		Status:            "OPEN",
		CurrentPhaseIndex: 1,
		PhaseCount:        12,
		AutoMode:          "NONE",
		StartedAt:         "2026-11-28T00:00:00Z",
	})
	if err != nil || c.ID == 0 {
		t.Fatalf("Insert cycle failed: %v", err)
	}

	cur, err := cycleRepo.GetCurrent(p.ID)
	if err != nil || cur == nil || cur.ID != c.ID {
		t.Fatalf("GetCurrent cycle mismatch: %+v, err=%v", cur, err)
	}
}
