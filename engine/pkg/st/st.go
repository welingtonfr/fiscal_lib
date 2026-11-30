package st

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── tipos públicos ────────────────────────────────────────────────────────────

// EntradaST reúne os parâmetros de cálculo do ICMS-ST.
// Todas as alíquotas e margens vêm configuradas pelo sistema chamador.
type EntradaST struct {
	BC              float64 // base de cálculo do ICMS próprio
	AliqICMS        float64 // alíquota ICMS interestadual
	AliqMVA         float64 // margem de valor agregado (%)
	AliqST          float64 // alíquota interna da UF destino
	ValICMSProprio  float64 // ICMS próprio já calculado (abatido no ST)
	PercReducaoBCST float64 // redução de BC-ST, se houver (0 se nenhuma)
}

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	// Calcular — ICMS-ST a recolher (CST 10, 70 / CSOSN 201, 202, 203).
	Calcular(e EntradaST) models.ResultadoST
	// CalcularRetido — CST 60 / CSOSN 500: ST já retido anteriormente.
	CalcularRetido() models.ResultadoST
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

// Calcular — BC-ST = (BC + MVA%) × (1 - redução%), depois abate ICMS próprio.
func (c *Calc) Calcular(e EntradaST) models.ResultadoST {
	// BC-ST: agrega MVA sobre a BC própria, depois aplica redução se houver
	bcST := arred.Arred(e.BC * (1 + e.AliqMVA/100))
	if e.PercReducaoBCST > 0 {
		bcST = arred.Arred(bcST * (1 - e.PercReducaoBCST/100))
	}
	// ICMS-ST = (BC-ST × AliqST) − ICMS próprio
	icmsST := arred.Arred(bcST*e.AliqST/100 - e.ValICMSProprio)
	if icmsST < 0 {
		icmsST = 0
	}
	return models.ResultadoST{
		ValorBCST:        bcST,
		AliqST:           e.AliqST,
		ValorICMSST:      icmsST,
		ValorICMSProprio: e.ValICMSProprio,
	}
}

func (c *Calc) CalcularRetido() models.ResultadoST { return models.ResultadoST{} }
