package game

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

var (
	box = b()
)

func Test_Level_Initialization(t *testing.T) {
	l := Level{
		StartX: 5,
		StartY: 10,
		Grid: [][]Tile{
			{e, w},
			{e, e},
		},
	}

	m := NewModel(l)

	if m.x != l.StartX {
		t.Errorf("expected model x to be %d, got %d", l.StartX, m.x)
	}
	if m.y != l.StartY {
		t.Errorf("expected model y to be %d, got %d", l.StartY, m.y)
	}
	if len(m.grid) != len(l.Grid) {
		t.Errorf("expected grid height to be %d, got %d", len(l.Grid), len(m.grid))
	}
}

func Test_Character_Movement(t *testing.T) {
	grid := [][]Tile{
		{e, e, e},
		{e, w, e},
		{e, e, e},
	}

	m := model{
		x:    0,
		y:    0,
		grid: grid,
	}

	tests := []struct {
		name     string
		msg      tea.Msg
		wantX    int
		wantY    int
		wantQuit bool
	}{
		{
			name:  "move right",
			msg:   tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")},
			wantX: 1,
			wantY: 0,
		},
		{
			name:  "move down",
			msg:   tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")},
			wantX: 1,
			wantY: 0, // (1,1) is wall
		},
		{
			name:  "move right again",
			msg:   tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")},
			wantX: 2,
			wantY: 0,
		},
		{
			name:  "move down at col 2",
			msg:   tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")},
			wantX: 2,
			wantY: 1,
		},
	}

	// Sequential test
	currModel := tea.Model(m)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cmd tea.Cmd
			currModel, cmd = currModel.Update(tt.msg)
			m = currModel.(model)
			if m.x != tt.wantX || m.y != tt.wantY {
				t.Errorf("%s: got (x:%d, y:%d), want (x:%d, y:%d)", tt.name, m.x, m.y, tt.wantX, tt.wantY)
			}
			if tt.wantQuit && (cmd == nil || cmd() != tea.Quit()) {
				t.Errorf("%s: expected tea.Quit", tt.name)
			}
		})
	}
}

func Test_Individual_Character_Movement(t *testing.T) {
	grid := [][]Tile{
		{e, e, e},
		{e, w, e},
		{e, e, e},
	}

	tests := []struct {
		name   string
		startX int
		startY int
		key    string
		wantX  int
		wantY  int
	}{
		{"move right", 0, 0, "l", 1, 0},
		{"move left", 1, 0, "h", 0, 0},
		{"move down", 0, 0, "j", 0, 1},
		{"move up", 0, 1, "k", 0, 0},
		{"boundary left", 0, 0, "h", 0, 0},
		{"boundary right", 2, 0, "l", 2, 0},
		{"boundary up", 0, 0, "k", 0, 0},
		{"boundary down", 0, 2, "j", 0, 2},
		{"wall right", 0, 1, "l", 0, 1},
		{"wall left", 2, 1, "h", 2, 1},
		{"wall down", 1, 0, "j", 1, 0},
		{"wall up", 1, 2, "k", 1, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{x: tt.startX, y: tt.startY, grid: grid}
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			if len(tt.key) > 1 { // handle special keys if needed
				// but here we only use single runes
			}
			newModel, _ := m.Update(msg)
			res := newModel.(model)
			if res.x != tt.wantX || res.y != tt.wantY {
				t.Errorf("%s: moved from (%d,%d) to (%d,%d) with %s, want (%d,%d)",
					tt.name, tt.startX, tt.startY, res.x, res.y, tt.key, tt.wantX, tt.wantY)
			}
		})
	}
}

func Test_Quit(t *testing.T) {
	m := model{x: 0, y: 0, grid: [][]Tile{{e}}}

	// Test 'q'
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}
	_, cmd := m.Update(msg)
	if cmd == nil || cmd() != tea.Quit() {
		t.Error("expected tea.Quit for 'q'")
	}

	// Test 'ctrl+c'
	msg = tea.KeyMsg{Type: tea.KeyCtrlC}
	_, cmd = m.Update(msg)
	if cmd == nil || cmd() != tea.Quit() {
		t.Error("expected tea.Quit for 'ctrl+c'")
	}
}

func Test_Door_Advance(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil

	// Solve level 1 and walk through the open door.
	for _, key := range []string{"l", "l", "l", "l", "l"} {
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = newModel.(model)
	}
	if m.levelIndex != 1 || m.title != "Runway" {
		t.Errorf("expected to advance to Runway, got level %d %q", m.levelIndex, m.title)
	}
}

func Test_Door_Shut_While_Locks_Remain(t *testing.T) {
	m := model{
		x:              0,
		y:              0,
		grid:           [][]Tile{{e, newDoor()}},
		locksRemaining: 1,
	}
	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	res := newModel.(model)
	if res.x != 0 {
		t.Errorf("shut door should block movement, player at x=%d", res.x)
	}
	if res.message == "" {
		t.Error("expected feedback message for shut door")
	}
}

// soundFromCmd unwraps a command (possibly a batch of sound + flash
// tick) and returns the soundMsg it produces.
func soundFromCmd(cmd tea.Cmd) (soundMsg, bool) {
	if cmd == nil {
		return "", false
	}
	switch msg := cmd().(type) {
	case soundMsg:
		return msg, true
	case tea.BatchMsg:
		for _, c := range msg {
			if sm, ok := soundFromCmd(c); ok {
				return sm, true
			}
		}
	}
	return "", false
}

func Test_Sound_Triggers(t *testing.T) {
	// Pushing a box into water fills it and splashes.
	grid := [][]Tile{
		{e, b(), water},
		{e, e, e},
	}
	m := model{x: 0, y: 0, grid: grid}

	newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	res := newModel.(model)

	if res.x != 1 || res.y != 0 {
		t.Errorf("expected movement to (1,0), got (%d,%d)", res.x, res.y)
	}
	if res.grid[0][2].Kind() != emptyKind {
		t.Errorf("water should be filled, got %v", res.grid[0][2].Kind())
	}
	if cmd == nil {
		t.Fatal("expected a command for sound")
	}
	soundM, ok := soundFromCmd(cmd)
	if !ok {
		t.Fatal("expected command to produce a soundMsg")
	}
	if string(soundM) != "splash" {
		t.Errorf("expected sound 'splash', got '%s'", string(soundM))
	}

	m2, cmd2 := res.Update(soundM)
	res2 := m2.(model)
	if res2.sound != "splash" {
		t.Errorf("expected model.sound to be 'splash', got '%s'", res2.sound)
	}
	if cmd2 != nil {
		t.Error("expected nil command after soundMsg")
	}

	m3, _ := res2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")})
	res3 := m3.(model)
	if res3.sound != "" {
		t.Error("expected model.sound to be cleared after move")
	}
}

func Test_Water_Blocks_Player(t *testing.T) {
	m := model{x: 0, y: 0, grid: [][]Tile{{e, water}}}
	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	res := newModel.(model)
	if res.x != 0 {
		t.Errorf("water should block the player, player at x=%d", res.x)
	}
}

func Test_Push_Box(t *testing.T) {
	tests := []struct {
		name      string
		grid      [][]Tile
		startX    int
		startY    int
		key       string
		wantX     int
		wantY     int
		boxStartX int
		boxStartY int
		boxEndX   int
		boxEndY   int
		canMove   bool
	}{
		{
			name: "push box right into empty space",
			grid: [][]Tile{
				{e, box, e, e},
			},
			startX:    0,
			startY:    0,
			key:       "l",
			wantX:     1,
			wantY:     0,
			boxStartX: 1,
			boxStartY: 0,
			boxEndX:   2,
			boxEndY:   0,
			canMove:   true,
		},
		{
			name: "push box right into wall",
			grid: [][]Tile{
				{e, box, w},
			},
			startX:    0,
			startY:    0,
			key:       "l",
			wantX:     0,
			wantY:     0,
			boxStartX: 1,
			boxStartY: 0,
			boxEndX:   1, // should not move
			boxEndY:   0,
			canMove:   false,
		},
		{
			name: "push box right into another box",
			grid: [][]Tile{
				{e, box, box, e},
			},
			startX:    0,
			startY:    0,
			key:       "l",
			wantX:     1,
			wantY:     0,
			boxStartX: 1,
			boxStartY: 0,
			boxEndX:   2,
			boxEndY:   0,
			canMove:   true,
		},
		{
			name: "push box right into boundary",
			grid: [][]Tile{
				{e, box},
			},
			startX:    0,
			startY:    0,
			key:       "l",
			wantX:     0,
			wantY:     0,
			boxStartX: 1,
			boxStartY: 0,
			boxEndX:   1, // should not move
			boxEndY:   0,
			canMove:   false,
		},
		{
			name: "push box down into empty space",
			grid: [][]Tile{
				{e},
				{box},
				{e},
			},
			startX:    0,
			startY:    0,
			key:       "j",
			wantX:     0,
			wantY:     1,
			boxStartX: 0,
			boxStartY: 1,
			boxEndX:   0,
			boxEndY:   2,
			canMove:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Deep copy grid to avoid side effects between tests
			gridCopy := make([][]Tile, len(tt.grid))
			for i := range tt.grid {
				gridCopy[i] = make([]Tile, len(tt.grid[i]))
				copy(gridCopy[i], tt.grid[i])
			}

			m := model{x: tt.startX, y: tt.startY, grid: gridCopy}
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			newModel, cmd := m.Update(msg)
			res := newModel.(model)

			if res.x != tt.wantX || res.y != tt.wantY {
				t.Errorf("%s: player moved to (%d,%d), want (%d,%d)", tt.name, res.x, res.y, tt.wantX, tt.wantY)
			}

			if tt.canMove {
				if cmd == nil {
					t.Errorf("%s: expected a command for sound", tt.name)
				} else {
					sm, ok := soundFromCmd(cmd)
					if !ok {
						t.Errorf("%s: expected command to produce a soundMsg", tt.name)
					} else if name := strings.Split(string(sm), ":")[0]; name != "push" && name != "merge" {
						t.Errorf("%s: expected push/merge sound, got '%s'", tt.name, string(sm))
					}
				}
			}

			// Check box final position
			if tt.canMove {
				if res.grid[tt.boxStartY][tt.boxStartX].Kind() == boxKind {
					t.Errorf("%s: box still at original position (%d,%d)", tt.name, tt.boxStartX, tt.boxStartY)
				}
				if res.grid[tt.boxEndY][tt.boxEndX].Kind() != boxKind {
					t.Errorf("%s: box NOT at target position (%d,%d)", tt.name, tt.boxEndX, tt.boxEndY)
				}
			} else {
				if res.grid[tt.boxStartY][tt.boxStartX].Kind() != boxKind {
					t.Errorf("%s: box moved from (%d,%d) but it shouldn't have", tt.name, tt.boxStartX, tt.boxStartY)
				}
			}
		})
	}
}

func Test_Undo(t *testing.T) {
	grid := [][]Tile{
		{e, e, e},
		{e, box, e},
		{e, e, e},
	}

	m := model{
		x:    0,
		y:    0,
		grid: grid,
	}

	// Move right to (1,0)
	msgL := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")}
	m1, _ := m.Update(msgL)
	res1 := m1.(model)
	if res1.x != 1 || res1.moves != 1 {
		t.Fatalf("Move 1 failed: got (x:%d, moves:%d), want (x:1, moves:1)", res1.x, res1.moves)
	}

	// Move down to (1,1) pushing box to (1,2)
	msgJ := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}
	m2, _ := res1.Update(msgJ)
	res2 := m2.(model)
	if res2.y != 1 || res2.moves != 2 {
		t.Fatalf("Move 2 failed: got (y:%d, moves:%d), want (y:1, moves:2)", res2.y, res2.moves)
	}
	if res2.grid[2][1].Kind() != boxKind {
		t.Fatal("Box not pushed to (1,2)")
	}

	// Undo move 2
	msgU := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")}
	m3, _ := res2.Update(msgU)
	res3 := m3.(model)
	if res3.x != 1 || res3.y != 0 || res3.moves != 1 {
		t.Errorf("Undo failed: got (x:%d, y:%d, moves:%d), want (x:1, y:0, moves:1)", res3.x, res3.y, res3.moves)
	}
	if res3.grid[1][1].Kind() != boxKind || res3.grid[2][1].Kind() != emptyKind {
		t.Error("Box state not restored correctly after undo")
	}

	// Undo move 1
	m4, _ := res3.Update(msgU)
	res4 := m4.(model)
	if res4.x != 0 || res4.y != 0 || res4.moves != 0 {
		t.Errorf("Undo 2 failed: got (x:%d, y:%d, moves:%d), want (x:0, y:0, moves:0)", res4.x, res4.y, res4.moves)
	}

	// Undo when no history
	m5, _ := res4.Update(msgU)
	res5 := m5.(model)
	if res5.x != 0 || res5.y != 0 || res5.moves != 0 {
		t.Error("Undo with empty history changed state")
	}
}
