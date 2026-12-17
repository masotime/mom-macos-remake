//go:build !macbundle

package hdart

import "embed"

//go:embed *.webp
var files embed.FS
