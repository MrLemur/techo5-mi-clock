package update

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// AutomaticInstallAllowed keeps X04G updates manual until their release and slot behaviour is
// validated on hardware. Manual checks and installs still use the channels below.
func AutomaticInstallAllowed() bool { return !layout.X04G() }
