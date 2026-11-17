package difal

import (
	"math"
	"strings"
)

// ── tipos públicos ────────────────────────────────────────────────────────────

// Resultado agrupa DIFAL e base calculada (BaseDifal == bc quando base única).
type Resultado struct {
	Difal     float64
	BaseDifal float64
}

// Calculator calcula DIFAL em operações interestaduais (EC 87/2015).
type Calculator interface {
	// Calcular — DIFAL contribuinte (nota de entrada / compra).
	Calcular(uf string, bc, aliqInter, aliqInterna float64) float64
	// CalcularConsumidorFinal — DIFAL consumidor final (nota de saída).
	// Nota: no Delphi original todas as UFs usam base única (dupla está comentada).
	CalcularConsumidorFinal(uf, contribuinte string, bc, aliqInter, aliqInterna float64) Resultado
	// NaoContribuinte — cálculo fixo que assume 18% de alíquota interna.
	NaoContribuinte(bc, aliqInter, aliqInterna float64) float64
	// NaoContribuinteDestino — cota-parte da UF destino na partilha.
	NaoContribuinteDestino(bc, icmsUFDest, aliqInter, percPartilha float64) float64
	// NaoContribuinteSaida — ICMS de saída para a UF destino.
	NaoContribuinteSaida(bc, icmsUFDest float64) float64
}

// ── Calc ──────────────────────────────────────────────────────────────────────

// Calc implementa Calculator. Sem estado; use New() ou &Calc{}.
type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) Calcular(uf string, bc, aliqInter, aliqInterna float64) float64 {
	fn, ok := calcMap[strings.ToUpper(uf)]
	if !ok {
		return 0
	}
	return fn(bc, aliqInter, aliqInterna)
}

func (c *Calc) CalcularConsumidorFinal(_ string, _ string, bc, aliqInter, aliqInterna float64) Resultado {
	difal := arred(bc * ((aliqInterna - aliqInter) / 100))
	return Resultado{Difal: difal, BaseDifal: bc}
}

func (c *Calc) NaoContribuinte(bc, aliqInter, aliqInterna float64) float64 {
	if bc <= 0 || aliqInter <= 0 || aliqInterna <= 0 {
		return 0
	}
	icmsOrigem := bc * (aliqInter / 100)
	// shortcut: 0.82 assume alíquota interna de 18%; rever se UF destino divergir
	total := (bc - icmsOrigem) / 0.82
	return arred(total*(aliqInterna/100) - icmsOrigem)
}

func (c *Calc) NaoContribuinteDestino(bc, icmsUFDest, aliqInter, percPartilha float64) float64 {
	if bc <= 0 || icmsUFDest <= 0 {
		return 0
	}
	icmsDest := bc * (icmsUFDest / 100)
	icmsInterOrigem := bc * (aliqInter / 100)
	return arred((icmsDest - icmsInterOrigem) * (percPartilha / 100))
}

func (c *Calc) NaoContribuinteSaida(bc, icmsUFDest float64) float64 {
	if bc <= 0 || icmsUFDest <= 0 {
		return 0
	}
	return arred(bc * icmsUFDest / 100)
}

// ── funções exportadas usadas pelo pacote st ──────────────────────────────────

// BaseDuplaST1 calcula DIFAL-ST com base dupla tipo 1.
func BaseDuplaST1(bc, aliqInter, aliqInterna float64) float64 {
	base := arred(bc / ((100 - aliqInter) / 100))
	icmsOrigem := arred(base * (aliqInter / 100))
	icmsDifal := arred((base - icmsOrigem) / ((100 - aliqInterna) / 100))
	icmsDifal = arred(icmsDifal * (aliqInterna / 100))
	return arred(icmsDifal - icmsOrigem)
}

// BaseDuplaSTRS calcula DIFAL-ST para o RS (gross-up interestadual, diferencial direto).
func BaseDuplaSTRS(bc, aliqInter, aliqInterna float64) float64 {
	base := arred(bc / ((100 - aliqInter) / 100))
	return arred(base * ((aliqInterna - aliqInter) / 100))
}

// ── arredondamento ────────────────────────────────────────────────────────────

// arred é o arredondamento comercial (half away from zero),
// equivalente a TCalculadora.Round(x, 2) no Delphi original.
func arred(x float64) float64 {
	abs := math.Round(math.Abs(x)*100+1e-9) / 100
	if x < 0 {
		return -abs
	}
	return abs
}

// ── funções de base (private) ─────────────────────────────────────────────────

type baseFn func(bc, inter, interna float64) float64

// baseUnica1 — gross-up interestadual, aplica diferencial de alíquotas.
// UFs: AM CE DF MA MS MT RN
func baseUnica1(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	return arred(base * ((interna - inter) / 100))
}

// baseUnicaAC — ICMS intra menos ICMS inter sobre a mesma base.
func baseUnicaAC(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	icmsIntra := arred(base * (interna / 100))
	icmsInter := arred(base * (inter / 100))
	return arred(icmsIntra - icmsInter)
}

// baseUnicaAP — gross-up pela alíquota INTERNA (peculiaridade do AP).
func baseUnicaAP(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - interna) / 100))
	icmsIntra := arred(base * (interna / 100))
	icmsInter := arred(base * (inter / 100))
	return arred(icmsIntra - icmsInter)
}

// baseDupla1 — dois gross-ups; ICMS destino menos ICMS origem.
// UFs: BA ES MG PA PI PR RJ RO RR RS SP TO
func baseDupla1(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	icmsOrigem := arred(base * (inter / 100))
	base2 := arred((base - icmsOrigem) / ((100 - interna) / 100))
	icmsDifal := arred(base2 * (interna / 100))
	return arred(icmsDifal - icmsOrigem)
}

// baseDupla2 — gross-up interestadual + gross-up interno, aplica diferencial.
// UFs: AL GO SC
func baseDupla2(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	difAliq := (interna - inter) / 100
	icmsDifal := arred(base / ((100 - interna) / 100))
	return arred(icmsDifal * difAliq)
}

// baseDupla3 — igual a dupla2 mas desconta ICMS origem antes do segundo gross-up.
// UFs: PB PE
func baseDupla3(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	icmsOrigem := arred(base * (inter / 100))
	difAliq := (interna - inter) / 100
	icmsDifal := arred((base - icmsOrigem) / ((100 - interna) / 100))
	return arred(icmsDifal * difAliq)
}

// baseDuplaSE — gross-up interestadual + gross-up pelo diferencial (SE).
func baseDuplaSE(bc, inter, interna float64) float64 {
	base := arred(bc / ((100 - inter) / 100))
	difAliq := (interna - inter) / 100
	icmsDifal := arred(base / (1 - difAliq))
	return arred(icmsDifal * difAliq)
}

// ── mapa UF → função de base ──────────────────────────────────────────────────

var calcMap = map[string]baseFn{
	// base única
	"AC": baseUnicaAC,
	"AM": baseUnica1,
	"AP": baseUnicaAP,
	"CE": baseUnica1,
	"DF": baseUnica1,
	"MA": baseUnica1,
	"MS": baseUnica1,
	"MT": baseUnica1,
	"RN": baseUnica1,
	// base dupla tipo 1
	"BA": baseDupla1,
	"ES": baseDupla1,
	"MG": baseDupla1,
	"PA": baseDupla1,
	"PI": baseDupla1,
	"PR": baseDupla1,
	"RJ": baseDupla1,
	"RO": baseDupla1,
	"RR": baseDupla1,
	"RS": baseDupla1,
	"SP": baseDupla1,
	"TO": baseDupla1,
	// base dupla tipo 2
	"AL": baseDupla2,
	"GO": baseDupla2,
	"SC": baseDupla2,
	// base dupla tipo 3
	"PB": baseDupla3,
	"PE": baseDupla3,
	// casos especiais
	"SE": baseDuplaSE,
}
