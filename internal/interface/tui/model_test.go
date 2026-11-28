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
	if !strings.Contains(m2.View(), "Saindo") {
		t.Fatal("expected quitting view text")
	}
}

func TestTuiAllKeysAndErrors(t *testing.T) {
	vm := &services.TuiViewModel{ProjectName: "MEDE", CycleStatus: "NONE"}
	var discarded, approved, rejected, reloaded bool
	m := NewModel(vm, ActionCallbacks{
		Reload:     func() (*services.TuiViewModel, error) { reloaded = true; return vm, nil },
		DiscardAll: func() error { discarded = true; return nil },
		Approve:    func() error { approved = true; return nil },
		Reject:     func() error { rejected = true; return nil },
	})
	_ = m.Init()
	_ = m.View()
	mNext, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	mNext, _ = mNext.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	mNext, _ = mNext.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	mNext, _ = mNext.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'A'}})
	mNext, _ = mNext.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	if !reloaded || !discarded || !approved || !rejected {
		t.Fatalf("expected all callbacks triggered: r=%v d=%v A=%v R=%v", reloaded, discarded, approved, rejected)
	}

	// Error paths
	errFail := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}
	mErr := NewModel(vm, ActionCallbacks{
		ApplyAll:   func() error { return errTui },
		DiscardAll: func() error { return errTui },
		Approve:    func() error { return errTui },
		Reject:     func() error { return errTui },
		Reload:     func() (*services.TuiViewModel, error) { return nil, errTui },
	})
	for _, k := range []tea.KeyMsg{
		errFail,
		{Type: tea.KeyRunes, Runes: []rune{'d'}},
		{Type: tea.KeyRunes, Runes: []rune{'A'}},
		{Type: tea.KeyRunes, Runes: []rune{'R'}},
		{Type: tea.KeyRunes, Runes: []rune{'r'}},
	} {
		res, _ := mErr.Update(k)
		mErr = res.(Model)
		if !strings.Contains(mErr.View(), "Erro:") {
			t.Fatalf("expected error status in view for key %v", k)
		}
	}
}

var errTui = &tuiErr{}

type tuiErr struct{}

func (e *tuiErr) Error() string { return "boom" }
