//go:build !dot && !spot && !panel

package update

// releases is where the Echo Show 5's releases are published. The X04G selects its fork's channel in
// x04g.go; every other board keeps the upstream releases.
var releases = "https://github.com/HuskerMinion/techo5/releases"
