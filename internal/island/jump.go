package island

import "math"

const (
	riseGravity  = 29.
	fallGravity  = 40.
	landingTicks = 14
)

// Vertical quantities are in scene units and seconds. Horizontal movement uses map units per 60 Hz tick.
type jumpState struct {
	height, velocity       float64
	air, held              bool
	buffer, grace, landing int
	flightTicks            int
	drift                  point
}

func (j *jumpState) launch() bool {
	j.landing = max(0, j.landing-1)
	if j.buffer == 0 {
		return false
	}
	j.buffer--
	if j.air && j.grace == 0 {
		return false
	}
	j.air = true
	j.flightTicks = 0
	j.velocity = 9.5
	j.buffer, j.grace, j.landing = 0, 0, 0
	return true
}

func (j *jumpState) steer(wish point, takeoff bool) point {
	if !j.air || takeoff {
		j.drift = wish
		return wish
	}
	// Keep momentum on release, while allowing correction before landing.
	dx, dy := wish.X-j.drift.X, wish.Y-j.drift.Y
	limit := .23
	if wish == (point{}) {
		limit = .13
	}
	if n := math.Hypot(dx, dy); n > limit {
		j.drift = j.drift.offset(dx*limit/n, dy*limit/n)
	} else {
		j.drift = wish
	}
	return j.drift
}

func (j *jumpState) integrate(floorDelta, support float64) {
	if !j.air {
		if j.height <= support {
			j.height = support
			return
		}
		// A short grace period lets a late press work when leaving a fence or rock.
		j.air = true
		j.grace = 6
		j.flightTicks = -1
	}
	if j.flightTicks >= 0 {
		j.flightTicks++
	}
	j.grace = max(0, j.grace-1)
	const dt = 1.0 / 60
	gravity := riseGravity
	if j.velocity < 0 {
		gravity = fallGravity
	}
	if !j.held && j.velocity > 5.7 {
		j.velocity = 5.7
	}
	j.height += j.velocity*dt - .5*gravity*dt*dt - floorDelta
	j.velocity -= gravity * dt
	if j.height <= support {
		j.height, j.velocity, j.air = support, 0, false
		j.landing = landingTicks
		j.flightTicks = 0
		j.grace = 0
	}
}
