//go:build !macbundle

package hdart

import "embed"

//go:embed resources.png boroughs.png arbours.png stockades.png
//go:embed relief.png sites.png highlands.png marshes.png crossings.png faewood.png nether.png rift.png
//go:embed meadow.png ocean.png downland.png moorland.png
var plates embed.FS
