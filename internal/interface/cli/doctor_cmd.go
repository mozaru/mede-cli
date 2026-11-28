package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type DoctorCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // "ok" | "warn" | "fail"
	Message string `json:"message"`
	Action  string `json:"action,omitempty"`
}

type DoctorReport struct {
	OK         bool          `json:"ok"`
	Summary    DoctorSummary `json:"summary"`
	Checks     []DoctorCheck `json:"checks"`
	HasPending bool          `json:"hasPending"`
}

type DoctorSummary struct {
	OK       int `json:"ok"`
	Warnings int `json:"warnings"`
	Failures int `json:"failures"`
}

func RunDoctor(projectRoot, homeDir, currentVersion string, offline bool) DoctorReport {
	if projectRoot == "" {
		projectRoot, _ = os.Getwd()
	}
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}

	var checks []DoctorCheck

	// 1. Binary & runtime
	exePath, _ := os.Executable()
	checks = append(checks, DoctorCheck{
		Name:    "binario",
		Status:  "ok",
		Message: fmt.Sprintf("mede-cli v%s (%s/%s) em %s", strings.TrimPrefix(currentVersion, "v"), runtime.GOOS, runtime.GOARCH, exePath),
	})

	// 2. Environment files (.env.mede / .env)
	envMedeExists := fileExists(filepath.Join(projectRoot, ".env.mede"))
	envExists := fileExists(filepath.Join(projectRoot, ".env"))
	switch {
	case envMedeExists && envExists:
		checks = append(checks, DoctorCheck{
			Name:    "env",
			Status:  "ok",
			Message: ".env.mede (prioritário) e .env detectados",
		})
	case envMedeExists:
		checks = append(checks, DoctorCheck{
			Name:    "env",
			Status:  "ok",
			Message: ".env.mede detectado",
		})
	case envExists:
		checks = append(checks, DoctorCheck{
			Name:    "env",
			Status:  "ok",
			Message: ".env detectado",
		})
	default:
		checks = append(checks, DoctorCheck{
			Name:    "env",
			Status:  "ok",
			Message: "Nenhum .env.mede ou .env no diretório (opcional no modo MCP sem API key)",
		})
	}

	// 3. MEDE workspace & SQLite
	medeDir := filepath.Join(projectRoot, ".mede")
	cfgPath := filepath.Join(projectRoot, "mede.config.json")
	if !dirExists(medeDir) && !fileExists(cfgPath) {
		checks = append(checks, DoctorCheck{
			Name:    "workspace",
			Status:  "warn",
			Message: "Projeto MEDE ainda não inicializado neste diretório",
			Action:  "Execute 'mede-cli init' para inicializar a governança documental",
		})
	} else {
		c, err := NewContainer(projectRoot)
		if err != nil {
			checks = append(checks, DoctorCheck{
				Name:    "workspace",
				Status:  "fail",
				Message: fmt.Sprintf("Falha ao abrir banco/workspace MEDE: %v", err),
				Action:  "Verifique permissões em .mede/mede.sqlite ou execute 'mede-cli init'",
			})
		} else {
			defer c.Close()
			_, _ = c.Reconstructor.Reconstruct()
			checks = append(checks, DoctorCheck{
				Name:    "workspace",
				Status:  "ok",
				Message: "Workspace MEDE e SQLite WAL operacionais",
			})

			// 4. Active cycle & pending items
			proj, err := c.ProjectRepo.GetFirst()
			if err != nil {
				checks = append(checks, DoctorCheck{
					Name:    "ciclo",
					Status:  "fail",
					Message: fmt.Sprintf("Erro ao consultar projeto no SQLite: %v", err),
				})
			} else if proj == nil {
				checks = append(checks, DoctorCheck{
					Name:    "ciclo",
					Status:  "warn",
					Message: "Projeto sem registro inicial no banco",
					Action:  "Execute 'mede-cli init'",
				})
			} else {
				cycle, _ := c.CycleRepo.GetCurrent(proj.ID)
				if cycle != nil {
					pendingNote := ""
					if phase, _ := c.PhaseRepo.GetByIndex(cycle.ID, cycle.CurrentPhaseIndex); phase != nil {
						if cs, _ := c.ChangeSetRepo.GetCurrent(phase.ID); cs != nil && !cs.Completed {
							pendingNote = " com change-set pendente de revisão/aplicação"
						}
					}
					checks = append(checks, DoctorCheck{
						Name:    "ciclo",
						Status:  "warn",
						Message: fmt.Sprintf("Ciclo ativo #%d (%s)%s", cycle.ID, cycle.Status, pendingNote),
						Action:  "Execute 'mede-cli status' para ver o próximo passo ou 'mede-cli commit' / 'mede-cli rollback'",
					})
				} else {
					checks = append(checks, DoctorCheck{
						Name:    "ciclo",
						Status:  "ok",
						Message: "Nenhum ciclo em aberto (pronto para novo ciclo)",
					})
				}
			}

			// 5. Causal consistency
			if fileExists(cfgPath) {
				res, _, valErr := c.ValidateService.Validate(false)
				if valErr != nil {
					checks = append(checks, DoctorCheck{
						Name:    "consistencia",
						Status:  "warn",
						Message: fmt.Sprintf("Não foi possível validar consistência causal: %v", valErr),
						Action:  "Execute 'mede-cli validate' para detalhes",
					})
				} else if !res.OK {
					checks = append(checks, DoctorCheck{
						Name:    "consistencia",
						Status:  "warn",
						Message: fmt.Sprintf("%d inconsistência(s) documental(is) detectada(s)", len(res.Issues)),
						Action:  "Execute 'mede-cli validate' para inspecionar as pendências",
					})
				} else {
					checks = append(checks, DoctorCheck{
						Name:    "consistencia",
						Status:  "ok",
						Message: "Consistência causal validada (0 inconsistências)",
					})
				}
			}
		}
	}

	// 6. LLM provider / API-keyless MCP readiness
	apiKey := firstNonEmptyEnv("MEDE_API_KEY", "OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GEMINI_API_KEY")
	provider := strings.TrimSpace(os.Getenv("MEDE_LLM_PROVIDER"))
	if apiKey != "" {
		if provider == "" {
			provider = "auto"
		}
		checks = append(checks, DoctorCheck{
			Name:    "llm_mcp",
			Status:  "ok",
			Message: fmt.Sprintf("API key configurada (provedor: %s) + modo MCP stdio disponível", provider),
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:    "llm_mcp",
			Status:  "ok",
			Message: "Sem API key configurada — pronto para operar via MCP stdio (mede-cli mcp) guiando o agente",
		})
	}

	// 7. MCP agent registrations
	mcpCandidates := []string{
		filepath.Join(projectRoot, ".mcp.json"),
		filepath.Join(projectRoot, ".cursor", "mcp.json"),
		filepath.Join(projectRoot, ".vscode", "mcp.json"),
	}
	if homeDir != "" {
		mcpCandidates = append(mcpCandidates,
			filepath.Join(homeDir, ".claude.json"),
			filepath.Join(homeDir, ".cursor", "mcp.json"),
			filepath.Join(homeDir, ".gemini", "antigravity", "mcp_config.json"),
		)
	}
	registeredCount := 0
	for _, p := range mcpCandidates {
		if raw, err := os.ReadFile(p); err == nil && strings.Contains(string(raw), `"mede-cli"`) {
			registeredCount++
		}
	}
	if registeredCount > 0 {
		checks = append(checks, DoctorCheck{
			Name:    "mcp_agents",
			Status:  "ok",
			Message: fmt.Sprintf("MCP mede-cli registrado em %d arquivo(s) de agente", registeredCount),
		})
	} else {
		checks = append(checks, DoctorCheck{
			Name:    "mcp_agents",
			Status:  "warn",
			Message: "MCP mede-cli ainda não registrado em nenhum agente local",
			Action:  "Execute 'mede-cli mcp install' para registrar em Claude, Cursor, Antigravity e VS Code",
		})
	}

	// 8. Update check (unless --offline)
	if !offline {
		res, err := checkForUpdatesWithTimeout(currentVersion, 4*time.Second)
		if err != nil {
			checks = append(checks, DoctorCheck{
				Name:    "atualizacao",
				Status:  "warn",
				Message: fmt.Sprintf("Não foi possível verificar atualizações (%v)", err),
				Action:  "Execute 'mede-cli check' quando estiver online",
			})
		} else if !res.UpToDate {
			checks = append(checks, DoctorCheck{
				Name:    "atualizacao",
				Status:  "warn",
				Message: fmt.Sprintf("Nova versão disponível: %s (atual: %s)", res.LatestVersion, res.CurrentVersion),
				Action:  "Execute 'mede-cli update' para atualizar",
			})
		} else {
			checks = append(checks, DoctorCheck{
				Name:    "atualizacao",
				Status:  "ok",
				Message: fmt.Sprintf("Versão mais recente instalada (%s)", res.CurrentVersion),
			})
		}
	}

	var summary DoctorSummary
	for _, chk := range checks {
		switch chk.Status {
		case "ok":
			summary.OK++
		case "warn":
			summary.Warnings++
		case "fail":
			summary.Failures++
		}
	}

	return DoctorReport{
		OK:         summary.Failures == 0,
		Summary:    summary,
		Checks:     checks,
		HasPending: summary.Warnings > 0 || summary.Failures > 0,
	}
}

func formatDoctorReport(rep DoctorReport) string {
	var b strings.Builder
	b.WriteString("MEDE-CLI Doctor\n")
	b.WriteString("================\n")
	for _, chk := range rep.Checks {
		tag := "[OK]"
		if chk.Status == "warn" {
			tag = "[PENDÊNCIA]"
		} else if chk.Status == "fail" {
			tag = "[ERRO]"
		}
		fmt.Fprintf(&b, "%-11s %-13s %s\n", tag, chk.Name, chk.Message)
		if chk.Action != "" {
			fmt.Fprintf(&b, "            -> %s\n", chk.Action)
		}
	}
	fmt.Fprintf(&b, "\nResumo: %d ok, %d pendência(s), %d erro(s).", rep.Summary.OK, rep.Summary.Warnings, rep.Summary.Failures)
	return b.String()
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func registerDoctorCommand(root *cobra.Command, version string) {
	var offline bool
	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Verifica o funcionamento do mede-cli, ambiente e pendências",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, _ := os.Getwd()
			home, _ := os.UserHomeDir()
			rep := RunDoctor(cwd, home, version, offline)
			PrintResult(formatDoctorReport(rep), rep)
			if !rep.OK {
				return fmt.Errorf("doctor encontrou %d erro(s) crítico(s)", rep.Summary.Failures)
			}
			return nil
		},
	}
	doctorCmd.Flags().BoolVar(&offline, "offline", false, "Pula a verificação remota de atualizações")
	root.AddCommand(doctorCmd)
}
