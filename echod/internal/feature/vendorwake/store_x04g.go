//go:build x04g && !dot && !panel

package vendorwake

// StoreDir is the X04G's writable state directory. The old Android /data/misc is fscrypt-protected
// and is not available without its key. It is a variable so tests can override it.
var StoreDir = "/data/techo5-linux/state"

const isPanel = false
