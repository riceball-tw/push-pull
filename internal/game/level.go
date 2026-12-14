package game

import "fmt"

// Level is one puzzle. Grid is built from Rows by parseLevel so levels stay
// readable and reviewable as plain text:
//
//	# wall        . empty       P player start   D exit door
//	B box (0)     a/b/c box starting at 1/2/3
//	1-9 lock      ~ water (a pushed box fills it and is spent)
//
// The exit door opens only when every lock in the level has been unlocked.
// Par is the solver-verified optimal move count (see levels_test.go).
type Level struct {
	Title       string
	Description string
	Par         int
	Grid        [][]Tile
	StartX      int
	StartY      int
	Locks       int
}

func parseLevel(title, description string, par int, rows ...string) Level {
	l := Level{Title: title, Description: description, Par: par}
	for y, row := range rows {
		if y > 0 && len(row) != len(rows[0]) {
			panic(fmt.Sprintf("level %q: ragged row %d", title, y))
		}
		var gridRow []Tile
		for x, ch := range row {
			switch {
			case ch == '#':
				gridRow = append(gridRow, w)
			case ch == '.':
				gridRow = append(gridRow, e)
			case ch == 'P':
				gridRow = append(gridRow, e)
				l.StartX, l.StartY = x, y
			case ch == 'D':
				gridRow = append(gridRow, newDoor())
			case ch == 'B':
				gridRow = append(gridRow, b())
			case ch >= 'a' && ch <= 'c':
				gridRow = append(gridRow, b(int(ch-'a')+1))
			case ch >= '1' && ch <= '9':
				gridRow = append(gridRow, newLock(int(ch-'0')))
				l.Locks++
			case ch == '~':
				gridRow = append(gridRow, water)
			default:
				panic(fmt.Sprintf("level %q: unknown tile %q", title, ch))
			}
		}
		l.Grid = append(l.Grid, gridRow)
	}
	return l
}

// levels is the demo arc: one idea per level, small numbers, no farming
// corridors. Every par below is the optimal solution length, verified by
// the solver test that plays the real game rules.
var levels = []Level{
	parseLevel("Push", "Push a box: +1. Match the lock number.", 5,
		"########",
		"#PB.1.D#",
		"########",
	),
	parseLevel("Runway", "Shift+move pulls. Empty boxes are light: pull them freely.", 10,
		"#########",
		"#P...B2D#",
		"#########",
	),
	parseLevel("Drain", "Too much charge. Pulling a charged box: -1.", 9,
		"######",
		"#....#",
		"#P.b.#",
		"#...1#",
		"#...D#",
		"######",
	),
	parseLevel("Merge", "Boxes merge into one. Collision sparks +1.", 8,
		"#########",
		"#......D#",
		"#.P.B.B3#",
		"#.......#",
		"#########",
	),
	parseLevel("Assign", "Two locks. Which box goes where?", 15,
		"########",
		"#....3.#",
		"#Pb..aD#",
		"#....1.#",
		"########",
	),
	parseLevel("Allocation", "Three boxes, two locks. Spend wisely.", 15,
		"##########",
		"#.......D#",
		"#.P.B.B.1#",
		"#....B..3#",
		"#........#",
		"##########",
	),
	parseLevel("Circle", "The long way around is the charge.", 12,
		"######",
		"#P..##",
		"#.2..#",
		"#.B..#",
		"##..D#",
		"######",
	),
	parseLevel("Gate", "Some locks are also doors.", 12,
		"############",
		"#....#...2D#",
		"#P.B.1.B...#",
		"#....#.....#",
		"############",
	),
	parseLevel("River", "A box can fill water. It won't come back.", 17,
		"##########",
		"#P.B..~..#",
		"#..B..~3.#",
		"#.....~.D#",
		"##########",
	),
	parseLevel("Finale", "Everything you know.", 17,
		"##########",
		"#P...#..D#",
		"#.B.B..4.#",
		"#....B..3#",
		"#........#",
		"##########",
	),
}

func totalPar() int {
	total := 0
	for _, l := range levels {
		total += l.Par
	}
	return total
}
