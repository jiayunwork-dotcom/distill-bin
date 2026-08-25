package vle

var liveX = 0.88

func HoldXLive(cur float64) float64 {
	out := liveX
	liveX = cur
	return out
}
