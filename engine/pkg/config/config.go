package config

import "sync"

// ── tipos ─────────────────────────────────────────────────────────────────────

type ConfigFiscal struct {
	UFEmitente string
	Regime     string // "simples_nacional" | "lucro_presumido" | "lucro_real"
}

// ── singleton ─────────────────────────────────────────────────────────────────

var (
	mu  sync.RWMutex
	cfg ConfigFiscal
)

func Configurar(c ConfigFiscal) {
	mu.Lock()
	defer mu.Unlock()
	cfg = c
}

func Obter() ConfigFiscal {
	mu.RLock()
	defer mu.RUnlock()
	return cfg
}
