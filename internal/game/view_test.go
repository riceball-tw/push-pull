package game

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// With a known terminal size the whole board is centered instead of
// huddling in the top-left corner.
func TestViewCentersWithTerminalSize(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(model)
	view := m.View()
	if lipgloss.Height(view) != 24 {
		t.Errorf("centered view should fill terminal height, got %d lines", lipgloss.Height(view))
	}
	lines := strings.Split(view, "\n")
	// First lines are padding; the title appears below them, indented.
	titleLine := -1
	for i, line := range lines {
		if strings.Contains(line, "Level 1/10") {
			titleLine = i
			if !strings.HasPrefix(line, " ") {
				t.Errorf("title should be indented when centered: %q", line)
			}
		}
	}
	if titleLine <= 0 {
		t.Errorf("title should be vertically centered, found at line %d", titleLine)
	}
}

// Without a terminal size the view renders compactly (plain terminal,
// tests, pipes).
func TestViewCompactWithoutTerminalSize(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil
	if got := lipgloss.Height(m.View()); got > 14 {
		t.Errorf("compact view should be short, got %d lines", got)
	}
}

// Pushing a box flashes its new tile and labels the change; the
// flash expires on ticks.
func TestPushFeedbackFlash(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	m = updated.(model)
	if m.flashTTL == 0 || m.flashLabel != "+1 = 1" {
		t.Fatalf("expected +1 flash after push, got ttl=%d label=%q", m.flashTTL, m.flashLabel)
	}
	if !strings.Contains(m.View(), "+1 = 1") {
		t.Error("view should show the flash label")
	}
	for m.flashTTL > 0 {
		updated, _ = m.Update(tickMsg{})
		m = updated.(model)
	}
	if m.flashLabel != "" {
		t.Errorf("flash label should clear after expiry, got %q", m.flashLabel)
	}
}

// Box color encodes charge; counts beyond the palette clamp.
func TestBoxStyleClamps(t *testing.T) {
	if boxStyle(0).GetBackground() == boxStyle(3).GetBackground() {
		t.Error("box color should change with count")
	}
	if boxStyle(99).GetBackground() != boxStyle(5).GetBackground() {
		t.Error("box color should clamp at the top of the palette")
	}
}
