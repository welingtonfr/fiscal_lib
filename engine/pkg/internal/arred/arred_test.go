package arred

import "testing"

func TestArred(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{1.005, 1.01},   // armadilha clássica: IEEE 754 → 1.00499…, epsilon corrige
		{1.004, 1.00},   // arredonda para baixo
		{1.006, 1.01},   // arredonda para cima
		{-1.005, -1.01}, // negativo: half away from zero
		{-1.004, -1.00},
		{1.555, 1.56},
		{0, 0},
		{100, 100},
		{0.001, 0},   // abaixo do segundo decimal → zero
		{0.005, 0.01},
	}
	for _, tc := range cases {
		got := Arred(tc.in)
		if got != tc.want {
			t.Errorf("Arred(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
