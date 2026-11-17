package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"encoding/json"
	"sync"
	"unsafe"

	"fiscallibs/engine/pkg/calculator"
	"fiscallibs/engine/pkg/config"
	difalcalc  "fiscallibs/engine/pkg/difal"
	icmspkg    "fiscallibs/engine/pkg/icms"
	ipipkg     "fiscallibs/engine/pkg/ipi"
	"fiscallibs/engine/pkg/models"
	piscofins  "fiscallibs/engine/pkg/pis_cofins"
	reformapkg "fiscallibs/engine/pkg/reforma"
	simplespkg "fiscallibs/engine/pkg/simples"
	stpkg      "fiscallibs/engine/pkg/st"
)

const versao = "0.1.0"

var (
	calcOnce sync.Once
	calc     *calculator.Calc
)

func getCalc() *calculator.Calc {
	calcOnce.Do(func() {
		calc = calculator.New(
			icmspkg.New(),
			stpkg.New(),
			piscofins.New(),
			ipipkg.New(),
			difalcalc.New(),
			simplespkg.New(),
			reformapkg.New(),
		)
	})
	return calc
}

// ── helpers JSON ──────────────────────────────────────────────────────────────

type resposta struct {
	Sucesso bool        `json:"sucesso"`
	Dados   interface{} `json:"dados,omitempty"`
	Erro    string      `json:"erro,omitempty"`
	Codigo  int         `json:"codigo,omitempty"`
}

func jsonOK(dados interface{}) *C.char {
	b, _ := json.Marshal(resposta{Sucesso: true, Dados: dados})
	return C.CString(string(b))
}

func jsonErr(codigo int, msg string) *C.char {
	b, _ := json.Marshal(resposta{Sucesso: false, Erro: msg, Codigo: codigo})
	return C.CString(string(b))
}

// ── exports ───────────────────────────────────────────────────────────────────

//export FiscalVersao
func FiscalVersao() *C.char {
	return C.CString(versao)
}

//export FiscalLiberarMemoria
func FiscalLiberarMemoria(ptr *C.char) {
	C.free(unsafe.Pointer(ptr))
}

//export FiscalConfigurar
func FiscalConfigurar(jsonConfig *C.char) *C.char {
	var cfg config.ConfigFiscal
	if err := json.Unmarshal([]byte(C.GoString(jsonConfig)), &cfg); err != nil {
		return jsonErr(1001, "config inválida: "+err.Error())
	}
	config.Configurar(cfg)
	return jsonOK(nil)
}

//export FiscalCalcularItem
func FiscalCalcularItem(jsonItem *C.char) *C.char {
	var item models.ItemCalculo
	if err := json.Unmarshal([]byte(C.GoString(jsonItem)), &item); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(getCalc().CalcularItem(item))
}

//export FiscalCalcularNota
func FiscalCalcularNota(jsonNota *C.char) *C.char {
	var nota models.NotaCalculo
	if err := json.Unmarshal([]byte(C.GoString(jsonNota)), &nota); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(getCalc().CalcularNota(nota))
}

func main() {}
