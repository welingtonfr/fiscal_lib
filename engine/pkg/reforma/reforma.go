package reforma

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

// Calculator calcula IBS, CBS e IS da Reforma Tributária (LC 214/2025).
// Todas as alíquotas (em percentual) são fornecidas pelo sistema chamador.
// shortcut: IS ad rem e tributação monofásica não cobertas; implementar por NCM se necessário.
type Calculator interface {
	// aliqIBSUF: IBS de competência da UF (NT 2025.002 pIBSUF)
	// aliqIBSMun: IBS de competência do Município (NT 2025.002 pIBSMun)
	// aliqIS: Imposto Seletivo ad valorem (0 quando não aplicável ao item)
	Calcular(bc, aliqCBS, aliqIBSUF, aliqIBSMun, aliqIS float64) models.ResultadoReforma
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) Calcular(bc, aliqCBS, aliqIBSUF, aliqIBSMun, aliqIS float64) models.ResultadoReforma {
	ibsUF := arred.Arred(bc * aliqIBSUF / 100)
	ibsMun := arred.Arred(bc * aliqIBSMun / 100)
	return models.ResultadoReforma{
		ValorBC:     bc,
		AliqCBS:     aliqCBS,
		ValorCBS:    arred.Arred(bc * aliqCBS / 100),
		AliqIBSUF:   aliqIBSUF,
		ValorIBSUF:  ibsUF,
		AliqIBSMun:  aliqIBSMun,
		ValorIBSMun: ibsMun,
		ValorIBS:    ibsUF + ibsMun,
		AliqIS:      aliqIS,
		ValorIS:     arred.Arred(bc * aliqIS / 100),
	}
}
