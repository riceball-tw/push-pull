package game

import (
	"sort"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// solveLevel BFS-searches a level and returns an optimal key sequence
// (hjkl moves, HJKL pulls), or "" if unsolvable. It searches a compact
// state extracted from the level grid; TestLevelsSolvableAtPar then
// replays the sequence through the real Update rules, so a solver/game
// rule divergence fails the test. Box counts above the largest lock (or
// starting count) are pruned: charging past every lock in the level can
// never reach an exact match sooner.
func solveLevel(index int) string {
	l := levels[index]
	height := len(l.Grid)
	width := len(l.Grid[0])
	pos := func(x, y int) int { return y*width + x }

	walls := map[int]bool{}
	lockVal := map[int]int{}
	var lockPos, waterPos []int
	door := -1
	type box struct{ pos, count int }
	var startBoxes []box
	maxCount := 0
	for y, row := range l.Grid {
		for x, tile := range row {
			switch tile.Kind() {
			case wallKind:
				walls[pos(x, y)] = true
			case doorKind:
				door = pos(x, y)
			case lockKind:
				lockPos = append(lockPos, pos(x, y))
				lockVal[pos(x, y)] = tile.Count()
			case waterKind:
				waterPos = append(waterPos, pos(x, y))
			case boxKind:
				startBoxes = append(startBoxes, box{pos(x, y), tile.Count()})
			}
			if tile.Count() > maxCount {
				maxCount = tile.Count()
			}
		}
	}
	lockIdx := map[int]int{}
	for i, p := range lockPos {
		lockIdx[p] = i
	}
	waterIdx := map[int]int{}
	for i, p := range waterPos {
		waterIdx[p] = i
	}

	type state struct {
		player int
		boxes  string // sorted pos,count byte pairs
		locks  uint32 // remaining-lock bitmask
		water  uint32 // remaining-water bitmask
	}
	encode := func(boxes []box) string {
		sort.Slice(boxes, func(i, j int) bool { return boxes[i].pos < boxes[j].pos })
		var sb strings.Builder
		for _, b := range boxes {
			sb.WriteByte(byte(b.pos))
			sb.WriteByte(byte(b.count))
		}
		return sb.String()
	}
	decode := func(s string) []box {
		var boxes []box
		for i := 0; i < len(s); i += 2 {
			boxes = append(boxes, box{int(s[i]), int(s[i+1])})
		}
		return boxes
	}

	init := state{pos(l.StartX, l.StartY), encode(startBoxes), (1 << len(lockPos)) - 1, (1 << len(waterPos)) - 1}
	type node struct {
		st   state
		path string
	}
	seen := map[state]bool{init: true}
	queue := []node{{init, ""}}
	dirs := []struct {
		key    byte
		dx, dy int
	}{{'h', -1, 0}, {'l', 1, 0}, {'k', 0, -1}, {'j', 0, 1}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		boxes := decode(cur.st.boxes)
		boxAt := map[int]int{}
		for i, b := range boxes {
			boxAt[b.pos] = i
		}
		px, py := cur.st.player%width, cur.st.player/width
		for _, d := range dirs {
			for _, pull := range []bool{false, true} {
				nx, ny := px+d.dx, py+d.dy
				if nx < 0 || ny < 0 || nx >= width || ny >= height {
					continue
				}
				np := pos(nx, ny)
				if walls[np] {
					continue
				}
				if li, ok := lockIdx[np]; ok && cur.st.locks>>li&1 == 1 {
					continue
				}
				if wi, ok := waterIdx[np]; ok && cur.st.water>>wi&1 == 1 {
					continue
				}
				if np == door && cur.st.locks != 0 {
					continue
				}
				nb := append([]box{}, boxes...)
				nl, nw := cur.st.locks, cur.st.water
				if bi, isBox := boxAt[np]; isBox {
					if pull {
						continue
					}
					bx, by := nx+d.dx, ny+d.dy
					if bx < 0 || by < 0 || bx >= width || by >= height {
						continue
					}
					bp := pos(bx, by)
					if walls[bp] || bp == door {
						continue
					}
					c := boxes[bi].count
					if ti, isBox2 := boxAt[bp]; isBox2 {
						nb[ti].count += c + 1
						nb = append(nb[:bi], nb[bi+1:]...)
					} else if li, isLock := lockIdx[bp]; isLock && nl>>li&1 == 1 {
						if c != lockVal[bp] {
							continue
						}
						nl &^= 1 << li
						nb = append(nb[:bi], nb[bi+1:]...)
					} else if wi, isWater := waterIdx[bp]; isWater && nw>>wi&1 == 1 {
						nw &^= 1 << wi
						nb = append(nb[:bi], nb[bi+1:]...)
					} else {
						nb[bi] = box{bp, c + 1}
					}
				} else if pull {
					bx, by := px-d.dx, py-d.dy
					if bx >= 0 && by >= 0 && bx < width && by < height {
						if bi, isBox := boxAt[pos(bx, by)]; isBox {
							c := boxes[bi].count - 1
							if c < 0 {
								c = 0
							}
							nb[bi] = box{cur.st.player, c}
						}
					}
				}
				over := false
				for _, b := range nb {
					if b.count > maxCount {
						over = true
					}
				}
				if over {
					continue
				}
				key := d.key
				if pull {
					key = key - 'a' + 'A'
				}
				path := cur.path + string(key)
				if np == door && nl == 0 {
					return path
				}
				st := state{np, encode(nb), nl, nw}
				if !seen[st] {
					seen[st] = true
					queue = append(queue, node{st, path})
				}
			}
		}
	}
	return ""
}

func TestLevelsSolvableAtPar(t *testing.T) {
	if len(levels) != 10 {
		t.Fatalf("expected 10 levels, got %d", len(levels))
	}
	for i, l := range levels {
		if l.Description == "" || l.Description == "x" {
			t.Errorf("level %d %q has no hint", i+1, l.Title)
		}
		solution := solveLevel(i)
		if len(solution) != l.Par {
			t.Errorf("level %d %q: optimal is %d moves (%s), par says %d", i+1, l.Title, len(solution), solution, l.Par)
			continue
		}
		// Replay through the real game rules.
		m := model{}
		m.loadLevel(i, l)
		for _, key := range solution {
			updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
			m = updated.(model)
		}
		if m.levelIndex == i && !m.victory {
			t.Errorf("level %d %q: replaying %s did not finish the level", i+1, l.Title, solution)
		}
		if m.totalMoves != l.Par {
			t.Errorf("level %d %q: replay used %d moves, par %d", i+1, l.Title, m.totalMoves, l.Par)
		}
	}
}

func TestControlsArrowsAndWASD(t *testing.T) {
	for key, want := range map[string][2]int{
		"right": {1, 0}, "d": {1, 0}, "l": {1, 0},
		"left": {-1, 0}, "a": {-1, 0}, "h": {-1, 0},
		"down": {0, 1}, "s": {0, 1}, "j": {0, 1},
		"up": {0, -1}, "w": {0, -1}, "k": {0, -1},
	} {
		dx, dy, pull, ok := directionFor(key)
		if !ok || pull || dx != want[0] || dy != want[1] {
			t.Errorf("directionFor(%q) = %d,%d,pull=%v,ok=%v", key, dx, dy, pull, ok)
		}
	}
	for _, key := range []string{"H", "A", "shift+left", "shift+up"} {
		if _, _, pull, ok := directionFor(key); !ok || !pull {
			t.Errorf("directionFor(%q) should be a pull", key)
		}
	}
}

func TestRestartRestoresLevel(t *testing.T) {
	m := newGameModel()
	m.audioOnce = nil
	// Push the box once, then restart: box and moves must reset.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	m = updated.(model)
	if m.moves != 0 || len(m.history) != 0 {
		t.Errorf("restart should reset moves/history, got moves=%d history=%d", m.moves, len(m.history))
	}
	if got := m.grid[1][2].Count(); m.grid[1][2].Kind() != boxKind || got != 0 {
		t.Errorf("restart should restore the box at count 0, got kind=%v count=%d", m.grid[1][2].Kind(), got)
	}
	// The shared level definition must not have been mutated either.
	if got := levels[0].Grid[1][2].Count(); got != 0 {
		t.Errorf("level definition mutated: box count %d", got)
	}
}
