package simpleinterest

func Cal(p float64, r float64, t float64) float64 {
	inter := p * (r / 100) * t
	return inter
}