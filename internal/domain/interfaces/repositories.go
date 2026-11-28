package interfaces

import (
	"database/sql"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

// DBExecutor abstracts *sql.DB and *sql.Tx so repositories run seamlessly
// inside or outside a UnitOfWork transaction.
type DBExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type IUnitOfWork interface {
	IsTransactional() bool
	Transactional(fn func() error) error
	Executor() DBExecutor
}

type IFileSystemRepository interface {
	Exists(path string) bool
	ReadFile(path string) (string, error)
	WriteFile(path string, content string) error
	DeleteFile(path string) error
	ListFiles(dirPath string, extensions []string) ([]string, error)
	CombinePath(parts ...string) string
	Basename(path string) string
}

type IProjectRepository interface {
	GetFirst() (*entities.Project, error)
	GetByID(id int64) (*entities.Project, error)
	Insert(p entities.Project) (entities.Project, error)
	Update(p entities.Project) error
}

type IProjectConfigRepository interface {
	GetCurrent(projectID int64) (*entities.ProjectConfig, error)
	Insert(c entities.ProjectConfig) (entities.ProjectConfig, error)
	Update(c entities.ProjectConfig) error
}

type ILlmProfileRepository interface {
	List(projectID int64) ([]entities.LlmProfile, error)
	Insert(p entities.LlmProfile) (entities.LlmProfile, error)
	DeleteByProject(projectID int64) error
}

type IBacklogRepository interface {
	List(projectID int64) ([]entities.BacklogItem, error)
	GetByImmutableID(projectID int64, immutableID string) (*entities.BacklogItem, error)
	Insert(item entities.BacklogItem) (entities.BacklogItem, error)
	Update(item entities.BacklogItem) error
	DeleteByProject(projectID int64) error
}

type IBacklogInterventionCountersRepository interface {
	GetByName(projectID int64, name string) (*entities.BacklogInterventionCounters, error)
	Insert(c entities.BacklogInterventionCounters) (entities.BacklogInterventionCounters, error)
	Update(c entities.BacklogInterventionCounters) error
	DeleteByProject(projectID int64) error
}

type ICycleRepository interface {
	GetCurrent(projectID int64) (*entities.Cycle, error)
	GetByID(id int64) (*entities.Cycle, error)
	Insert(c entities.Cycle) (entities.Cycle, error)
	UpdatePhaseIndex(cycleID int64, index int) error
	UpdateAutoMode(cycleID int64, mode string) error
	UpdateStatus(cycleID int64, status string, finishedAt string) error
	Delete(cycleID int64) error
}

type IPhaseRepository interface {
	GetByID(id int64) (*entities.Phase, error)
	GetByIndex(cycleID int64, index int) (*entities.Phase, error)
	List(cycleID int64) ([]entities.Phase, error)
	Insert(p entities.Phase) (entities.Phase, error)
	UpdateStatus(phaseID int64, status string, finishedAt string) error
	UpdateProposalState(phaseID int64, state string) error
	UpdateOutputFile(phaseID int64, outputFile string) error
	DeleteFromCycle(cycleID int64) error
}

type ICycleArtifactRepository interface {
	GetByID(id int64) (*entities.CycleArtifact, error)
	GetFromPath(cycleID int64, path string) (*entities.CycleArtifact, error)
	List(cycleID int64) ([]entities.CycleArtifact, error)
	ExistAnyByCycle(cycleID int64) (bool, error)
	Insert(a entities.CycleArtifact) (entities.CycleArtifact, error)
	UpdateContent(id int64, content string) error
	UpdatePathAndName(id int64, newPath, canonicalName string) error
	DeleteFromCycle(cycleID int64) error
}

type IPhaseConversationRepository interface {
	List(phaseID int64) ([]entities.PhaseConversation, error)
	Insert(m entities.PhaseConversation) (entities.PhaseConversation, error)
	DeleteFromPhase(phaseID int64) error
}

type IPhaseAttachmentRepository interface {
	List(phaseID int64) ([]entities.PhaseAttachment, error)
	Insert(a entities.PhaseAttachment) (entities.PhaseAttachment, error)
	DeleteFromPhase(phaseID int64) error
}

type IChangeSetRepository interface {
	GetByID(id int64) (*entities.ChangeSet, error)
	GetCurrent(phaseID int64) (*entities.ChangeSet, error)
	Insert(cs entities.ChangeSet) (entities.ChangeSet, error)
	UpdateChunkIndex(id int64, chunkIndex int, offset int) error
	UpdateComplete(id int64) error
	UpdateFileName(id int64, fileName string) error
	DeleteFromPhase(phaseID int64) error
}

type IChangeChunkRepository interface {
	GetByIndex(changeSetID int64, index int) (*entities.ChangeChunk, error)
	List(changeSetID int64) ([]entities.ChangeChunk, error)
	Insert(cc entities.ChangeChunk) (entities.ChangeChunk, error)
	UpdateStatus(id int64, status string) error
	DeleteFromPhase(phaseID int64) error
}

type IOperationalEventRepository interface {
	Insert(ev entities.OperationalEvent) (entities.OperationalEvent, error)
	ListByProject(projectID int64, limit int) ([]entities.OperationalEvent, error)
}
