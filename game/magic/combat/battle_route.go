package combat

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
)

// Campaign maps are rotated for the HD camera. Scan in battlefield order,
// with a one-cell closed border so a neighbor can never wrap to another row.
const battleStride = 21 + 2

func battleRoute(start image.Point, entry func(int, int) int, goal func(image.Point) bool) (pathfinding.Path, bool) {
	type square struct {
		cost, distance, previous int
	}
	var board [battleStride * (22 + 2)]square
	var open [21 * 22]int
	count, origin := 0, 0
	position := func(i int) image.Point { return boardPoint(i%battleStride-1, i/battleStride-1) }
	for row := range 22 {
		for column := range 21 {
			i := (row+1)*battleStride + column + 1
			p := position(i)
			if p == start {
				origin = i
				// Store distance plus one. Zero always means unreached.
				board[i].distance = 1
			} else if cost := entry(p.X, p.Y); cost > 0 {
				board[i].cost = cost
				open[count] = i
				count++
			}
		}
	}
	if origin == 0 {
		return nil, false
	}
	if goal(start) {
		return pathfinding.Path{start}, true
	}

	// Equal-cost routes keep the first predecessor. Test the four diagonals
	// first and charge the extra half move. A lower cost must propagate even
	// when the previous square stays the same.
	const w = battleStride
	offsets := [...]int{1 - w, w - 1, w + 1, -w - 1, -w, w, -1, 1}
	for changed := true; changed; {
		changed = false
		for _, i := range open[:count] {
			cell := &board[i]
			for k, offset := range offsets {
				j := i + offset
				d := board[j].distance
				if d == 0 {
					continue
				}
				d += cell.cost
				if k < 4 {
					d++
				}
				if cell.distance == 0 || d < cell.distance {
					cell.distance, cell.previous = d, j
					changed = true
				}
			}
		}
	}

	// A siege order can have several valid striking positions.
	best := 0
	for _, i := range open[:count] {
		if d := board[i].distance; d > 0 && (best == 0 || d < board[best].distance) && goal(position(i)) {
			best = i
		}
	}
	if best == 0 {
		return nil, false
	}
	var path pathfinding.Path
	for i := best; i != 0; i = board[i].previous {
		path = append(path, position(i))
	}
	slices.Reverse(path)
	return path, true
}
