package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type CycleRepository struct {
	uow interfaces.IUnitOfWork
}

func NewCycleRepository(uow interfaces.IUnitOfWork) *CycleRepository {
	return &CycleRepository{uow: uow}
}

func (r *CycleRepository) GetCurrent(projectID int64) (*entities.Cycle, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, projectId, COALESCE(cycleNumber,0), status, currentPhaseIndex, phaseCount, autoMode, startedAt, COALESCE(finishedAt,'') FROM Cycle WHERE projectId = ? AND status != 'CLOSED' ORDER BY id DESC LIMIT 1`, projectID)
	var c entities.Cycle
	if err := row.Scan(&c.ID, &c.ProjectID, &c.CycleNumber, &c.Status, &c.CurrentPhaseIndex, &c.PhaseCount, &c.AutoMode, &c.StartedAt, &c.FinishedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CycleRepository) GetByID(id int64) (*entities.Cycle, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, projectId, COALESCE(cycleNumber,0), status, currentPhaseIndex, phaseCount, autoMode, startedAt, COALESCE(finishedAt,'') FROM Cycle WHERE id = ?`, id)
	var c entities.Cycle
	if err := row.Scan(&c.ID, &c.ProjectID, &c.CycleNumber, &c.Status, &c.CurrentPhaseIndex, &c.PhaseCount, &c.AutoMode, &c.StartedAt, &c.FinishedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CycleRepository) Insert(c entities.Cycle) (entities.Cycle, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO Cycle (projectId, cycleNumber, status, currentPhaseIndex, phaseCount, autoMode, startedAt, finishedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ProjectID, c.CycleNumber, c.Status, c.CurrentPhaseIndex, c.PhaseCount, c.AutoMode, c.StartedAt, c.FinishedAt,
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

func (r *CycleRepository) UpdatePhaseIndex(cycleID int64, index int) error {
	_, err := r.uow.Executor().Exec(`UPDATE Cycle SET currentPhaseIndex = ? WHERE id = ?`, index, cycleID)
	return err
}

func (r *CycleRepository) UpdateAutoMode(cycleID int64, mode string) error {
	_, err := r.uow.Executor().Exec(`UPDATE Cycle SET autoMode = ? WHERE id = ?`, mode, cycleID)
	return err
}

func (r *CycleRepository) UpdateStatus(cycleID int64, status string, finishedAt string) error {
	_, err := r.uow.Executor().Exec(`UPDATE Cycle SET status = ?, finishedAt = ? WHERE id = ?`, status, finishedAt, cycleID)
	return err
}

func (r *CycleRepository) Delete(cycleID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM Cycle WHERE id = ?`, cycleID)
	return err
}

type PhaseRepository struct {
	uow interfaces.IUnitOfWork
}

func NewPhaseRepository(uow interfaces.IUnitOfWork) *PhaseRepository {
	return &PhaseRepository{uow: uow}
}

func scanPhase(row interface{ Scan(dest ...any) error }) (*entities.Phase, error) {
	var p entities.Phase
	var inputJSON string
	if err := row.Scan(&p.ID, &p.CycleID, &p.Name, &p.Index, &inputJSON, &p.OutputFile, &p.DocTypeOutput, &p.PromptName, &p.Status, &p.ProposalState, &p.StartedAt, &p.FinishedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if inputJSON != "" {
		_ = json.Unmarshal([]byte(inputJSON), &p.InputFiles)
	}
	return &p, nil
}

func (r *PhaseRepository) GetByID(id int64) (*entities.Phase, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, cycleId, name, "index", COALESCE(inputFiles,'[]'), COALESCE(outputFile,''), docTypeOutput, promptName, status, proposalState, startedAt, COALESCE(finishedAt,'') FROM Phase WHERE id = ?`, id)
	return scanPhase(row)
}

func (r *PhaseRepository) GetByIndex(cycleID int64, index int) (*entities.Phase, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, cycleId, name, "index", COALESCE(inputFiles,'[]'), COALESCE(outputFile,''), docTypeOutput, promptName, status, proposalState, startedAt, COALESCE(finishedAt,'') FROM Phase WHERE cycleId = ? AND "index" = ? LIMIT 1`, cycleID, index)
	return scanPhase(row)
}

func (r *PhaseRepository) List(cycleID int64) ([]entities.Phase, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, cycleId, name, "index", COALESCE(inputFiles,'[]'), COALESCE(outputFile,''), docTypeOutput, promptName, status, proposalState, startedAt, COALESCE(finishedAt,'') FROM Phase WHERE cycleId = ? ORDER BY "index" ASC`, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []entities.Phase
	for rows.Next() {
		p, err := scanPhase(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *PhaseRepository) Insert(p entities.Phase) (entities.Phase, error) {
	inputBytes, _ := json.Marshal(p.InputFiles)
	res, err := r.uow.Executor().Exec(
		`INSERT INTO Phase (cycleId, name, "index", inputFiles, outputFile, docTypeOutput, promptName, status, proposalState, startedAt, finishedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.CycleID, p.Name, p.Index, string(inputBytes), p.OutputFile, p.DocTypeOutput, p.PromptName, p.Status, p.ProposalState, p.StartedAt, p.FinishedAt,
	)
	if err != nil {
		return p, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return p, err
	}
	p.ID = id
	return p, nil
}

func (r *PhaseRepository) UpdateStatus(phaseID int64, status string, finishedAt string) error {
	_, err := r.uow.Executor().Exec(`UPDATE Phase SET status = ?, finishedAt = ? WHERE id = ?`, status, finishedAt, phaseID)
	return err
}

func (r *PhaseRepository) UpdateProposalState(phaseID int64, state string) error {
	_, err := r.uow.Executor().Exec(`UPDATE Phase SET proposalState = ? WHERE id = ?`, state, phaseID)
	return err
}

func (r *PhaseRepository) UpdateOutputFile(phaseID int64, outputFile string) error {
	_, err := r.uow.Executor().Exec(`UPDATE Phase SET outputFile = ? WHERE id = ?`, outputFile, phaseID)
	return err
}

func (r *PhaseRepository) DeleteFromCycle(cycleID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM Phase WHERE cycleId = ?`, cycleID)
	return err
}

type CycleArtifactRepository struct {
	uow interfaces.IUnitOfWork
}

func NewCycleArtifactRepository(uow interfaces.IUnitOfWork) *CycleArtifactRepository {
	return &CycleArtifactRepository{uow: uow}
}

func (r *CycleArtifactRepository) GetByID(id int64) (*entities.CycleArtifact, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, cycleId, COALESCE(backupContent,''), COALESCE(currentContent,''), canonicalName, canonicalType, COALESCE(artifactPath,''), startedAt, updatedAt FROM CycleArtifact WHERE id = ?`, id)
	var a entities.CycleArtifact
	if err := row.Scan(&a.ID, &a.CycleID, &a.BackupContent, &a.CurrentContent, &a.CanonicalName, &a.CanonicalType, &a.ArtifactPath, &a.StartedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *CycleArtifactRepository) GetFromPath(cycleID int64, path string) (*entities.CycleArtifact, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, cycleId, COALESCE(backupContent,''), COALESCE(currentContent,''), canonicalName, canonicalType, COALESCE(artifactPath,''), startedAt, updatedAt FROM CycleArtifact WHERE cycleId = ? AND artifactPath = ? LIMIT 1`, cycleID, path)
	var a entities.CycleArtifact
	if err := row.Scan(&a.ID, &a.CycleID, &a.BackupContent, &a.CurrentContent, &a.CanonicalName, &a.CanonicalType, &a.ArtifactPath, &a.StartedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *CycleArtifactRepository) List(cycleID int64) ([]entities.CycleArtifact, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, cycleId, COALESCE(backupContent,''), COALESCE(currentContent,''), canonicalName, canonicalType, COALESCE(artifactPath,''), startedAt, updatedAt FROM CycleArtifact WHERE cycleId = ? ORDER BY id ASC`, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entities.CycleArtifact
	for rows.Next() {
		var a entities.CycleArtifact
		if err := rows.Scan(&a.ID, &a.CycleID, &a.BackupContent, &a.CurrentContent, &a.CanonicalName, &a.CanonicalType, &a.ArtifactPath, &a.StartedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *CycleArtifactRepository) ExistAnyByCycle(cycleID int64) (bool, error) {
	var count int
	if err := r.uow.Executor().QueryRow(`SELECT COUNT(1) FROM CycleArtifact WHERE cycleId = ?`, cycleID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CycleArtifactRepository) Insert(a entities.CycleArtifact) (entities.CycleArtifact, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO CycleArtifact (cycleId, backupContent, currentContent, canonicalName, canonicalType, artifactPath, startedAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		a.CycleID, a.BackupContent, a.CurrentContent, a.CanonicalName, a.CanonicalType, a.ArtifactPath, a.StartedAt, a.UpdatedAt,
	)
	if err != nil {
		return a, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return a, err
	}
	a.ID = id
	return a, nil
}

func (r *CycleArtifactRepository) UpdateContent(id int64, content string) error {
	_, err := r.uow.Executor().Exec(`UPDATE CycleArtifact SET currentContent = ? WHERE id = ?`, content, id)
	return err
}

func (r *CycleArtifactRepository) UpdatePathAndName(id int64, newPath, canonicalName string) error {
	_, err := r.uow.Executor().Exec(`UPDATE CycleArtifact SET artifactPath = ?, canonicalName = ? WHERE id = ?`, newPath, canonicalName, id)
	return err
}

func (r *CycleArtifactRepository) DeleteFromCycle(cycleID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM CycleArtifact WHERE cycleId = ?`, cycleID)
	return err
}

type PhaseConversationRepository struct {
	uow interfaces.IUnitOfWork
}

func NewPhaseConversationRepository(uow interfaces.IUnitOfWork) *PhaseConversationRepository {
	return &PhaseConversationRepository{uow: uow}
}

func (r *PhaseConversationRepository) List(phaseID int64) ([]entities.PhaseConversation, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, phaseId, createdAt, actor, COALESCE(content,'') FROM PhaseConversation WHERE phaseId = ? ORDER BY id ASC`, phaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entities.PhaseConversation
	for rows.Next() {
		var m entities.PhaseConversation
		if err := rows.Scan(&m.ID, &m.PhaseID, &m.CreatedAt, &m.Actor, &m.Content); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PhaseConversationRepository) Insert(m entities.PhaseConversation) (entities.PhaseConversation, error) {
	res, err := r.uow.Executor().Exec(`INSERT INTO PhaseConversation (phaseId, createdAt, actor, content) VALUES (?, ?, ?, ?)`, m.PhaseID, m.CreatedAt, m.Actor, m.Content)
	if err != nil {
		return m, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return m, err
	}
	m.ID = id
	return m, nil
}

func (r *PhaseConversationRepository) DeleteFromPhase(phaseID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM PhaseConversation WHERE phaseId = ?`, phaseID)
	return err
}

type PhaseAttachmentRepository struct {
	uow interfaces.IUnitOfWork
}

func NewPhaseAttachmentRepository(uow interfaces.IUnitOfWork) *PhaseAttachmentRepository {
	return &PhaseAttachmentRepository{uow: uow}
}

func (r *PhaseAttachmentRepository) List(phaseID int64) ([]entities.PhaseAttachment, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, phaseId, createdAt, actor, COALESCE(filePath,''), fileName, content, COALESCE(contentText,'') FROM PhaseAttachment WHERE phaseId = ? ORDER BY id ASC`, phaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entities.PhaseAttachment
	for rows.Next() {
		var a entities.PhaseAttachment
		if err := rows.Scan(&a.ID, &a.PhaseID, &a.CreatedAt, &a.Actor, &a.FilePath, &a.FileName, &a.Content, &a.ContentText); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PhaseAttachmentRepository) Insert(a entities.PhaseAttachment) (entities.PhaseAttachment, error) {
	res, err := r.uow.Executor().Exec(`INSERT INTO PhaseAttachment (phaseId, createdAt, actor, filePath, fileName, content, contentText) VALUES (?, ?, ?, ?, ?, ?, ?)`, a.PhaseID, a.CreatedAt, a.Actor, a.FilePath, a.FileName, a.Content, a.ContentText)
	if err != nil {
		return a, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return a, err
	}
	a.ID = id
	return a, nil
}

func (r *PhaseAttachmentRepository) DeleteFromPhase(phaseID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM PhaseAttachment WHERE phaseId = ?`, phaseID)
	return err
}

type ChangeSetRepository struct {
	uow interfaces.IUnitOfWork
}

func NewChangeSetRepository(uow interfaces.IUnitOfWork) *ChangeSetRepository {
	return &ChangeSetRepository{uow: uow}
}

func (r *ChangeSetRepository) GetByID(id int64) (*entities.ChangeSet, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, phaseId, cycleArtifactId, COALESCE(fileName,''), completed, currentChangeChunkIndex, changeChunkCount, currentOffset, startedAt, COALESCE(updatedAt,'') FROM ChangeSet WHERE id = ?`, id)
	var cs entities.ChangeSet
	if err := row.Scan(&cs.ID, &cs.PhaseID, &cs.CycleArtifactID, &cs.FileName, &cs.Completed, &cs.CurrentChangeChunkIndex, &cs.ChangeChunkCount, &cs.CurrentOffset, &cs.StartedAt, &cs.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &cs, nil
}

func (r *ChangeSetRepository) GetCurrent(phaseID int64) (*entities.ChangeSet, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, phaseId, cycleArtifactId, COALESCE(fileName,''), completed, currentChangeChunkIndex, changeChunkCount, currentOffset, startedAt, COALESCE(updatedAt,'') FROM ChangeSet WHERE phaseId = ? AND completed = 0 ORDER BY id DESC LIMIT 1`, phaseID)
	var cs entities.ChangeSet
	if err := row.Scan(&cs.ID, &cs.PhaseID, &cs.CycleArtifactID, &cs.FileName, &cs.Completed, &cs.CurrentChangeChunkIndex, &cs.ChangeChunkCount, &cs.CurrentOffset, &cs.StartedAt, &cs.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &cs, nil
}

func (r *ChangeSetRepository) Insert(cs entities.ChangeSet) (entities.ChangeSet, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO ChangeSet (phaseId, cycleArtifactId, fileName, completed, currentChangeChunkIndex, changeChunkCount, currentOffset, startedAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cs.PhaseID, cs.CycleArtifactID, cs.FileName, cs.Completed, cs.CurrentChangeChunkIndex, cs.ChangeChunkCount, cs.CurrentOffset, cs.StartedAt, cs.UpdatedAt,
	)
	if err != nil {
		return cs, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return cs, err
	}
	cs.ID = id
	return cs, nil
}

func (r *ChangeSetRepository) UpdateChunkIndex(id int64, chunkIndex int, offset int) error {
	_, err := r.uow.Executor().Exec(`UPDATE ChangeSet SET currentChangeChunkIndex = ?, currentOffset = ? WHERE id = ?`, chunkIndex, offset, id)
	return err
}

func (r *ChangeSetRepository) UpdateComplete(id int64) error {
	_, err := r.uow.Executor().Exec(`UPDATE ChangeSet SET completed = 1 WHERE id = ?`, id)
	return err
}

func (r *ChangeSetRepository) UpdateFileName(id int64, fileName string) error {
	_, err := r.uow.Executor().Exec(`UPDATE ChangeSet SET fileName = ? WHERE id = ?`, fileName, id)
	return err
}

func (r *ChangeSetRepository) DeleteFromPhase(phaseID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM ChangeSet WHERE phaseId = ?`, phaseID)
	return err
}

type ChangeChunkRepository struct {
	uow interfaces.IUnitOfWork
}

func NewChangeChunkRepository(uow interfaces.IUnitOfWork) *ChangeChunkRepository {
	return &ChangeChunkRepository{uow: uow}
}

func (r *ChangeChunkRepository) GetByIndex(changeSetID int64, index int) (*entities.ChangeChunk, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, phaseId, changeSetId, "index", status, blockLocation, COALESCE(changeContent,''), startedAt, updatedAt FROM ChangeChunk WHERE changeSetId = ? AND "index" = ? LIMIT 1`, changeSetID, index)
	var cc entities.ChangeChunk
	if err := row.Scan(&cc.ID, &cc.PhaseID, &cc.ChangeSetID, &cc.Index, &cc.Status, &cc.BlockLocation, &cc.ChangeContent, &cc.StartedAt, &cc.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &cc, nil
}

func (r *ChangeChunkRepository) List(changeSetID int64) ([]entities.ChangeChunk, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, phaseId, changeSetId, "index", status, blockLocation, COALESCE(changeContent,''), startedAt, updatedAt FROM ChangeChunk WHERE changeSetId = ? ORDER BY "index" ASC`, changeSetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entities.ChangeChunk
	for rows.Next() {
		var cc entities.ChangeChunk
		if err := rows.Scan(&cc.ID, &cc.PhaseID, &cc.ChangeSetID, &cc.Index, &cc.Status, &cc.BlockLocation, &cc.ChangeContent, &cc.StartedAt, &cc.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, cc)
	}
	return out, rows.Err()
}

func (r *ChangeChunkRepository) Insert(cc entities.ChangeChunk) (entities.ChangeChunk, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO ChangeChunk (phaseId, changeSetId, "index", status, blockLocation, changeContent, startedAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		cc.PhaseID, cc.ChangeSetID, cc.Index, cc.Status, cc.BlockLocation, cc.ChangeContent, cc.StartedAt, cc.UpdatedAt,
	)
	if err != nil {
		return cc, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return cc, err
	}
	cc.ID = id
	return cc, nil
}

func (r *ChangeChunkRepository) UpdateStatus(id int64, status string) error {
	_, err := r.uow.Executor().Exec(`UPDATE ChangeChunk SET status = ? WHERE id = ?`, status, id)
	return err
}

func (r *ChangeChunkRepository) DeleteFromPhase(phaseID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM ChangeChunk WHERE phaseId = ?`, phaseID)
	return err
}
