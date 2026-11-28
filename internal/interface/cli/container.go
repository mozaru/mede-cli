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
	BacklogSyncService *services.BacklogSyncService
	ValidateService    *services.ValidateService
	PhaseConvService   *services.PhaseConversationService
	ChangesService     *services.ChangesService
	CycleService       *services.CycleService
	LlmService         *services.LlmService
	TuiViewModelSvc    *services.TuiViewModelService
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
	backlogSyncSvc := services.NewBacklogSyncService(backlogRepo, countersRepo)
	validateSvc := services.NewValidateService(projectRoot, fsRepo)
	phaseConvSvc := services.NewPhaseConversationService(
		projectRoot, fsRepo, convRepo, attRepo, artRepo, csRepo, ccRepo, phaseRepo, cycleRepo, backlogRepo, evRepo, backlogSyncSvc, services.NewHttpLlmRunner(),
	)
	changesSvc := services.NewChangesService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, phaseConvSvc, statusSvc)
	cycleSvc := services.NewCycleService(
		projectRoot, uow, fsRepo, projRepo, cfgRepo, cycleRepo, phaseRepo, artRepo, csRepo, ccRepo, attRepo, convRepo, evRepo, reconstructor, phaseConvSvc, statusSvc,
	)
	llmSvc := services.NewLlmService(projectRoot, fsRepo)
	tuiVmSvc := services.NewTuiViewModelService(projRepo, cycleRepo, phaseRepo, csRepo, ccRepo, backlogRepo, evRepo)

	return &Container{
		Conn:               conn,
		ProjectRoot:        projectRoot,
		UoW:                uow,
		FsRepo:             fsRepo,
		ProjectRepo:        projRepo,
		ConfigRepo:         cfgRepo,
		LlmProfileRepo:     llmRepo,
		BacklogRepo:        backlogRepo,
		CountersRepo:       countersRepo,
		CycleRepo:          cycleRepo,
		PhaseRepo:          phaseRepo,
		ArtifactRepo:       artRepo,
		ConversationRepo:   convRepo,
		AttachmentRepo:     attRepo,
		ChangeSetRepo:      csRepo,
		ChangeChunkRepo:    ccRepo,
		EventRepo:          evRepo,
		Reconstructor:      reconstructor,
		ConfigService:      configSvc,
		StatusService:      statusSvc,
		FilesService:       filesSvc,
		BacklogSyncService: backlogSyncSvc,
		ValidateService:    validateSvc,
		PhaseConvService:   phaseConvSvc,
		ChangesService:     changesSvc,
		CycleService:       cycleSvc,
		LlmService:         llmSvc,
		TuiViewModelSvc:    tuiVmSvc,
	}, nil
}

func (c *Container) Close() {
	if c != nil && c.Conn != nil {
		_ = c.Conn.Close()
	}
}
