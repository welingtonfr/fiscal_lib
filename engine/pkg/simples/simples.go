package simples

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	// Calcular — roteia pelo CSOSN; preenche ValorCredito para 101/201.
	// Simples Nacional não destaca ICMS na NF-e (ValorICMS sempre zero).
	Calcular(csosn string, bc, aliqCred float64) models.ResultadoICMS
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) Calcular(csosn string, bc, aliqCred float64) models.ResultadoICMS {
	switch csosn {
	case "101", "201": // com crédito de ICMS permitido
		cred := arred.Arred(bc * aliqCred / 100)
		return models.ResultadoICMS{ValorBC: bc, AliqICMS: aliqCred, ValorCredito: cred}

	case "102", "103", "300", "400": // sem destaque, sem crédito
		return models.ResultadoICMS{}

	case "202", "203": // com ST, sem crédito
		return models.ResultadoICMS{}

	case "500": // ICMS cobrado anteriormente por ST
		return models.ResultadoICMS{}

	default: // 900 (outros) — sem destaque; chamador deve tratar caso especial
		return models.ResultadoICMS{}
	}
}
