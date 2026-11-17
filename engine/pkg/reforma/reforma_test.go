package reforma

import "testing"

func TestCalcular(t *testing.T) {
	c := New()

	// R$ 100 com CBS 8.8%, IBS-UF 7.2%, IBS-Mun 0.8%, IS 0%
	r := c.Calcular(100, 8.8, 7.2, 0.8, 0)

	if r.ValorCBS != 8.80 {
		t.Errorf("CBS: want 8.80, got %.2f", r.ValorCBS)
	}
	if r.ValorIBSUF != 7.20 {
		t.Errorf("IBS-UF: want 7.20, got %.2f", r.ValorIBSUF)
	}
	if r.ValorIBSMun != 0.80 {
		t.Errorf("IBS-Mun: want 0.80, got %.2f", r.ValorIBSMun)
	}
	if r.ValorIBS != 8.00 {
		t.Errorf("IBS total: want 8.00, got %.2f", r.ValorIBS)
	}
	if r.ValorIS != 0 {
		t.Errorf("IS: want 0, got %.2f", r.ValorIS)
	}

	// IS aplicado — produto com 1% IS
	r2 := c.Calcular(50, 8.8, 7.2, 0.8, 1)
	if r2.ValorIS != 0.50 {
		t.Errorf("IS: want 0.50, got %.2f", r2.ValorIS)
	}
}
