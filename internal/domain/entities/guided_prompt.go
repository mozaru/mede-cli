package entities

// InputDocContext represents a causal input document injected into a phase prompt.
type InputDocContext struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// AttachmentContext represents a user-attached file for the current phase.
type AttachmentContext struct {
	FileName string `json:"fileName"`
	Content  string `json:"content"`
}

// GuidedPhasePrompt is returned by mede-cli when operating in Agent-Guided
// mode (MCP stdio or CLI without API key), instructing the calling LLM on
// what to generate, in what order, and how to isolate context per phase.
type GuidedPhasePrompt struct {
	CycleID                   int64               `json:"cycleId"`
	CycleStatus               string              `json:"cycleStatus"`
	AutoMode                  string              `json:"autoMode"`
	PhaseIndex                int                 `json:"phaseIndex"`
	PhaseCount                int                 `json:"phaseCount"`
	PhaseName                 string              `json:"phaseName"`
	PromptName                string              `json:"promptName"`
	TargetFile                string              `json:"targetFile"`
	ExpectedFormat            string              `json:"expectedFormat"` // "json_extract_backlog" | "mede_line_diff"
	SystemPrompt              string              `json:"systemPrompt"`
	UserPrompt                string              `json:"userPrompt"`
	ExtraInfo                 string              `json:"extraInfo,omitempty"`
	Attachments               []AttachmentContext `json:"attachments,omitempty"`
	InputDocs                 []InputDocContext   `json:"inputDocs,omitempty"`
	CompressedOutputDoc       string              `json:"compressedOutputDoc,omitempty"`
	ExecutionDirective        string              `json:"executionDirective"`
	ContextIsolationDirective string              `json:"contextIsolationDirective"`
	AutoLoopDirective         string              `json:"autoLoopDirective,omitempty"`
}
