package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mozaru/mede-cli/internal/application/services"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Padding(0, 1)
	panelStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(0, 1)
	activeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type ActionCallbacks struct {
	ApplyAll   func() error
	DiscardAll func() error
	Approve    func() error
	Reject     func() error
	Commit     func() error
	Rollback   func() error
	Reload     func() (*services.TuiViewModel, error)
}

type Model struct {
	vm       *services.TuiViewModel
	cb       ActionCallbacks
	status   string
	quitting bool
}

func NewModel(vm *services.TuiViewModel, cb ActionCallbacks) Model {
	if vm == nil {
		vm = &services.TuiViewModel{CycleStatus: "NONE"}
	}
	return Model{vm: vm, cb: cb}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "r":
			if m.cb.Reload != nil {
				if vm, err := m.cb.Reload(); err != nil {
					m.status = fmt.Sprintf("Erro: %v", err)
				} else {
					m.vm = vm
					m.status = "Estado atualizado."
				}
			}
		case "a":
			if m.cb.ApplyAll != nil {
				if err := m.cb.ApplyAll(); err != nil {
					m.status = fmt.Sprintf("Erro: %v", err)
				} else if m.cb.Reload != nil {
					if vm, err := m.cb.Reload(); err == nil {
						m.vm = vm
					}
					m.status = "Chunks aplicados."
				}
			}
		case "d":
			if m.cb.DiscardAll != nil {
				if err := m.cb.DiscardAll(); err != nil {
					m.status = fmt.Sprintf("Erro: %v", err)
				} else if m.cb.Reload != nil {
					if vm, err := m.cb.Reload(); err == nil {
						m.vm = vm
					}
					m.status = "Chunks descartados."
				}
			}
		case "A":
			if m.cb.Approve != nil {
				if err := m.cb.Approve(); err != nil {
					m.status = fmt.Sprintf("Erro: %v", err)
				} else if m.cb.Reload != nil {
					if vm, err := m.cb.Reload(); err == nil {
						m.vm = vm
					}
					m.status = "Fase aprovada."
				}
			}
		case "R":
			if m.cb.Reject != nil {
				if err := m.cb.Reject(); err != nil {
					m.status = fmt.Sprintf("Erro: %v", err)
				} else if m.cb.Reload != nil {
					if vm, err := m.cb.Reload(); err == nil {
						m.vm = vm
					}
					m.status = "Fase rejeitada."
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "Saindo do MEDE-CLI.\n"
	}

	var b strings.Builder
	b.WriteString(headerStyle.Render(fmt.Sprintf("MEDE-CLI v2.0 | Projeto: %s | Ciclo: %s (%d/%d) | Backlog: %d",
		m.vm.ProjectName, m.vm.CycleStatus, m.vm.PhaseIndex, m.vm.PhaseCount, m.vm.BacklogCnt)))
	b.WriteString("\n\n")

	var phasesSb strings.Builder
	phasesSb.WriteString("Fases do Ciclo:\n")
	if len(m.vm.Phases) == 0 {
		phasesSb.WriteString(mutedStyle.Render("  Nenhum ciclo ativo. Use 'mede-cli cycle' ou 'mede-cli mcp'."))
	} else {
		for _, p := range m.vm.Phases {
			line := fmt.Sprintf("  [%d] %-32s %s", p.Index, p.Name, p.Status)
			if p.Index == m.vm.PhaseIndex {
				phasesSb.WriteString(activeStyle.Render(line) + "\n")
			} else {
				phasesSb.WriteString(line + "\n")
			}
		}
	}
	b.WriteString(panelStyle.Render(phasesSb.String()))
	b.WriteString("\n")

	if m.vm.PendingDiff != "" {
		b.WriteString(panelStyle.Render("Diff Pendente (" + m.vm.CurrentFile + "):\n" + m.vm.PendingDiff))
		b.WriteString("\n")
	}

	if m.status != "" {
		b.WriteString(activeStyle.Render("Status: "+m.status) + "\n")
	}
	b.WriteString(mutedStyle.Render("Atalhos: [r] Atualizar  [a] Apply All  [d] Discard All  [A] Approve  [R] Reject  [q] Sair"))
	b.WriteString("\n")
	return b.String()
}
