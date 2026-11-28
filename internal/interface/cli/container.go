package cli

import (
	"database/sql"
	"os"

	"github.com/mozaru/mede-cli/internal/application/services"
	"github.com/mozaru/mede-cli/internal/infrastructure/db"
	"github.com/mozaru/mede-cli/internal/infrastructure/repositories"
)

// Container is the composition root wiring SQLite WAL, repositories, and
// application services for a single CLI or MCP request scope.
type Container struct {
	Conn               *sql.DB
	ProjectRoot        string
	UoW                *db.UnitOfWork
	FsRepo             *repositories.FileSystemRepository
	ProjectRepo        *repositories.ProjectRepository
	ConfigRepo         *repositories.ProjectConfigRepository
	LlmProfileRepo     *repositories.LlmProfileRepository
	BacklogRepo        *repositories.BacklogRepository
	CountersRepo       *repositories.BacklogInterventionCountersRepository
	CycleRepo          *repositories.CycleRepository
	PhaseRepo          *repositories.PhaseRepository
	ArtifactRepo       *repositories.CycleArtifactRepository
	ConversationRepo   *repositories.PhaseConversationRepository
	AttachmentRepo     *repositories.PhaseAttachmentRepository
	ChangeSetRepo      *repositories.ChangeSetRepository
	ChangeChunkRepo    *repositories.ChangeChunkRepository
	EventRepo          *repositories.OperationalEventRepository
	Reconstructor      *services.ProjectReconstructionService
	ConfigService      *services.ConfigService
	StatusService      *services.StatusService
	FilesService       *services.FilesService
}

func NewContainer(projectRoot string) (*Container, error) {
	if projectRoot == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		projectRoot = cwd
	}

	factory := db.NewSqliteConnectionFactory(db.ConnectionOptions{
		ProjectRootPath: projectRoot,
	})
	conn, err := factory.Open()
	if err != nil {
		return nil, err
	}

	uow := db.NewUnitOfWork(conn)
	fsRepo := repositories.NewFileSystemRepository(projectRoot)
	projRepo := repositories.NewProjectRepository(uow)
	cfgRepo := repositories.NewProjectConfigRepository(uow)
	llmRepo := repositories.NewLlmProfileRepository(uow)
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

	reconstructor := services.NewProjectReconstructionService(
		projectRoot, fsRepo, projRepo, cfgRepo, backlogRepo, countersRepo,
	)
	configSvc := services.NewConfigService(projectRoot, fsRepo, reconstructor)
	statusSvc := services.NewStatusService(projRepo, cycleRepo, phaseRepo, csRepo, artRepo, reconstructor)
	filesSvc := services.NewFilesService(projRepo, cfgRepo, cycleRepo, artRepo)

	return &Container{
		Conn:             conn,
		ProjectRoot:      projectRoot,
		UoW:              uow,
		FsRepo:           fsRepo,
		ProjectRepo:      projRepo,
		ConfigRepo:       cfgRepo,
		LlmProfileRepo:   llmRepo,
		BacklogRepo:      backlogRepo,
		CountersRepo:     countersRepo,
		CycleRepo:        cycleRepo,
		PhaseRepo:        phaseRepo,
		ArtifactRepo:     artRepo,
		ConversationRepo: convRepo,
		AttachmentRepo:   attRepo,
		ChangeSetRepo:    csRepo,
		ChangeChunkRepo:  ccRepo,
		EventRepo:        evRepo,
		Reconstructor:    reconstructor,
		ConfigService:    configSvc,
		StatusService:    statusSvc,
		FilesService:     filesSvc,
	}, nil
}

func (c *Container) Close() {
	if c != nil && c.Conn != nil {
		_ = c.Conn.Close()
	}
}
