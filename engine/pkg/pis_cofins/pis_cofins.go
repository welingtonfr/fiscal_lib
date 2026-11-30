package piscofins

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	// CSTs válidos de saída: 01-09, 49, 99.
	CalcularPIS(cst string, bc, aliq float64) models.ResultadoPIS
	CalcularCOFINS(cst string, bc, aliq float64) models.ResultadoCOFINS
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) CalcularPIS(cst string, bc, aliq float64) models.ResultadoPIS {
	switch cst {
	case "01", "02", "03", "49", "99": // tributável (cumulativo, dif., ST, outras)
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoPIS{CST: cst, ValorBC: bc, Aliq: aliq, ValorPIS: v}
	default: // 04-09 (alíq zero / isento / NT / suspensão), 05 (ST retido)
		return models.ResultadoPIS{CST: cst}
	}
}

func (c *Calc) CalcularCOFINS(cst string, bc, aliq float64) models.ResultadoCOFINS {
	switch cst {
	case "01", "02", "03", "49", "99":
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoCOFINS{CST: cst, ValorBC: bc, Aliq: aliq, ValorCOFINS: v}
	default:
		return models.ResultadoCOFINS{CST: cst}
	}
}
