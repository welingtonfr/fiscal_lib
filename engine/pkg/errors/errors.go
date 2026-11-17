package errors

import "fmt"

// ── códigos ───────────────────────────────────────────────────────────────────

type ErrCode int

const (
	ConfigRegimeInvalido ErrCode = 1001
	ConfigUFInvalida     ErrCode = 1002

	ICMSCSTInvalido ErrCode = 2001

	STEntradaInvalida ErrCode = 3001

	DIFALUFInvalida ErrCode = 4001

	PISCOFINSCSTInvalido ErrCode = 5001

	IPICSTInvalido ErrCode = 6001

	SimplesCSOSNInvalido ErrCode = 7001

	ReformaAliqInvalida ErrCode = 8001

	EntradaInvalida ErrCode = 9001
)

// ── ErrFiscal ─────────────────────────────────────────────────────────────────

type ErrFiscal struct {
	Code ErrCode
	Msg  string
}

func (e ErrFiscal) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func New(code ErrCode, msg string) ErrFiscal {
	return ErrFiscal{Code: code, Msg: msg}
}
