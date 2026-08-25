package shortcut

var liveNMin = 18.6

func HoldNMinLive(cur float64) float64 {
	out := liveNMin
	liveNMin = cur
	return out
}
