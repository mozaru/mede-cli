package entities

type Project struct {
	ID                    int64
	Name                  string
	RootProjectPath       string
	DocsRootPath          string
	DocumentationLanguage string
	CreatedAt             string
	UpdatedAt             string
}

type ProjectConfig struct {
	ID             int64
	ProjectID      int64
	MedeConfigPath string
	HashContent    string
	Content        string
	CreatedAt      string
	UpdatedAt      string
}

type LlmProfile struct {
	ID          int64
	ProjectID   int64
	ProfileName string
	Provider    string
	Model       string
	Endpoint    string
	ApiKeyEnv   string
	Temperature *float64
	MaxTokens   *int
	TimeoutMs   *int
	RetryJson   string
	Active      bool
}

type BacklogItem struct {
	ID               int64
	ProjectID        int64
	DocumentType     string
	ReferenceDate    string
	Nature           string
	InterventionType string
	Sequence         int
	ImmutableID      string
	Description      string
	Tags             string
	Ata              string
	Source           string
	Deliver          string
	Status           string
	CreatedAt        string
	UpdatedAt        string
}

type BacklogInterventionCounters struct {
	ID         int64
	ProjectID  int64
	Name       string
	LastNumber int
	CreatedAt  string
	UpdatedAt  string
}

type Cycle struct {
	ID                int64
	ProjectID         int64
	CycleNumber       int
	Status            string
	CurrentPhaseIndex int
	PhaseCount        int
	AutoMode          string
	StartedAt         string
	FinishedAt        string
}

type Phase struct {
	ID            int64
	CycleID       int64
	Name          string
	Index         int
	InputFiles    []string
	OutputFile    string
	DocTypeOutput string
	PromptName    string
	Status        string
	ProposalState string
	StartedAt     string
	FinishedAt    string
}

type CycleArtifact struct {
	ID             int64
	CycleID        int64
	BackupContent  string
	CurrentContent string
	CanonicalName  string
	CanonicalType  string
	ArtifactPath   string
	StartedAt      string
	UpdatedAt      string
}

type PhaseConversation struct {
	ID        int64
	PhaseID   int64
	CreatedAt string
	Actor     string
	Content   string
}

type PhaseAttachment struct {
	ID          int64
	PhaseID     int64
	CreatedAt   string
	Actor       string
	FilePath    string
	FileName    string
	Content     []byte
	ContentText string
}

type ChangeSet struct {
	ID                      int64
	PhaseID                 int64
	CycleArtifactID         int64
	FileName                string
	Completed               bool
	CurrentChangeChunkIndex int
	ChangeChunkCount        int
	CurrentOffset           int
	StartedAt               string
	UpdatedAt               string
}

type ChangeChunk struct {
	ID            int64
	PhaseID       int64
	ChangeSetID   int64
	Index         int
	Status        string
	BlockLocation string
	ChangeContent string
	StartedAt     string
	UpdatedAt     string
}

type ChunkModel struct {
	Index    int
	Location string
	Content  string
	Offset   int
}

type OperationalEvent struct {
	ID          int64
	ProjectID   int64
	CycleID     *int64
	PhaseID     *int64
	EventType   string
	Message     string
	PayloadJSON string
	CreatedAt   string
}

// Configuration model for mede.config.json

type MedeDirectoriesConfig struct {
	MeetingMinutes                  string `json:"meetingMinutes"`
	ArchitecturalDecisions          string `json:"architecturalDecisions"`
	SystemMaintenanceSpecifications string `json:"systemMaintenanceSpecifications"`
	DeliveryLog                     string `json:"deliveryLog"`
}

type MedeFileNamesConfig struct {
	InitialUnderstanding      string `json:"initialUnderstanding"`
	Readme                    string `json:"readme"`
	CurrentState              string `json:"currentState"`
	ScopeAndVision            string `json:"scopeAndVision"`
	FunctionalRequirements    string `json:"functionalRequirements"`
	NonFunctionalRequirements string `json:"nonFunctionalRequirements"`
	DataModel                 string `json:"dataModel"`
	Timeline                  string `json:"timeline"`
}

type MedePrefixesConfig struct {
	MeetingMinutes                  string `json:"meetingMinutes"`
	ArchitecturalDecisions          string `json:"architecturalDecisions"`
	SystemMaintenanceSpecifications string `json:"systemMaintenanceSpecifications"`
	DeliveryLog                     string `json:"deliveryLog"`
}

type MedeOAuthConfig struct {
	DeviceAuthURL string `json:"deviceAuthUrl,omitempty"`
	TokenURL      string `json:"tokenUrl,omitempty"`
	ClientID      string `json:"clientId,omitempty"`
	Scope         string `json:"scope,omitempty"`
	Tenant        string `json:"tenant,omitempty"`
	CallbackPort  int    `json:"callbackPort,omitempty"`
}

type MedeLlmProfileConfig struct {
	Provider          string           `json:"provider,omitempty"`
	Model             string           `json:"model,omitempty"`
	Endpoint          string           `json:"endpoint,omitempty"`
	ApiKeyEnv         string           `json:"apiKeyEnv,omitempty"`
	Auth              string           `json:"auth,omitempty"` // apiKey | oauth | adc | agent
	OAuth             *MedeOAuthConfig `json:"oauth,omitempty"`
	Temperature       *float64         `json:"temperature,omitempty"`
	MaxTokens         *int             `json:"maxTokens,omitempty"`
	TimeoutMs         *int             `json:"timeoutMs,omitempty"`
	CredentialsHelper string           `json:"credentialsHelper,omitempty"`
}

type MedeLlmConfig struct {
	Provider          string                          `json:"provider,omitempty"`
	Model             string                          `json:"model,omitempty"`
	Endpoint          string                          `json:"endpoint,omitempty"`
	ApiKeyEnv         string                          `json:"apiKeyEnv,omitempty"`
	Auth              string                          `json:"auth,omitempty"`
	OAuth             *MedeOAuthConfig                `json:"oauth,omitempty"`
	Temperature       *float64                        `json:"temperature,omitempty"`
	MaxTokens         *int                            `json:"maxTokens,omitempty"`
	TimeoutMs         *int                            `json:"timeoutMs,omitempty"`
	CredentialsHelper string                          `json:"credentialsHelper,omitempty"`
	ActiveProfile     string                          `json:"activeProfile,omitempty"`
	Profiles          map[string]MedeLlmProfileConfig `json:"profiles,omitempty"`
}

type MedePromptsConfig struct {
	Meeting                         string `json:"meeting,omitempty"`
	ArchitecturalDecisions          string `json:"architecturalDecisions,omitempty"`
	SystemMaintenanceSpecifications string `json:"systemMaintenanceSpecifications,omitempty"`
	DeliveryLog                     string `json:"deliveryLog,omitempty"`
	FunctionalRequirements          string `json:"functionalRequirements,omitempty"`
	NonFunctionalRequirements       string `json:"nonFunctionalRequirements,omitempty"`
	DataModel                       string `json:"dataModel,omitempty"`
	Timeline                        string `json:"timeline,omitempty"`
	ScopeAndVision                  string `json:"scopeAndVision,omitempty"`
	Readme                          string `json:"readme,omitempty"`
	CurrentState                    string `json:"currentState,omitempty"`
	InitialUnderstanding            string `json:"initialUnderstanding,omitempty"`
}

type MedeShortDescriptionSlugConfig struct {
	Enabled bool   `json:"enabled"`
	Prompt  string `json:"prompt,omitempty"`
}

type MedeConfigModel struct {
	ConfigVersion        int                             `json:"configVersion,omitempty"`
	Language             string                          `json:"language"`
	DocsRoot             string                          `json:"docsRoot"`
	EnvFile              string                          `json:"envFile,omitempty"`
	ProjectName          string                          `json:"projectName,omitempty"`
	ClientName           string                          `json:"clientName,omitempty"`
	SupplierName         string                          `json:"supplierName,omitempty"`
	Directories          MedeDirectoriesConfig           `json:"directories"`
	FileNames            MedeFileNamesConfig             `json:"fileNames"`
	Prefixes             MedePrefixesConfig              `json:"prefixes"`
	Llm                  MedeLlmConfig                   `json:"llm"`
	LlmRouting           map[string]string               `json:"llmRouting,omitempty"`
	SystemPrompts        *MedePromptsConfig              `json:"systemPrompts,omitempty"`
	Prompts              *MedePromptsConfig              `json:"prompts,omitempty"`
	ShortDescriptionSlug *MedeShortDescriptionSlugConfig `json:"shortDescriptionSlug,omitempty"`
}
