//go:build !panel

package speaker

import (
	"math"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

// mute is the attenuation the curves use for step 0.
const mute = -90

// miClockSpeakerCurve is the Mi Smart Clock's speaker curve: volumeCurves' speaker curve 3 dB lower. Its
// speaker stops getting louder near -6 dBFS (measured on a unit with a 1 kHz tone and its own microphone:
// the output grew 4.2 dB for a 6 dB step from -12 to -6, then not at all from -3 to 0, with distortion
// at 1.0% at -12, 6.5% at -6 and 19% at 0). Volume's top step plays full-scale audio at -9 dB, where the
// distortion stays under about 2%, and the steps below keep the shape of the curve above.
var miClockSpeakerCurve = [VolumeSteps + 1]float64{
	-90, -48, -46.5, -45, -43.5, -42, -40.5, -39, -37.5, -36,
	-34.5, -33, -31.5, -30, -28.5, -27, -25.8, -24.6, -23.4, -22.2,
	-21, -19.8, -18.6, -17.4, -16.2, -15, -13.8, -12.6, -11.4, -10.2, -9,
}

// gainForStep converts a volume step to a linear gain using the output's curve.
func gainForStep(out Output, step int) float32 {
	curve, ok := volumeCurves[out]
	if !ok {
		curve = volumeCurves[OutputSpeaker]
		out = OutputSpeaker
	}
	if layout.Board == "x04g" && out == OutputSpeaker {
		curve = miClockSpeakerCurve
	}
	step = max(0, min(step, VolumeSteps))

	db := curve[step]
	if db <= mute {
		return 0
	}
	return float32(math.Pow(10, db/20))
}
