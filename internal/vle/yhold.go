package vle

var liveY = 0.12

func HoldYLive(cur float64) float64 {
	out := liveY
	liveY = cur
	return out
}
