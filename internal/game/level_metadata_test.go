package game

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLevelMetadataInitialization(t *testing.T) {
	l := Level{
		Title:       "Test Level",
		Description: "A test description",
		StartX:      1,
		StartY:      1,
		Grid: [][]Tile{
			{e, e, e},
			{e, e, e},
			{e, e, e},
		},
	}

	m := NewModel(l)

	if m.title != l.Title {
		t.Errorf("expected title to be %q, got %q", l.Title, m.title)
	}
	if m.description != l.Description {
		t.Errorf("expected description to be %q, got %q", l.Description, m.description)
	}
}

func TestLevelMetadataView(t *testing.T) {
	m := model{
		title:       "Gopher World",
		description: "Where gophers play",
		x:           0,
		y:           0,
		grid: [][]Tile{
			{e},
		},
	}

	view := m.View()

	if !strings.Contains(view, m.title) {
		t.Errorf("view does not contain level title %q", m.title)
	}
	if !strings.Contains(view, m.description) {
		t.Errorf("view does not contain level description %q", m.description)
	}
}

func TestLevelMetadataTransition(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil

	if m.title != "Push" {
		t.Fatalf("expected initial title 'Push', got %q", m.title)
	}

	// Solve level 1: push, push into lock, walk to the door.
	for _, key := range []string{"l", "l", "l", "l", "l"} {
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = newModel.(model)
	}

	if m.title != "Runway" {
		t.Errorf("expected title to update to 'Runway', got %q", m.title)
	}
	if m.levelIndex != 1 {
		t.Errorf("expected levelIndex 1, got %d", m.levelIndex)
	}
	if m.moves != 0 {
		t.Errorf("expected moves reset on new level, got %d", m.moves)
	}
	if m.totalMoves != 5 {
		t.Errorf("expected totalMoves 5, got %d", m.totalMoves)
	}
}

func TestLevelMetadataUndo(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil

	for _, key := range []string{"l", "l", "l", "l", "l"} {
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = newModel.(model)
	}
	if m.title != "Runway" {
		t.Fatalf("failed to transition to Runway")
	}

	// Undo must not take the player back to the previous level.
	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	res := newModel.(model)
	if res.title != "Runway" {
		t.Errorf("expected title to stay 'Runway' after undo, got %q", res.title)
	}
}
