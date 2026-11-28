package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mozaru/mede-cli/internal/application/services"
	"github.com/mozaru/mede-cli/internal/domain/entities"
)

func TestTuiModelInteractions(t *testing.T) {
	vm := &services.TuiViewModel{
		ProjectName: "11Mede",
		CycleStatus: "OPEN",
		PhaseIndex:  2,
		PhaseCount:  12,
		Phases: []entities.Phase{
			{Index: 1, Name: "EXTRACT_BACKLOG", Status: "APPROVED"},
			{Index: 2, Name: "GENERATE_MEETING", Status: "REFINING"},
		},
		CurrentFile: "docs/atas/ata-001.md",
		PendingDiff: "@@ -0,0 +1,1 @@\n+# Ata",
	}

	applied := false
	m := NewModel(vm, ActionCallbacks{
		ApplyAll: func() error { applied = true; return nil },
	})

	view := m.View()
	if !strings.Contains(view, "11Mede") || !strings.Contains(view, "GENERATE_MEETING") {
		t.Fatalf("unexpected view: %s", view)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if !applied {
		t.Fatal("expected ApplyAll callback to be triggered on 'a'")
	}

	m2, cmd := updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil || !m2.(Model).quitting {
		t.Fatal("expected quit command on 'q'")
	}
}
