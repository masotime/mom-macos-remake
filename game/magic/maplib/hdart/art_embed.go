//go:build !macbundle

package hdart

import "embed"

//go:embed resources.png boroughs.png arbours.png stockades.png
//go:embed sites.png marshes.png crossings.png nether.png rift.png
//go:embed meadow.png ocean.png downland.png moorland.png arcanus_hills.png myrror_hills.png
//go:embed arcanus_foothills.png myrror_foothills.png
//go:embed myrror_ground.png arcanus_ground.png
//go:embed arcanus_passes.png arcanus_vents.png myrror_passes.png myrror_vents.png
//go:embed arcanus_peaks.png myrror_peaks.png
//go:embed arcanus_bogs.png myrror_bogs.png arcanus_groves.png myrror_groves.png
var plates embed.FS
