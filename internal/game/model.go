package game

import (
	"fmt"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

type model struct {
	x, y           int
	grid           [][]Tile
	sound          string
	moves          int
	totalMoves     int
	history        []state
	title          string
	description    string
	par            int
	levelIndex     int // -1 for a custom level outside the arc
	level          Level
	locksRemaining int
	message        string
	victory        bool
	audioOnce      *sync.Once
}

type state struct {
	x, y           int
	grid           [][]Tile
	title          string
	description    string
	locksRemaining int
	message        string
}

func cloneGrid(grid [][]Tile) [][]Tile {
	newGrid := make([][]Tile, len(grid))
	for y := range grid {
		newGrid[y] = make([]Tile, len(grid[y]))
		for x := range grid[y] {
			newGrid[y][x] = grid[y][x].Clone()
		}
	}
	return newGrid
}

func (m model) snapshot() state {
	return state{
		x:              m.x,
		y:              m.y,
		grid:           cloneGrid(m.grid),
		title:          m.title,
		description:    m.description,
		locksRemaining: m.locksRemaining,
		message:        m.message,
	}
}

// loadLevel (re)starts a level from its definition, so restart and replay
// never inherit boxes mutated by an earlier attempt.
func (m *model) loadLevel(index int, l Level) {
	m.levelIndex = index
	m.level = l
	m.grid = cloneGrid(l.Grid)
	m.x = l.StartX
	m.y = l.StartY
	m.title = l.Title
	m.description = l.Description
	m.par = l.Par
	m.locksRemaining = l.Locks
	m.history = nil
	m.moves = 0
	m.message = ""
	m.victory = false
}

// advance moves through an open exit door to the next level, or to victory.
func (m *model) advance() {
	if m.levelIndex >= 0 && m.levelIndex+1 < len(levels) {
		m.loadLevel(m.levelIndex+1, levels[m.levelIndex+1])
	} else if m.levelIndex >= 0 {
		m.victory = true
		m.history = nil
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) View() string {
	if m.victory {
		var s strings.Builder
		s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D54F2")).Padding(0, 1).Render("Victory") + "\n\n")
		s.WriteString(fmt.Sprintf("You finished all %d levels in %d moves (par %d).\n", len(levels), m.totalMoves, totalPar()))
		if m.totalMoves <= totalPar() {
			s.WriteString("At or under par. Clean pushing.\n")
		}
		s.WriteString("\nr restart · q quit")
		return s.String()
	}

	var s strings.Builder
	title := m.title
	if m.levelIndex >= 0 && m.level.Title != "" {
		title = fmt.Sprintf("Level %d/%d — %s", m.levelIndex+1, len(levels), m.title)
	}
	s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D54F2")).Padding(0, 1).Render(title) + "\n")
	s.WriteString(lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("#EEE")).Render(m.description) + "\n\n")

	height := len(m.grid)
	if height == 0 {
		return "Empty world"
	}
	width := len(m.grid[0])

	for y := 0; y < height; y++ {
		line := ""
		for x := 0; x < width; x++ {
			if x == m.x && y == m.y {
				line += playerStyle.Render("我")
			} else {
				tile := m.grid[y][x]
				info := tiles[tile.Kind()]
				char := info.char
				style := info.style
				if bt, ok := tile.(*boxTile); ok {
					char = bt.DisplayChar()
				} else if lt, ok := tile.(*lockTile); ok {
					char = lt.DisplayChar()
				} else if tile.Kind() == doorKind && m.locksRemaining == 0 {
					// Open door glows so the goal state is obvious.
					style = lipgloss.NewStyle().Foreground(lipgloss.Color("#0f023e")).Background(lipgloss.Color("#a6e3a1"))
				}
				line += style.Render(char)
			}
		}
		s.WriteString(line + "\n")
	}

	if m.message != "" {
		s.WriteString("\n" + m.message)
	}
	s.WriteString(fmt.Sprintf("\nMoves: %d / Par: %d · Locks left: %d", m.moves, m.par, m.locksRemaining))
	s.WriteString("\nMove: arrows / WASD / hjkl · Shift+move: pull · u undo · r restart · q quit")
	return s.String()
}

// directionFor maps a key to a move. Shift (uppercase or shift+arrow) pulls.
func directionFor(key string) (dx, dy int, pull, ok bool) {
	switch key {
	case "h", "a", "left":
		return -1, 0, false, true
	case "l", "d", "right":
		return 1, 0, false, true
	case "k", "w", "up":
		return 0, -1, false, true
	case "j", "s", "down":
		return 0, 1, false, true
	case "H", "A", "shift+left":
		return -1, 0, true, true
	case "L", "D", "shift+right":
		return 1, 0, true, true
	case "K", "W", "shift+up":
		return 0, -1, true, true
	case "J", "S", "shift+down":
		return 0, 1, true, true
	}
	return 0, 0, false, false
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	height := len(m.grid)
	if height == 0 {
		return m, nil
	}
	width := len(m.grid[0])

	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Initialize audio on first key press to satisfy browser's user gesture requirement.
		// Doing it here instead of NewProgram avoids blocking the initial render in WASM.
		if m.audioOnce != nil {
			m.audioOnce.Do(func() {
				sr := beep.SampleRate(44100)
				_ = speaker.Init(sr, sr.N(time.Second/10))
			})
		}
		m.sound = ""
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "r":
			if m.victory {
				m.totalMoves = 0
				m.loadLevel(0, levels[0])
			} else {
				m.loadLevel(m.levelIndex, m.level)
			}
			return m, nil
		case "u":
			if len(m.history) > 0 {
				prev := m.history[len(m.history)-1]
				m.history = m.history[:len(m.history)-1]
				m.x = prev.x
				m.y = prev.y
				m.grid = prev.grid
				m.title = prev.title
				m.description = prev.description
				m.locksRemaining = prev.locksRemaining
				m.message = prev.message
				m.moves--
				m.totalMoves--
			}
			return m, nil
		}
		if m.victory {
			return m, nil
		}

		dx, dy, pull, ok := directionFor(msg.String())
		if ok {
			nx, ny := m.x+dx, m.y+dy
			if nx >= 0 && nx < width && ny >= 0 && ny < height {
				currentState := m.snapshot()
				targetTile := m.grid[ny][nx]
				res := targetTile.MoveInto(&m, nx, ny, dx, dy, pull)
				if res.CanMove {
					m.totalMoves++
					if targetTile.Kind() != doorKind {
						m.moves++
						m.history = append(m.history, currentState)
					}

					if pull && targetTile.Kind() != doorKind {
						// Pull logic: if we moved, check if there was a box behind us
						bx, by := currentState.x-dx, currentState.y-dy
						if bx >= 0 && bx < width && by >= 0 && by < height {
							behindTile := m.grid[by][bx]
							if behindTile.Kind() == boxKind {
								if box, ok := behindTile.(*boxTile); ok {
									// Move box to player's previous position
									m.grid[currentState.y][currentState.x] = box
									m.grid[by][bx] = e
									box.count--
									if box.count < 0 {
										box.count = 0
									}
								}
							}
						}
					}

					if res.Sound != "" {
						cmd = playSound(res.Sound)
					}
				}
			}
		}
	case soundMsg:
		m.sound = string(msg)
		return m, nil
	}

	return m, cmd
}

func NewModel(l Level) model {
	m := model{audioOnce: &sync.Once{}}
	m.loadLevel(-1, l)
	return m
}

func newGameModel() model {
	m := model{audioOnce: &sync.Once{}}
	m.loadLevel(0, levels[0])
	return m
}

// Run starts the Bubble Tea program using the initial level configuration.
func Run(opts ...tea.ProgramOption) error {
	p, err := NewProgram(opts...)
	if err != nil {
		return err
	}

	_, err = p.Run()
	return err
}

// NewProgram constructs a Bubble Tea program configured with the game's
// initial state.
func NewProgram(opts ...tea.ProgramOption) (*tea.Program, error) {
	return tea.NewProgram(newGameModel(), opts...), nil
}
