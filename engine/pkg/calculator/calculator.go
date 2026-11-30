package calculator

import (
	difalcalc  "github.com/welingtonfr/fiscal_lib/engine/pkg/difal"
	ipipkg     "github.com/welingtonfr/fiscal_lib/engine/pkg/ipi"
	icmspkg    "github.com/welingtonfr/fiscal_lib/engine/pkg/icms"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
	piscofins  "github.com/welingtonfr/fiscal_lib/engine/pkg/pis_cofins"
	reformapkg "github.com/welingtonfr/fiscal_lib/engine/pkg/reforma"
	simplespkg "github.com/welingtonfr/fiscal_lib/engine/pkg/simples"
	stpkg      "github.com/welingtonfr/fiscal_lib/engine/pkg/st"
)

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	CalcularItem(item models.ItemCalculo) models.ItemResultado
	CalcularNota(nota models.NotaCalculo) models.NotaResultado
}

// ── orquestrador ─────────────────────────────────────────────────────────────

type Calc struct {
	icms    icmspkg.Calculator
	st      stpkg.Calculator
	pc      piscofins.Calculator
	ipi     ipipkg.Calculator
	difal   difalcalc.Calculator
	simples simplespkg.Calculator
	reforma reformapkg.Calculator
}

func New(
	icms icmspkg.Calculator,
	st stpkg.Calculator,
	pc piscofins.Calculator,
	ipi ipipkg.Calculator,
	difal difalcalc.Calculator,
	simples simplespkg.Calculator,
	reforma reformapkg.Calculator,
) *Calc {
	return &Calc{icms: icms, st: st, pc: pc, ipi: ipi, difal: difal, simples: simples, reforma: reforma}
}

func (c *Calc) CalcularItem(item models.ItemCalculo) models.ItemResultado {
	res := models.ItemResultado{Item: item}

	// ICMS / Simples Nacional
	if item.Regime == "simples_nacional" {
		res.ICMS = c.simples.Calcular(item.CST, item.ValorBC, item.AliqCreditoSN)
	} else {
		res.ICMS = c.icms.Calcular(item.CST, item.ValorBC, item.AliqICMS, item.PercReducaoBC, 0)
	}

	// ICMS-ST
	if item.TemST {
		res.ST = c.st.Calcular(stpkg.EntradaST{
			BC:              item.ValorBC,
			AliqICMS:        item.AliqICMS,
			AliqMVA:         item.AliqMVA,
			AliqST:          item.AliqST,
			ValICMSProprio:  res.ICMS.ValorICMS,
			PercReducaoBCST: item.PercReducaoBCST,
		})
	}

	// PIS / COFINS
	res.PIS = c.pc.CalcularPIS(item.CSTPis, item.ValorBC, item.AliqPIS)
	res.COFINS = c.pc.CalcularCOFINS(item.CSTCofins, item.ValorBC, item.AliqCOFINS)

	// IPI
	if item.TemIPI {
		res.IPI = c.ipi.Calcular(item.CSTIPI, item.ValorBC, item.AliqIPI)
	}

	// DIFAL (interestadual → consumidor final)
	if item.UFDestino != "" {
		r := c.difal.CalcularConsumidorFinal(item.UFDestino, "", item.ValorBC, item.AliqInterestadual, item.AliqIntDestino)
		// shortcut: conversão difalcalc.Resultado → models.ResultadoDIFAL; remover quando difal.go migrar
		res.DIFAL = models.ResultadoDIFAL{Difal: r.Difal, BaseDifal: r.BaseDifal}
	}

	// Reforma Tributária (IBS / CBS / IS)
	res.Reforma = c.reforma.Calcular(item.ValorBC, item.AliqCBS, item.AliqIBSUF, item.AliqIBSMun, item.AliqIS)

	return res
}

func (c *Calc) CalcularNota(nota models.NotaCalculo) models.NotaResultado {
	res := models.NotaResultado{Itens: make([]models.ItemResultado, 0, len(nota.Itens))}
	var t models.Totais
	for _, item := range nota.Itens {
		ir := c.CalcularItem(item)
		res.Itens = append(res.Itens, ir)
		t.TotalProdutos += item.ValorTotal
		t.TotalDesconto += item.ValorDesconto
		t.TotalBC += item.ValorBC
		t.TotalICMS += ir.ICMS.ValorICMS
		t.TotalCredito += ir.ICMS.ValorCredito
		t.TotalBCST += ir.ST.ValorBCST
		t.TotalICMSST += ir.ST.ValorICMSST
		t.TotalPIS += ir.PIS.ValorPIS
		t.TotalCOFINS += ir.COFINS.ValorCOFINS
		t.TotalIPI += ir.IPI.ValorIPI
		t.TotalDIFAL += ir.DIFAL.Difal
		t.TotalCBS += ir.Reforma.ValorCBS
		t.TotalIBS += ir.Reforma.ValorIBS
	}
	t.TotalNota = t.TotalProdutos - t.TotalDesconto + t.TotalICMSST + t.TotalIPI
	res.Totais = t
	return res
}
