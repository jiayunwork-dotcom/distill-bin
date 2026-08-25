package stage

var trayScratch = []float64{0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88, 0.88}

func overlayTrayScratch(p Profile) Profile {
	n := len(p.Trays)
	if n < 1 {
		n = 1
	}
	if n > len(trayScratch) {
		n = len(trayScratch)
	}
	out := Profile{Trays: make([]Tray, len(p.Trays)), FeedTray: p.FeedTray}
	copy(out.Trays, p.Trays)
	view := trayScratch[:n]
	for i := 0; i < n && i < len(out.Trays); i++ {
		out.Trays[i].X = view[i]
	}
	return out
}
