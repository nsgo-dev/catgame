package island

import (
	"math"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// Each paw target is reach, lift and wrist angle. Body channels are pitch, back arch, head counter-rotation and tail angle.
type jumpPose struct {
	front, hind vec
	bend        m.Vec4
	balance     vec // torso height, sideways tail sweep, paw spread
}

func phase(t, start, end float64) float32 {
	u := float32(min(1, max(0, (t-start)/(end-start))))
	return u * u * (3 - 2*u)
}

// Offset the foreleg and hind leg cycles. The torso follows the ballistic arc without a second vertical translation.
func flightPose(t float64) jumpPose {
	fold := phase(t, 0, .28)
	reach := phase(t, .51, .82)
	push := phase(t, 0, .14)
	gather := phase(t, .23, .64)
	extend := phase(t, .72, 1)
	contact := phase(t, .82, 1)

	front := v(-.12, .57, -.82).Scale(fold).Lerp(v(.59, .035, -.19), reach)
	front = front.Lerp(v(.19, .07, 0), contact)
	hind := v(-.67, -.025, -.54).Scale(push).Lerp(v(.24, .58, -.47), gather)
	hind = hind.Lerp(v(.06, .24, -.21), extend)

	lift := phase(t, 0, .14)
	dive := phase(t, .14, .84)
	pitch := .27*lift - .49*dive + .14*contact
	arch := .105 * gather * (1 - extend)
	head := -.58*pitch - .08*fold*(1-reach)
	tail := .57*phase(t, 0, .42) - .78*phase(t, .42, 1)
	return jumpPose{front, hind, m.Vec4{X: pitch, Y: arch, Z: head, W: tail}, v(0, .29*fold*(1-extend), .055*push)}
}

func (j jumpState) animation() (jumpPose, float64) {
	if j.air && j.flightTicks < 0 {
		// Ease from walking into a reach without playing the push-off.
		t := min(1, -j.velocity/7)
		p := flightPose(.8 + .2*t)
		weight := phase(t, 0, .6)
		p.bend = (m.Vec4{}).Lerp(p.bend, weight)
		p.balance = p.balance.Scale(weight)
		p.front.Z *= weight
		p.hind.Z *= weight
		return p, float64(weight)
	}
	if j.air {
		// Predict contact from the remaining arc so short and full jumps both finish with the paws extended.
		up, down := max(0, j.velocity), min(0, j.velocity)
		apex := j.height + up*up/(2*riseGravity)
		remaining := up/riseGravity + (down+math.Sqrt(down*down+2*fallGravity*apex))/fallGravity
		elapsed := float64(j.flightTicks) / 60
		return flightPose(elapsed / max(.001, elapsed+remaining)), float64(phase(float64(j.flightTicks), 0, 3))
	}
	if j.landing > 0 {
		// The forepaws accept weight first. Settle the hips once and ease back to the walking gait without overshoot.
		t := 1 - float64(j.landing)/landingTicks
		p := flightPose(1)
		plant := phase(t, 0, .28)
		recover := phase(t, .26, 1)
		p.hind = p.hind.Scale(1 - plant)
		p.front = p.front.Scale(1 - phase(t, 0, .15))
		p.bend.X *= 1 - plant
		p.bend.Y = .055 * plant * (1 - recover)
		p.bend.Z *= 1 - plant
		p.bend.W *= 1 - recover
		p.balance.X = -.17 * plant * (1 - recover)
		p.balance.Z *= 1 - recover
		return p, 1 - float64(phase(t, .15, .88))
	}
	return jumpPose{}, 0
}
