package game

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type tileKind int

const (
	emptyKind tileKind = iota
	wallKind
	doorKind
	waterKind
	boxKind
	lockKind
)

type MoveResult struct {
	CanMove bool
	Sound   string
	// Event describes the feedback-worthy thing that just happened
	// ("push", "merge", "unlock", "splash", "door") and where, so the
	// model can flash the tile and pitch the sound by Count.
	Event string
	X, Y  int
	Count int
}

type Tile interface {
	Kind() tileKind
	MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult
	Count() int
	Clone() Tile
}

type baseTile struct {
	kind  tileKind
	sound string
}

func (t baseTile) Kind() tileKind {
	return t.kind
}

func (t baseTile) Count() int {
	return 0
}

type emptyTile struct {
	baseTile
}

func (t emptyTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	m.x, m.y = nx, ny
	return MoveResult{CanMove: true, Sound: t.sound}
}

func (t emptyTile) Clone() Tile {
	return t
}

type wallTile struct {
	baseTile
}

func (t wallTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	return MoveResult{CanMove: false}
}

func (t wallTile) Clone() Tile {
	return t
}

type waterTile struct {
	baseTile
}

func (t waterTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	m.message = "Water. A pushed box could fill it."
	return MoveResult{CanMove: false}
}

func (t waterTile) Clone() Tile {
	return t
}

type doorTile struct {
	baseTile
}

func (t doorTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	if m.locksRemaining > 0 {
		m.message = fmt.Sprintf("The door is shut: %d lock(s) left.", m.locksRemaining)
		return MoveResult{CanMove: false}
	}
	m.advance()
	return MoveResult{CanMove: true, Sound: t.sound, Event: "door"}
}

func (t doorTile) Clone() Tile {
	return t
}

type boxTile struct {
	baseTile
	count int
}

func (t *boxTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	if pull {
		// Cannot move INTO a box while pulling.
		return MoveResult{CanMove: false}
	}
	height := len(m.grid)
	width := len(m.grid[0])
	nnx, nny := nx+dx, ny+dy
	if nnx >= 0 && nnx < width && nny >= 0 && nny < height {
		behindBoxTile := m.grid[nny][nnx]
		if behindBoxTile.Kind() == emptyKind {
			// Push the box
			t.count++
			m.grid[nny][nnx] = m.grid[ny][nx]
			m.grid[ny][nx] = e
			m.x, m.y = nx, ny
			return MoveResult{CanMove: true, Sound: t.sound, Event: "push", X: nnx, Y: nny, Count: t.count}
		} else if behindBoxTile.Kind() == boxKind {
			// Merge the box
			t.count++
			if targetBox, ok := behindBoxTile.(*boxTile); ok {
				targetBox.count += t.count
				m.grid[ny][nx] = e
				m.x, m.y = nx, ny
				return MoveResult{CanMove: true, Sound: "merge", Event: "merge", X: nnx, Y: nny, Count: targetBox.count}
			}
		} else if behindBoxTile.Kind() == lockKind {
			// Push into lock: exact count only, box is spent.
			if targetLock, ok := behindBoxTile.(*lockTile); ok {
				if t.count == targetLock.requiredCount {
					m.grid[nny][nnx] = e
					m.grid[ny][nx] = e
					m.x, m.y = nx, ny
					m.locksRemaining--
					if m.locksRemaining == 0 {
						m.message = "Unlocked. The door is open."
					} else {
						m.message = fmt.Sprintf("Unlocked. %d lock(s) left.", m.locksRemaining)
					}
					return MoveResult{CanMove: true, Sound: "unlock", Event: "unlock", X: nnx, Y: nny, Count: t.count}
				}
				m.message = fmt.Sprintf("Lock needs %d, box is %d.", targetLock.requiredCount, t.count)
			}
		} else if behindBoxTile.Kind() == waterKind {
			// Sacrifice the box to fill the water.
			m.grid[nny][nnx] = e
			m.grid[ny][nx] = e
			m.x, m.y = nx, ny
			m.message = "The box fills the water."
			return MoveResult{CanMove: true, Sound: "splash", Event: "splash", X: nnx, Y: nny}
		}
	}
	return MoveResult{CanMove: false}
}

func (t *boxTile) Clone() Tile {
	return &boxTile{
		baseTile: t.baseTile,
		count:    t.count,
	}
}

type lockTile struct {
	baseTile
	requiredCount int
}

func (t *lockTile) MoveInto(m *model, nx, ny, dx, dy int, pull bool) MoveResult {
	return MoveResult{CanMove: false}
}

func (t *lockTile) Clone() Tile {
	return &lockTile{
		baseTile:      t.baseTile,
		requiredCount: t.requiredCount,
	}
}

func (t *lockTile) Count() int {
	return t.requiredCount
}

func (t *lockTile) DisplayChar() string {
	if t.requiredCount <= 9 {
		return fmt.Sprintf("%d ", t.requiredCount)
	}
	if t.requiredCount <= 99 {
		return fmt.Sprintf("%02d", t.requiredCount)
	}
	return "++"
}

var (
	e     = emptyTile{baseTile{kind: emptyKind, sound: "walk"}}
	w     = wallTile{baseTile{kind: wallKind}}
	water = waterTile{baseTile{kind: waterKind, sound: "splash"}}
)

func b(count ...int) *boxTile {
	box := &boxTile{baseTile: baseTile{kind: boxKind, sound: "push"}}
	if len(count) > 0 {
		box.count = count[0]
	}
	return box
}

func newLock(requiredCount int) *lockTile {
	return &lockTile{
		baseTile:      baseTile{kind: lockKind},
		requiredCount: requiredCount,
	}
}

func newDoor() *doorTile {
	return &doorTile{
		baseTile: baseTile{kind: doorKind, sound: "door"},
	}
}

type tileInfo struct {
	style lipgloss.Style
	char  string
}

// Catppuccin Mocha palette. The number is the game, so boxes and
// locks render as bright blocks with the count in near-black; walls
// and floor stay quiet so the eye lands on what can change.
var tiles = map[tileKind]tileInfo{
	emptyKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#313244")).
			Background(lipgloss.Color("#26263a")),
		char: "  ",
	},
	wallKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#45475a")).
			Background(lipgloss.Color("#313244")),
		char: "██",
	},
	doorKind: {
		style: lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(lipgloss.Color("#6c7086")),
		char: "D ",
	},
	waterKind: {
		style: lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#cdd6f4")).
			Background(lipgloss.Color("#1d4ed8")),
		char: "~~",
	},
	boxKind: {
		style: lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(lipgloss.Color("#fab387")),
		char: "B ",
	},
	lockKind: {
		style: lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(lipgloss.Color("#f38ba8")),
		char: "L ",
	},
}

// boxStyle colors a box by its charge: the hotter the number, the
// further along the palette, so a box's value reads at a glance
// before you even parse the digit.
func boxStyle(count int) lipgloss.Style {
	colors := []string{"#fab387", "#f9e2af", "#a6e3a1", "#94e2d5", "#89b4fa", "#cba6f7"}
	if count < 0 {
		count = 0
	}
	if count >= len(colors) {
		count = len(colors) - 1
	}
	return lipgloss.NewStyle().Bold(true).
		Foreground(lipgloss.Color("#11111b")).
		Background(lipgloss.Color(colors[count]))
}

// doorOpenStyle is the goal state: unmissable green.
var doorOpenStyle = lipgloss.NewStyle().Bold(true).
	Foreground(lipgloss.Color("#11111b")).
	Background(lipgloss.Color("#a6e3a1"))

// flashStyle is the one-beat highlight on the tile that just changed.
var flashStyle = lipgloss.NewStyle().Bold(true).
	Foreground(lipgloss.Color("#11111b")).
	Background(lipgloss.Color("#f5e0dc"))

var playerStyle = lipgloss.NewStyle().Bold(true).
	Foreground(lipgloss.Color("#11111b")).
	Background(lipgloss.Color("#cba6f7"))

func (t *boxTile) DisplayChar() string {
	if t.count <= 9 {
		return fmt.Sprintf("%d ", t.count)
	}
	if t.count <= 99 {
		return fmt.Sprintf("%02d", t.count)
	}
	return "++"
}

func (t *boxTile) Count() int {
	return t.count
}
