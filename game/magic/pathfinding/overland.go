package pathfinding

import (
	"image"
	"math/bits"
	"slices"
)

// FindOverlandPath returns a route including both endpoints. The price
// depends only on the square entered, in multiples of half a move or Infinity. Set
// local for a rival's initial search near the line of march.
func FindOverlandPath(start, end image.Point, width, height int, local bool, price func(x, y int) float64) (Path, bool) {
	world := image.Rect(0, 0, width, height)
	if !start.In(world) || !end.In(world) {
		return nil, false
	}
	if start == end {
		return Path{start}, true
	}
	if price(end.X, end.Y) == Infinity {
		return nil, false
	}
	dx := max(start.X, end.X) - min(start.X, end.X)
	dy := max(start.Y, end.Y) - min(start.Y, end.Y)
	if dy <= 1 && min(dx, width-dx) <= 1 {
		return Path{start, end}, true
	}
	if width != worldColumns || height != worldRows {
		return generalRoute(start, end, width, height, price)
	}
	if local {
		if path := sweepRoute(start, end, price, firstWindow(start, end)); path != nil {
			return path, true
		}
	}
	path := sweepRoute(start, end, price, searchWindow{0, 0, worldColumns - 1, worldRows - 1})
	return path, path != nil
}

// Existing HD routing for custom dimensions and enchanted-road ties.
// The latter can otherwise walk almost an entire circuit for free.
func generalRoute(a, b image.Point, width, height int, price func(int, int) float64) (Path, bool) {
	wrap := func(x int) int { return (x + width) % width }
	neighbors := func(x, y int) []image.Point { return NeighborsWrapX(x, y, height, wrap) }
	cost := func(_, _, x, y int) float64 { return price(x, y) }
	return FindPath(a, b, 10000, cost, neighbors, PointEqual)
}

// DOS campaigns use a fixed grid. Other sizes use the general search.
const worldColumns, worldRows = 60, 40
const worldTiles = worldColumns * worldRows

type searchWindow struct{ left, top, right, bottom int }

// Rival movement tries a narrow region before searching the world.
// The bounds are inclusive. A reversed interval crosses the map seam.
func firstWindow(a, b image.Point) searchWindow {
	x1, x2 := min(a.X, b.X), max(a.X, b.X)
	y1, y2 := min(a.Y, b.Y), max(a.Y, b.Y)
	dx, dy := (x2-x1)/4, (y2-y1)/4
	if x2-x1 > worldColumns/2 {
		x1, x2, dx = x2, x1, 5
	}
	return searchWindow{(x1 + worldColumns - dx) % worldColumns, max(0, y1-dy), (x2 + dx) % worldColumns, min(worldRows-1, y2+dy)}
}

func (b searchWindow) contains(x, y int) bool {
	if y < b.top || y > b.bottom {
		return false
	}
	// Equal limits leave all columns open in both 1.31 reconstructions.
	if b.left >= b.right {
		return x <= b.right || x >= b.left
	}
	return x >= b.left && x <= b.right
}

// Equal prices keep the first predecessor found in reading order.
// Keep an invalid polar neighbor pointed at the square itself.
var gridNeighbors = func() (prior [worldTiles][8]uint16) {
	for i := range prior {
		x, y := i%worldColumns, i/worldColumns
		j := 0
		for h := y - 1; h <= y+1; h++ {
			for k := x - 1; k <= x+1; k++ {
				if h == y && k == x {
					continue
				}
				next := h*worldColumns + (k+worldColumns)%worldColumns
				if h < 0 || h >= worldRows {
					next = i
				}
				prior[i][j] = uint16(next)
				j++
			}
		}
	}
	return
}()

const (
	unreachable = 1 << 30
	unpriced    = -1
	closed      = -2
)

type routeCell struct {
	distance int32
	price    int16
	previous uint16
}

type costGrid [worldTiles]routeCell

func (grid *costGrid) improve(id int, area searchWindow, price func(int, int) float64) bool {
	cell := &grid[id]
	x, y := id%worldColumns, id/worldColumns
	if cell.price == unpriced {
		cell.price = closed
		if !area.contains(x, y) {
			return false
		}
		v := price(x, y)
		if v == Infinity {
			return false
		}
		cell.price = int16(2 * v)
	}
	if cell.price == closed {
		return false
	}
	d, from := int32(unreachable), 0
	for _, n := range gridNeighbors[id] {
		if grid[n].distance < d {
			d = grid[n].distance
			from = int(n)
		}
	}
	d += int32(cell.price)
	if d >= cell.distance {
		return false
	}
	cell.previous = uint16(from)
	cell.distance = d
	return true
}

// The original sweeps from the start row south, then north, both
// west to east. Visit only squares whose neighbors have improved.
// One bit per column lets a row skip unchanged squares without
// changing when an improvement can affect the rest of that row.
func sweepRoute(a, b image.Point, price func(x, y int) float64, area searchWindow) Path {
	start, end := a.Y*worldColumns+a.X, b.Y*worldColumns+b.X
	var grid costGrid
	for i := range grid {
		grid[i] = routeCell{distance: unreachable, price: unpriced}
	}
	grid[start] = routeCell{price: closed}
	var todo [worldRows + 2]uint64 // padding discards marks beyond the poles
	queue := func(x, y int) {
		left, right := (x+worldColumns-1)%worldColumns, (x+1)%worldColumns
		next := uint64(1)<<left | uint64(1)<<right
		todo[y+1] |= next
		next |= 1 << x
		todo[y] |= next
		todo[y+2] |= next
	}
	queue(a.X, a.Y)
	for {
		changed := false
		for _, dir := range [2]int{1, -1} {
			for y := a.Y; y >= area.top && y <= area.bottom; y += dir {
				for pending := todo[y+1]; pending != 0; {
					x := bits.TrailingZeros64(pending)
					todo[y+1] &^= 1 << x
					pending &^= 1 << x
					id := y*worldColumns + x
					if !grid.improve(id, area, price) {
						continue
					}
					queue(x, y)
					changed = true
					// Only columns to the east can still move in this sweep.
					pending = todo[y+1] & (^uint64(0) << (x + 1))
				}
			}
		}
		if !changed {
			break
		}
	}
	if grid[end].distance == unreachable {
		return nil
	}
	var path Path
	for i := end; i != start; i = int(grid[i].previous) {
		if grid[i].price == 0 {
			shorter, _ := generalRoute(a, b, worldColumns, worldRows, func(x, y int) float64 {
				if !area.contains(x, y) {
					return Infinity
				}
				return price(x, y)
			})
			return shorter
		}
		path = append(path, image.Pt(i%worldColumns, i/worldColumns))
	}
	path = append(path, a)
	slices.Reverse(path)
	return path
}
