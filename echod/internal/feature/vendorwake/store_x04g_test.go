//go:build x04g && !dot && !panel

package vendorwake

import "testing"

func TestStoreDirX04G(t *testing.T) {
	if StoreDir != "/data/techo5-linux/state" {
		t.Fatalf("StoreDir = %q, want /data/techo5-linux/state", StoreDir)
	}
	if isPanel {
		t.Fatal("isPanel = true on x04g build, want false")
	}
}
