package enums

import "strings"

type BacklogStatus string

const (
	BacklogStatusPendente              BacklogStatus = "Pendente"
	BacklogStatusEmAndamento           BacklogStatus = "Em andamento"
	BacklogStatusConcluido             BacklogStatus = "Concluído"
	BacklogStatusCancelado             BacklogStatus = "Cancelado"
	BacklogStatusEsclarecido           BacklogStatus = "Esclarecido"
	BacklogStatusAguardando            BacklogStatus = "Aguardando"
	BacklogStatusAguardandoFormalizacao BacklogStatus = "Aguardando formalização"
)

// NormalizeStatus canonicalizes accented/case variants of backlog statuses.
func NormalizeStatus(s string) string {
	clean := strings.TrimSpace(strings.ToLower(s))
	switch clean {
	case "concluido", "concluído", "concluded", "done":
		return "concluido"
	case "em andamento", "in progress", "in_progress":
		return "em andamento"
	case "pendente", "pending":
		return "pendente"
	case "aguardando", "waiting":
		return "aguardando"
	case "aguardando formalizacao", "aguardando formalização":
		return "aguardando formalizacao"
	case "cancelado", "canceled", "cancelled":
		return "cancelado"
	case "esclarecido", "clarified":
		return "esclarecido"
	default:
		return clean
	}
}

var AllowedNatures = map[string]bool{
	"RF": true,
	"NF": true,
	"RN": true,
	"UX": true,
	"OP": true,
	"AR": true,
}

var AllowedInterventionTypes = map[string]bool{
	"BLI": true,
	"COR": true,
	"AJU": true,
	"EVO": true,
}

const (
	CycleStatusOpen     = "OPEN"
	CycleStatusAwaiting = "AWAITING_COMMIT"
	CycleStatusClosed   = "CLOSED"

	AutoModeNone       = "NONE"
	AutoModeApproveAll = "APPROVE_ALL"
	AutoModeRejectAll  = "REJECT_ALL"

	PhaseStatusPending             = "PENDING"
	PhaseStatusAwaitingSubmission  = "AWAITING_LLM_SUBMISSION"
	PhaseStatusRefining            = "REFINING"
	PhaseStatusAwaitingApproval    = "AWAITING_APPROVAL"
	PhaseStatusApproved            = "APPROVED"
	PhaseStatusRejected            = "REJECTED"

	ChunkStatusAwaitingApproval = "AWAITING_APPROVAL"
	ChunkStatusApproved         = "APPROVED"
	ChunkStatusRejected         = "REJECTED"
)
