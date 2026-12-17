package game

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func Test_History_Cleared_On_Level_Change(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil

	for _, key := range []string{"l", "l", "l", "l", "l"} {
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = newModel.(model)
	}

	if m.title != "Runway" {
		t.Errorf("expected level title 'Runway', got '%s'", m.title)
	}
	if len(m.history) != 0 {
		t.Errorf("expected history to be cleared, but it has %d states", len(m.history))
	}
	if m.moves != 0 {
		t.Errorf("expected moves to be reset, but it is %d", m.moves)
	}

	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	resUndo := newModel.(model)
	if resUndo.title != "Runway" {
		t.Errorf("undo took player back to previous level! title is '%s'", resUndo.title)
	}
}
