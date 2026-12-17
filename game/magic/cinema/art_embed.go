//go:build !macbundle

package cinema

import "embed"

//go:embed *.reel
var files embed.FS
