//go:build !dot && !spot && !panel

package update

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// x04gReleases is the fork's release channel. The publishable X04G root filesystem is keyed apart
// from the Shows' plain "arm" root filesystem; the unit-specific installation image is not published.
const x04gReleases = "https://github.com/MrLemur/techo5-mi-clock/releases"

func init() {
	if layout.X04G() {
		boardRootfs = "x04g"
		releases = x04gReleases
	}
}
