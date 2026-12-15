//go:build !macbundle

package skin

import "embed"

//go:embed *.png
var files embed.FS
