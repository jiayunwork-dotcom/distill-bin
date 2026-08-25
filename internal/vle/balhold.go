package vle

var liveBal = BalanceResult{
	Distillate: 12.4,
	Bottoms:    3.7,
	Residual:   0.42,
	Closed:     false,
}

func HoldBalanceLive(cur BalanceResult) BalanceResult {
	out := liveBal
	liveBal = cur
	return out
}
