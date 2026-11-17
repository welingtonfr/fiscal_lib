// Package fiscal expõe o motor fiscal como singleton pronto para uso.
// O chamador não precisa montar manualmente todos os sub-calculators.
package fiscal

import (
	"fiscallibs/engine/pkg/calculator"
	difalcalc  "fiscallibs/engine/pkg/difal"
	icmspkg    "fiscallibs/engine/pkg/icms"
	ipipkg     "fiscallibs/engine/pkg/ipi"
	"fiscallibs/engine/pkg/models"
	piscofins  "fiscallibs/engine/pkg/pis_cofins"
	reformapkg "fiscallibs/engine/pkg/reforma"
	simplespkg "fiscallibs/engine/pkg/simples"
	stpkg      "fiscallibs/engine/pkg/st"
)

var calc = calculator.New(
	icmspkg.New(),
	stpkg.New(),
	piscofins.New(),
	ipipkg.New(),
	difalcalc.New(),
	simplespkg.New(),
	reformapkg.New(),
)

// CalcularItem calcula todos os impostos de um item.
func CalcularItem(item models.ItemCalculo) models.ItemResultado {
	return calc.CalcularItem(item)
}

// CalcularNota calcula todos os itens e totaliza a nota.
func CalcularNota(nota models.NotaCalculo) models.NotaResultado {
	return calc.CalcularNota(nota)
}
