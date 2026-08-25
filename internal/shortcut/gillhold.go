package shortcut

var liveGill = 48.6

func HoldGillLive(cur float64) float64 {
	out := liveGill
	liveGill = cur
	return out
}
