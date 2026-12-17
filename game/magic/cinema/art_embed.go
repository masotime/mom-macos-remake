//go:build !macbundle && embedcinema

package cinema

import "embed"

// Used by go list for the release manifest. A small tool that only
// needs the performers can also opt in to a self-contained build.
// The complete game plus the other HD art exceeds the linker limit.
//
//go:embed *.reel
var files embed.FS
