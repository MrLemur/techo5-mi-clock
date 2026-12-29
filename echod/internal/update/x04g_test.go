//go:build x04g && !dot && !spot && !panel

package update

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

func TestX04GUpdateChannelAndRootfs(t *testing.T) {
	if AutomaticInstallAllowed() {
		t.Fatal("X04G automatic installation is enabled before hardware validation")
	}
	if !layout.X04G() {
		t.Fatal("the x04g build did not select the Mi Smart Clock")
	}
	oldArch := arch
	t.Cleanup(func() { arch = oldArch })
	arch = "arm"
	if got := rootfsArch(); got != "arm-x04g" {
		t.Fatalf("x04g rootfs key is %q, want arm-x04g", got)
	}
	if got := Stable.URL(); got != x04gReleases+"/latest/download/manifest.json" {
		t.Fatalf("stable channel is %q, want the fork's latest manifest", got)
	}
	if got := Dev.URL(); got != x04gReleases+"/download/dev/manifest.json" {
		t.Fatalf("dev channel is %q, want the fork's dev manifest", got)
	}
	if got := ReleasesPage(); got != x04gReleases+"/latest" {
		t.Fatalf("release page is %q, want the fork's latest releases", got)
	}
	m := Manifest{Rootfs: map[string]Binary{"arm": {}, "arm-x04g": {}}}
	if !m.serves(true) {
		t.Fatal("the X04G does not serve its arm-x04g root filesystem")
	}
	m = Manifest{Rootfs: map[string]Binary{"arm": {}}}
	if m.serves(true) {
		t.Fatal("the X04G serves another board's plain arm root filesystem")
	}
}
