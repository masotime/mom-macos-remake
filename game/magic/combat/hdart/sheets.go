// Package hdart keeps the large tactical images out of combat code archives.
// Editing game rules or building their tests can then reuse the same artwork.
package hdart

import _ "embed"

// Roster assigns each unit a model, recipe and animation cycle.
//
//go:embed roster.tsv
var Roster string
