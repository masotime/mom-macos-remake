// pixelcheck ranks captures for visual review. It looks for small, adjacent
// flat blocks of contrasting colors in both axes, at one or multiple scales.
// A low score cannot rule out a jagged edge, a resampled sprite or a bad crop.
package main

import (
	"encoding/binary"
	"encoding/csv"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/kazzmir/master-of-magic/macos/internal/shot"
)

type hit struct {
	name        string
	score, x, y int
}

func distinct(a, b uint32) bool {
	if a == b {
		return false
	}
	for range 3 {
		d := int(a&255) - int(b&255)
		if d > 12 || d < -12 {
			return true
		}
		a >>= 8
		b >>= 8
	}
	return false
}

// Sample all possible phases. A corner is the first pixel of a tile
// with a contrasting edge above and to its left, followed by a flat interior.
// Skip long lines and panel outlines by measuring density in local windows.
func inspect(im *image.RGBA) hit { return multi(im, []int{7})[0] }

// Evaluate a window of twelve block widths at each requested scale. Share
// the expensive search for high contrast corners across scales.
func multi(im *image.RGBA, sizes []int) []hit {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	type grid struct {
		size, stride, nx int
		density          []int
	}
	var grids []grid
	for _, size := range sizes {
		stride := 6 * size
		nx, ny := w/stride+2, h/stride+2
		grids = append(grids, grid{size, stride, nx, make([]int, nx*ny)})
	}
	scores := make([]hit, len(sizes))
	pix := im.Pix
	for y := 1; y < h; y++ {
		offset := y*im.Stride + 4
		for x := 1; x < w; x++ {
			i := offset
			offset += 4
			c := binary.LittleEndian.Uint32(pix[i:])
			left := binary.LittleEndian.Uint32(pix[i-4:])
			above := binary.LittleEndian.Uint32(pix[i-im.Stride:])
			if c == left || c == above || !distinct(c, left) || !distinct(c, above) {
				continue
			}
		scales:
			for idx, g := range grids {
				if x+g.size > w || y+g.size > h {
					continue
				}
				dx, dy := (g.size-1)*4, (g.size-1)*im.Stride
				if c != binary.LittleEndian.Uint32(pix[i+dx:]) || c != binary.LittleEndian.Uint32(pix[i+dy:]) {
					continue
				}
				// Both outside edges of a true block are straight.
				if left != binary.LittleEndian.Uint32(pix[i+dy-4:]) || above != binary.LittleEndian.Uint32(pix[i-im.Stride+dx:]) {
					continue
				}
				for j := range g.size {
					k := i + j*im.Stride
					for l := range g.size {
						if binary.LittleEndian.Uint32(pix[k+4*l:]) != c {
							continue scales
						}
					}
				}
				pos := (y/g.stride)*g.nx + x/g.stride
				for _, n := range [4]int{pos, pos + 1, pos + g.nx, pos + g.nx + 1} {
					g.density[n]++
					if g.density[n] > scores[idx].score {
						scores[idx] = hit{score: g.density[n], x: (n % g.nx) * g.stride, y: (n / g.nx) * g.stride}
					}
				}
			}
		}
	}
	return scores
}

func examine(name, dir string, sizes []int) []hit {
	var path string
	if dir != "" {
		path = filepath.Join(dir, name+".png")
	} else {
		run, shot, ok := strings.Cut(name, "/")
		if !ok {
			panic(name)
		}
		path = filepath.Join(".build/campaign", run, "captures", shot+".png")
	}
	jxl := strings.TrimSuffix(path, ".png") + ".jxl"
	if _, err := os.Stat(jxl); err == nil {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			panic("ambiguous capture: " + path)
		}
		path = jxl
	} else if !os.IsNotExist(err) {
		panic(err)
	}
	src, err := shot.Decode(path)
	if err != nil {
		panic(err)
	}
	im, ok := src.(*image.RGBA)
	if !ok {
		im = image.NewRGBA(src.Bounds())
		draw.Draw(im, im.Bounds(), src, image.Point{}, draw.Src)
	}
	result := multi(im, sizes)
	for i := range result {
		result[i].name = name
	}
	return result
}

func main() {
	before := flag.Bool("before", false, "check the original comparisons instead of the rechecks")
	jobs := flag.Int("jobs", 4, "concurrent image decoders")
	dir := flag.String("dir", "", "scan PNG and JPEG XL captures in this directory")
	all := flag.Bool("multi", false, "also look for blocks at 3x, 5x and 10x")
	flag.Parse()
	sizes := []int{7}
	if *all {
		sizes = append(sizes, 3, 5, 10)
	}
	labels := map[string][]string{}
	for _, name := range flag.Args() {
		labels[name] = nil
	}
	if len(labels) == 0 && *dir != "" {
		files, err := os.ReadDir(*dir)
		if err != nil {
			panic(err)
		}
		for _, entry := range files {
			ext := filepath.Ext(entry.Name())
			if !entry.IsDir() && (ext == ".png" || ext == ".jxl") {
				labels[strings.TrimSuffix(entry.Name(), ext)] = nil
			}
		}
		if len(labels) == 0 {
			panic("no PNG or JPEG XL frames")
		}
	}
	if len(labels) == 0 {
		f, err := os.Open("macos/playtest/surfaces.tsv")
		if err != nil {
			panic(err)
		}
		defer f.Close()
		rd := csv.NewReader(f)
		rd.Comma = '\t'
		rows, err := rd.ReadAll()
		if err != nil {
			panic(err)
		}
		for _, row := range rows[1:] {
			name := row[3]
			if *before {
				name = row[2]
			} else if name == "" {
				name = row[4]
			}
			if name != "" {
				labels[name] = append(labels[name], row[0])
			}
		}
	}
	queue := make(chan string, len(labels))
	out := make(chan []hit, len(labels))
	var wg sync.WaitGroup
	for range max(1, *jobs) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for name := range queue {
				out <- examine(name, *dir, sizes)
			}
		}()
	}
	for name := range labels {
		queue <- name
	}
	close(queue)
	wg.Wait()
	close(out)
	results := make([][]hit, 0, len(labels))
	for r := range out {
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i][0].score != results[j][0].score {
			return results[i][0].score > results[j][0].score
		}
		return results[i][0].name < results[j][0].name
	})
	fmt.Print("corners\tx\ty\tcapture\tids")
	for _, size := range sizes[1:] {
		fmt.Printf("\tcorners%d\tx%d\ty%d", size, size, size)
	}
	fmt.Println()
	for _, row := range results {
		r := row[0]
		fmt.Printf("%d\t%d\t%d\t%s\t%s", r.score, r.x, r.y, r.name, strings.Join(labels[r.name], ","))
		for _, r := range row[1:] {
			fmt.Printf("\t%d\t%d\t%d", r.score, r.x, r.y)
		}
		fmt.Println()
	}
}
