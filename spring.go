package vlenyui

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// bouncy is the spring the tooltip enters on: a little overshoot, settled in
// settle.
func bouncy(settle time.Duration) ui.Animation {
	return spring(0.7, 0.003, settle)
}

// spring turns a damped spring's settle time and damping ratio into the
// stiffness and damping MyGo animates with.
func spring(zeta, threshold float64, settle time.Duration) ui.Animation {
	omega := unitSettle(zeta, threshold) / settle.Seconds()
	return ui.Animation{Spring: ui.SpringOptions{
		Stiffness: omega * omega,
		Damping:   2 * zeta * omega,
		Mass:      1,
	}}
}

// unitSettle is the time a unit spring takes to come within threshold of its
// resting value, in seconds.
func unitSettle(zeta, threshold float64) float64 {
	const step, horizon = 0.0005, 60.0
	last := 0.0
	for t := 0.0; t < horizon; t += step {
		if math.Abs(stepResponse(zeta, t)-1) > threshold {
			last = t
		}
	}
	return last
}

func stepResponse(zeta, t float64) float64 {
	if zeta >= 1 {
		return 1 - math.Exp(-t)*(1+t)
	}
	wd := math.Sqrt(1 - zeta*zeta)
	return 1 - math.Exp(-zeta*t)*(math.Cos(wd*t)+zeta/wd*math.Sin(wd*t))
}
