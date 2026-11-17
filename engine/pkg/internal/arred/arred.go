package arred

import "math"

// Arred é o arredondamento comercial (half away from zero), equivalente a
// TCalculadora.Round(x, 2) no Delphi original. Epsilon de 1e-9 corrige a
// imprecisão IEEE 754 em casos como 1.005 → 1.01.
func Arred(x float64) float64 {
	abs := math.Round(math.Abs(x)*100+1e-9) / 100
	if x < 0 {
		return -abs
	}
	return abs
}
