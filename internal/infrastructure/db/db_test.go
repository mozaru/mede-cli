package db

import (
	"sync"
	"testing"
)

func TestSqliteMigrationsAndUnitOfWork(t *testing.T) {
	factory := NewSqliteConnectionFactory(ConnectionOptions{InMemory: true})
	conn, err := factory.Open()
	if err != nil {
		t.Fatalf("Open in-memory failed: %v", err)
	}
	defer conn.Close()

	var uv int
	if err := conn.QueryRow("PRAGMA user_version;").Scan(&uv); err != nil {
		t.Fatalf("scan user_version: %v", err)
	}
	if uv != 2 {
		t.Fatalf("expected user_version=2, got %d", uv)
	}

	uow := NewUnitOfWork(conn)
	if uow.IsTransactional() {
		t.Fatal("expected IsTransactional=false outside tx")
	}
	if err := uow.Transactional(func() error {
		if !uow.IsTransactional() {
			t.Fatal("expected IsTransactional=true inside tx")
		}
		_, err := uow.Executor().Exec(`INSERT INTO Project (name, createdAt, updatedAt) VALUES ('test', '2026-01-01', '2026-01-01')`)
		if err != nil {
			return err
		}
		return assertErr{}
	}); err == nil {
		t.Fatal("expected rollback error")
	}

	var count int
	if err := conn.QueryRow(`SELECT COUNT(1) FROM Project`).Scan(&count); err != nil {
		t.Fatalf("count projects: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected rollback to leave 0 projects, got %d", count)
	}
	if err := uow.Transactional(func() error {
		_, err := uow.Executor().Exec(`INSERT INTO Project (name, createdAt, updatedAt) VALUES ('ok', '2026-01-01', '2026-01-01')`)
		return err
	}); err != nil {
		t.Fatalf("commit tx failed: %v", err)
	}
}

type assertErr struct{}

func (assertErr) Error() string { return "force rollback" }

func TestSqliteWALConcurrency(t *testing.T) {
	dir := t.TempDir()
	f1 := NewSqliteConnectionFactory(ConnectionOptions{ProjectRootPath: dir})
	f2 := NewSqliteConnectionFactory(ConnectionOptions{ProjectRootPath: dir})

	c1, err := f1.Open()
	if err != nil {
		t.Fatalf("open c1: %v", err)
	}
	defer c1.Close()

	c2, err := f2.Open()
	if err != nil {
		t.Fatalf("open c2: %v", err)
	}
	defer c2.Close()

	var mode string
	if err := c1.QueryRow("PRAGMA journal_mode;").Scan(&mode); err != nil {
		t.Fatalf("journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("expected WAL journal mode, got %q", mode)
	}

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			conn := c1
			if idx%2 == 1 {
				conn = c2
			}
			if _, err := conn.Exec(`INSERT INTO Project (name, createdAt, updatedAt) VALUES (?, '2026-01-01', '2026-01-01')`, "p"); err != nil {
				t.Errorf("concurrent insert %d failed: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}
