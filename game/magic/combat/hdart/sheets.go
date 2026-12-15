// Package hdart keeps the large tactical images out of combat code archives.
// Editing game rules or building their tests can then reuse the same artwork.
package hdart

import "embed"

// Formations holds one sheet per pose. Rows are N, NE, E, SE and S, SW, W, NW.
// Regenerate with macos/art/figure/bake.py. Blender is a build-time tool.
//
//go:embed *-??.png
var Formations embed.FS

// Fields match the Blender projection in macos/art/figure/meadow.py.
// The ground has no baked-in grid, roads, buildings or units.
//
//go:embed *.jpg *-props.png ramparts.png
var Fields embed.FS

// Roster assigns each unit a model, recipe and animation cycle.
//
//go:embed roster.tsv
var Roster string
