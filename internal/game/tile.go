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
	return MoveResult{CanMove: true, Sound: t.sound}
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
			return MoveResult{CanMove: true, Sound: t.sound}
		} else if behindBoxTile.Kind() == boxKind {
			// Merge the box
			t.count++
			if targetBox, ok := behindBoxTile.(*boxTile); ok {
				targetBox.count += t.count
				m.grid[ny][nx] = e
				m.x, m.y = nx, ny
				return MoveResult{CanMove: true, Sound: t.sound}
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
					return MoveResult{CanMove: true, Sound: "unlock"}
				}
				m.message = fmt.Sprintf("Lock needs %d, box is %d.", targetLock.requiredCount, t.count)
			}
		} else if behindBoxTile.Kind() == waterKind {
			// Sacrifice the box to fill the water.
			m.grid[nny][nnx] = e
			m.grid[ny][nx] = e
			m.x, m.y = nx, ny
			m.message = "The box fills the water."
			return MoveResult{CanMove: true, Sound: "splash"}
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
		fullWidthNums := []string{"０", "１", "２", "３", "４", "５", "６", "７", "８", "９"}
		return fullWidthNums[t.requiredCount]
	}
	if t.requiredCount <= 99 {
		return fmt.Sprintf("%02d", t.requiredCount)
	}
	return "鎖"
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

var tiles = map[tileKind]tileInfo{
	emptyKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#fff")).
			Background(lipgloss.Color("#222")),
		char: "　",
	},
	wallKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4e4e4e")).
			Background(lipgloss.Color("#3a3a3a")),
		char: "牆",
	},
	doorKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#dcd4cc")).
			Background(lipgloss.Color("#553311")),
		char: "門",
	},
	waterKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#fff")).
			Background(lipgloss.Color("#0077be")),
		char: "水",
	},
	boxKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0f023e")).
			Background(lipgloss.Color("#B87333")),
		char: "箱",
	},
	lockKind: {
		style: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#fff")).
			Background(lipgloss.Color("#0f023e")),
		char: "鎖",
	},
}

func (t *boxTile) DisplayChar() string {
	if t.count <= 9 {
		fullWidthNums := []string{"０", "１", "２", "３", "４", "５", "６", "７", "８", "９"}
		return fullWidthNums[t.count]
	}
	if t.count <= 99 {
		return fmt.Sprintf("%02d", t.count)
	}
	return "＋"
}

func (t *boxTile) Count() int {
	return t.count
}

var playerStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#7D54F2"))
