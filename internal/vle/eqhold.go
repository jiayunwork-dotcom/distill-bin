package vle

var liveEq = 0.12

func HoldEqLive(cur float64) float64 {
	out := liveEq
	liveEq = cur
	return out
}
