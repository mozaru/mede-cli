package repositories

import (
	"database/sql"
	"errors"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type BacklogRepository struct {
	uow interfaces.IUnitOfWork
}

func NewBacklogRepository(uow interfaces.IUnitOfWork) *BacklogRepository {
	return &BacklogRepository{uow: uow}
}

func (r *BacklogRepository) List(projectID int64) ([]entities.BacklogItem, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, projectId, documentType, referenceDate, nature, interventionType, sequence, immutableId, description, COALESCE(tags,''), ata, source, deliver, status, createdAt, updatedAt FROM Backlog WHERE projectId = ? ORDER BY id ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []entities.BacklogItem
	for rows.Next() {
		var b entities.BacklogItem
		if err := rows.Scan(&b.ID, &b.ProjectID, &b.DocumentType, &b.ReferenceDate, &b.Nature, &b.InterventionType, &b.Sequence, &b.ImmutableID, &b.Description, &b.Tags, &b.Ata, &b.Source, &b.Deliver, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *BacklogRepository) GetByImmutableID(projectID int64, immutableID string) (*entities.BacklogItem, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, projectId, documentType, referenceDate, nature, interventionType, sequence, immutableId, description, COALESCE(tags,''), ata, source, deliver, status, createdAt, updatedAt FROM Backlog WHERE projectId = ? AND immutableId = ? LIMIT 1`, projectID, immutableID)
	var b entities.BacklogItem
	if err := row.Scan(&b.ID, &b.ProjectID, &b.DocumentType, &b.ReferenceDate, &b.Nature, &b.InterventionType, &b.Sequence, &b.ImmutableID, &b.Description, &b.Tags, &b.Ata, &b.Source, &b.Deliver, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (r *BacklogRepository) Insert(item entities.BacklogItem) (entities.BacklogItem, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO Backlog (projectId, documentType, referenceDate, nature, interventionType, sequence, immutableId, description, tags, ata, source, deliver, status, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ProjectID, item.DocumentType, item.ReferenceDate, item.Nature, item.InterventionType, item.Sequence, item.ImmutableID, item.Description, item.Tags, item.Ata, item.Source, item.Deliver, item.Status, item.CreatedAt, item.UpdatedAt,
	)
	if err != nil {
		return item, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return item, err
	}
	item.ID = id
	return item, nil
}

func (r *BacklogRepository) Update(item entities.BacklogItem) error {
	_, err := r.uow.Executor().Exec(
		`UPDATE Backlog SET description = ?, tags = ?, ata = ?, source = ?, deliver = ?, status = ?, updatedAt = ? WHERE id = ?`,
		item.Description, item.Tags, item.Ata, item.Source, item.Deliver, item.Status, item.UpdatedAt, item.ID,
	)
	return err
}

func (r *BacklogRepository) DeleteByProject(projectID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM Backlog WHERE projectId = ?`, projectID)
	return err
}

type BacklogInterventionCountersRepository struct {
	uow interfaces.IUnitOfWork
}

func NewBacklogInterventionCountersRepository(uow interfaces.IUnitOfWork) *BacklogInterventionCountersRepository {
	return &BacklogInterventionCountersRepository{uow: uow}
}

func (r *BacklogInterventionCountersRepository) GetByName(projectID int64, name string) (*entities.BacklogInterventionCounters, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, projectId, name, lastNumber, createdAt, updatedAt FROM BacklogInterventionCounters WHERE projectId = ? AND name = ? LIMIT 1`, projectID, name)
	var c entities.BacklogInterventionCounters
	if err := row.Scan(&c.ID, &c.ProjectID, &c.Name, &c.LastNumber, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *BacklogInterventionCountersRepository) Insert(c entities.BacklogInterventionCounters) (entities.BacklogInterventionCounters, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO BacklogInterventionCounters (projectId, name, lastNumber, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?)`,
		c.ProjectID, c.Name, c.LastNumber, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return c, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return c, err
	}
	c.ID = id
	return c, nil
}

func (r *BacklogInterventionCountersRepository) Update(c entities.BacklogInterventionCounters) error {
	_, err := r.uow.Executor().Exec(
		`UPDATE BacklogInterventionCounters SET lastNumber = ?, updatedAt = ? WHERE id = ?`,
		c.LastNumber, c.UpdatedAt, c.ID,
	)
	return err
}

func (r *BacklogInterventionCountersRepository) DeleteByProject(projectID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM BacklogInterventionCounters WHERE projectId = ?`, projectID)
	return err
}

type OperationalEventRepository struct {
	uow interfaces.IUnitOfWork
}

func NewOperationalEventRepository(uow interfaces.IUnitOfWork) *OperationalEventRepository {
	return &OperationalEventRepository{uow: uow}
}

func (r *OperationalEventRepository) Insert(ev entities.OperationalEvent) (entities.OperationalEvent, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO OperationalEvent (projectId, cycleId, phaseId, eventType, message, payloadJson, createdAt) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ev.ProjectID, ev.CycleID, ev.PhaseID, ev.EventType, ev.Message, ev.PayloadJSON, ev.CreatedAt,
	)
	if err != nil {
		return ev, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return ev, err
	}
	ev.ID = id
	return ev, nil
}

func (r *OperationalEventRepository) ListByProject(projectID int64, limit int) ([]entities.OperationalEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.uow.Executor().Query(
		`SELECT id, projectId, cycleId, phaseId, eventType, message, payloadJson, createdAt FROM OperationalEvent WHERE projectId = ? ORDER BY id DESC LIMIT ?`,
		projectID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []entities.OperationalEvent
	for rows.Next() {
		var ev entities.OperationalEvent
		var cID, pID sql.NullInt64
		if err := rows.Scan(&ev.ID, &ev.ProjectID, &cID, &pID, &ev.EventType, &ev.Message, &ev.PayloadJSON, &ev.CreatedAt); err != nil {
			return nil, err
		}
		if cID.Valid {
			v := cID.Int64
			ev.CycleID = &v
		}
		if pID.Valid {
			v := pID.Int64
			ev.PhaseID = &v
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}
