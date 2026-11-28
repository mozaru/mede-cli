package db

import (
	"database/sql"
	"sync"

	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

// UnitOfWork coordinates reentrant SQLite transactions across repositories.
type UnitOfWork struct {
	mu       sync.Mutex
	db       *sql.DB
	activeTx *sql.Tx
}

func NewUnitOfWork(db *sql.DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

func (u *UnitOfWork) IsTransactional() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.activeTx != nil
}

func (u *UnitOfWork) Executor() interfaces.DBExecutor {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.activeTx != nil {
		return u.activeTx
	}
	return u.db
}

func (u *UnitOfWork) Transactional(fn func() error) error {
	u.mu.Lock()
	if u.activeTx != nil {
		u.mu.Unlock()
		return fn()
	}

	tx, err := u.db.Begin()
	if err != nil {
		u.mu.Unlock()
		return err
	}
	u.activeTx = tx
	u.mu.Unlock()

	err = fn()

	u.mu.Lock()
	defer u.mu.Unlock()
	u.activeTx = nil

	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
