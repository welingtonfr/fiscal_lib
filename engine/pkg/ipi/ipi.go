package ipi

import (
	"fiscallibs/engine/pkg/internal/arred"
	"fiscallibs/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	// CSTs de saída tributados: 50 (tributado), 99 (outros).
	// Demais CSTs (isenção, NT, suspensão, etc.) retornam zero.
	Calcular(cst string, bc, aliq float64) models.ResultadoIPI
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) Calcular(cst string, bc, aliq float64) models.ResultadoIPI {
	switch cst {
	case "50", "99":
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoIPI{CST: cst, ValorBC: bc, Aliq: aliq, ValorIPI: v}
	default:
		return models.ResultadoIPI{CST: cst}
	}
}
