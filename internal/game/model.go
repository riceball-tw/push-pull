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
	termWidth      int
	termHeight     int
	// flash is the one-beat highlight on the tile that just changed,
	// with a short label ("+1 = 2", "MERGE = 3", "UNLOCKED").
	flashX, flashY int
	flashTTL       int
	flashLabel     string
}

type tickMsg struct{}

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
	m.flashTTL = 0
	m.flashLabel = ""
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

// place centers content in the terminal when its size is known
// (the web build reports it; a plain terminal does too). Without a
// size, or when content does not fit, it renders as-is.
func (m model) place(content string) string {
	if m.termWidth <= 0 || m.termHeight <= 0 {
		return content
	}
	// Always return a full-height frame: changing frame height between
	// renders makes the standard renderer scroll and clip the title.
	if lipgloss.Width(content) > m.termWidth {
		content = lipgloss.NewStyle().MaxWidth(m.termWidth).Render(content)
	}
	if lipgloss.Height(content) > m.termHeight {
		return content
	}
	return lipgloss.Place(m.termWidth, m.termHeight,
		lipgloss.Center, lipgloss.Center, content)
}

// wrapText word-wraps s to width columns (descriptions can be wider
// than a ~54-column web terminal).
func wrapText(s string, width int) string {
	if width <= 0 || len(s) <= width {
		return s
	}
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
		} else if line == "" {
			line = word
		} else {
			line += " " + word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(lipgloss.Color("#cba6f7")).
			Padding(0, 1)
	descStyle       = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("#a6adc8"))
	dimStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#6c7086"))
	statStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd6f4"))
	flashLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#f9e2af"))
)

func (m model) View() string {
	if m.victory {
		var s strings.Builder
		s.WriteString(titleStyle.Render("✦ Victory ✦") + "\n\n")
		s.WriteString(statStyle.Render(fmt.Sprintf("You finished all %d levels in %d moves (par %d).", len(levels), m.totalMoves, totalPar())) + "\n")
		if m.totalMoves <= totalPar() {
			s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a6e3a1")).Render("At or under par. Clean pushing.") + "\n")
		}
		s.WriteString("\n" + dimStyle.Render("r restart · q quit"))
		return m.place(s.String())
	}

	var s strings.Builder
	title := m.title
	if m.levelIndex >= 0 && m.level.Title != "" {
		title = fmt.Sprintf("Level %d/%d — %s", m.levelIndex+1, len(levels), m.title)
	}
	s.WriteString(titleStyle.Render(title) + "\n")
	if m.termWidth == 0 || m.termWidth >= 46 {
		s.WriteString(descStyle.Render(wrapText(m.description, m.termWidth)) + "\n")
	}
	s.WriteString("\n")

	height := len(m.grid)
	if height == 0 {
		return "Empty world"
	}
	width := len(m.grid[0])

	for y := 0; y < height; y++ {
		line := ""
		for x := 0; x < width; x++ {
			if x == m.x && y == m.y {
				line += playerStyle.Render("@ ")
				continue
			}
			tile := m.grid[y][x]
			info := tiles[tile.Kind()]
			char := info.char
			style := info.style
			switch t := tile.(type) {
			case *boxTile:
				char = t.DisplayChar()
				style = boxStyle(t.count)
			case *lockTile:
				char = t.DisplayChar()
			default:
				if tile.Kind() == doorKind && m.locksRemaining == 0 {
					style = doorOpenStyle
				}
				if tile.Kind() == emptyKind && (x+y)%2 == 1 {
					// Checkerboard floor so movement reads against it.
					style = style.Background(lipgloss.Color("#2c2c42"))
				}
			}
			if m.flashTTL > 0 && x == m.flashX && y == m.flashY {
				style = flashStyle
			}
			line += style.Render(char)
		}
		s.WriteString(line + "\n")
	}

	// The message row is always reserved so the layout never jumps.
	s.WriteString("\n")
	if m.message != "" {
		s.WriteString(statStyle.Render(m.message))
	}
	s.WriteString("\n" + statStyle.Render(fmt.Sprintf("Moves: %d / Par: %d · Locks left: %d", m.moves, m.par, m.locksRemaining)))
	if m.flashTTL > 0 && m.flashLabel != "" {
		s.WriteString("   " + flashLabelStyle.Render(m.flashLabel))
	}
	if m.termWidth > 0 && m.termWidth < 46 {
		s.WriteString("\n" + dimStyle.Render("arrows/WASD move · Shift pull"))
		s.WriteString("\n" + dimStyle.Render("u undo · r restart · q quit"))
	} else {
		s.WriteString("\n" + dimStyle.Render("Move: arrows / WASD / hjkl · Shift+move: pull"))
		s.WriteString("\n" + dimStyle.Render("u undo · r restart · q quit"))
	}
	return m.place(s.String())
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
	case tea.WindowSizeMsg:
		m.termWidth, m.termHeight = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		if m.flashTTL > 0 {
			m.flashTTL--
			if m.flashTTL > 0 {
				return m, tickCmd()
			}
			m.flashLabel = ""
		}
		return m, nil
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
				m.flashTTL = 0
				m.flashLabel = ""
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
									res = MoveResult{CanMove: true, Sound: "pull",
										Event: "pull", X: currentState.x, Y: currentState.y, Count: box.count}
								}
							}
						}
					}

					if res.Event != "" {
						cmd = m.feedback(res)
					} else if res.Sound != "" {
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

func tickCmd() tea.Cmd {
	return tea.Tick(90*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

// feedback flashes the changed tile, labels what happened, and plays
// the sound pitched by the box's new count.
func (m *model) feedback(res MoveResult) tea.Cmd {
	m.flashX, m.flashY = res.X, res.Y
	m.flashTTL = 3
	switch res.Event {
	case "push":
		m.flashLabel = fmt.Sprintf("+1 = %d", res.Count)
	case "pull":
		m.flashLabel = fmt.Sprintf("-1 = %d", res.Count)
	case "merge":
		m.flashLabel = fmt.Sprintf("MERGE = %d", res.Count)
		m.flashTTL = 5
	case "unlock":
		m.flashLabel = "UNLOCKED"
		m.flashTTL = 5
	case "splash":
		m.flashLabel = "SPLASH"
	default:
		m.flashLabel = ""
		m.flashTTL = 0
	}
	sound := res.Sound
	if sound == "push" || sound == "pull" || sound == "merge" {
		sound = fmt.Sprintf("%s:%d", sound, res.Count)
	}
	return tea.Batch(playSound(sound), tickCmd())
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
