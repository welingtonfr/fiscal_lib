// Package acbr e um wrapper Go para a ACBrLibNFe (Object Pascal).
// Usa purego (pure Go) para carregar a biblioteca em runtime —
// sem cgo, funciona em Linux e Windows sem precisar de gcc.
package acbr

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego"
)

const bufSize = 128 * 1024

// Client e o handle da ACBrLibNFe. Apenas um por processo.
type Client struct {
	lib uintptr

	fInicializar        func(arqConfig, chaveCrypt string) int32
	fFinalizar          func() int32
	fConfigGravar       func(arqConfig string) int32
	fConfigLer          func(arqConfig string) int32
	fConfigGravarValor  func(sessao, chave, valor string) int32
	fConfigLerValor     func(sessao, chave string, buf uintptr, sz *int32) int32
	fLimparLista        func() int32
	fLimparListaEventos func() int32
	fCarregarINI        func(arq string, buf uintptr, sz *int32) int32
	fCarregarXML        func(arq string, buf uintptr, sz *int32) int32
	fAssinar            func(arq string, buf uintptr, sz *int32) int32
	fValidar            func(arq string, buf uintptr, sz *int32) int32
	fEnviar             func(lote, sincrono, imprimir int32, buf uintptr, sz *int32) int32
	fConsultar          func(chave string, buf uintptr, sz *int32) int32
	fConsultarRecibo    func(recibo string, buf uintptr, sz *int32) int32
	fCancelar           func(chave, just string, lote int32, buf uintptr, sz *int32) int32
	fCartaCorrecao      func(chave, texto string, seq int32, buf uintptr, sz *int32) int32
	fInutilizar         func(cnpj, just string, ano, mod, ser, ni, nf int32, buf uintptr, sz *int32) int32
	fStatusServico      func(buf uintptr, sz *int32) int32
	fUltimoRetorno      func(buf uintptr, sz *int32) int32
	fVersao             func(buf uintptr, sz *int32) int32
}

// Open carrega a biblioteca do caminho informado.
func Open(path string) (*Client, error) {
	lib, err := openLib(path)
	if err != nil {
		return nil, err
	}
	c := &Client{lib: lib}
	purego.RegisterLibFunc(&c.fInicializar,        lib, "NFE_Inicializar")
	purego.RegisterLibFunc(&c.fFinalizar,          lib, "NFE_Finalizar")
	purego.RegisterLibFunc(&c.fConfigGravar,       lib, "NFE_ConfigGravar")
	purego.RegisterLibFunc(&c.fConfigLer,          lib, "NFE_ConfigLer")
	purego.RegisterLibFunc(&c.fConfigGravarValor,  lib, "NFE_ConfigGravarValor")
	purego.RegisterLibFunc(&c.fConfigLerValor,     lib, "NFE_ConfigLerValor")
	purego.RegisterLibFunc(&c.fLimparLista,        lib, "NFE_LimparLista")
	purego.RegisterLibFunc(&c.fLimparListaEventos, lib, "NFE_LimparListaEventos")
	purego.RegisterLibFunc(&c.fCarregarINI,        lib, "NFE_CarregarINI")
	purego.RegisterLibFunc(&c.fCarregarXML,        lib, "NFE_CarregarXML")
	purego.RegisterLibFunc(&c.fAssinar,            lib, "NFE_Assinar")
	purego.RegisterLibFunc(&c.fValidar,            lib, "NFE_Validar")
	purego.RegisterLibFunc(&c.fEnviar,             lib, "NFE_Enviar")
	purego.RegisterLibFunc(&c.fConsultar,          lib, "NFE_Consultar")
	purego.RegisterLibFunc(&c.fConsultarRecibo,    lib, "NFE_ConsultarRecibo")
	purego.RegisterLibFunc(&c.fCancelar,           lib, "NFE_Cancelar")
	purego.RegisterLibFunc(&c.fCartaCorrecao,      lib, "NFE_CartaCorrecao")
	purego.RegisterLibFunc(&c.fInutilizar,         lib, "NFE_Inutilizar")
	purego.RegisterLibFunc(&c.fStatusServico,      lib, "NFE_StatusServico")
	purego.RegisterLibFunc(&c.fUltimoRetorno,      lib, "NFE_UltimoRetorno")
	purego.RegisterLibFunc(&c.fVersao,             lib, "NFE_Versao")
	return c, nil
}

// Close libera a biblioteca.
func (c *Client) Close() { closeLib(c.lib) }

// ── helpers ───────────────────────────────────────────────────────────────────

func (c *Client) bufCall(fn func(uintptr, *int32) int32) (string, error) {
	buf := make([]byte, bufSize)
	sz := int32(bufSize)
	ret := fn(uintptr(unsafe.Pointer(&buf[0])), &sz)
	s := cStr(buf)
	if ret < 0 {
		return s, errors.New(s)
	}
	return s, nil
}

// cStr converte o buffer C (terminado em \0 ou pelo tamanho) para string Go.
func cStr(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func retErr(ret int32, msg string) error {
	if ret < 0 {
		return errors.New(msg)
	}
	return nil
}

// ── API ───────────────────────────────────────────────────────────────────────

func (c *Client) Inicializar(arqConfig, chaveCrypt string) error {
	return retErr(c.fInicializar(arqConfig, chaveCrypt), "NFE_Inicializar falhou")
}

func (c *Client) Finalizar() { c.fFinalizar() }

func (c *Client) ConfigGravar(arqConfig string) error {
	return retErr(c.fConfigGravar(arqConfig), "NFE_ConfigGravar falhou")
}

func (c *Client) ConfigLer(arqConfig string) error {
	return retErr(c.fConfigLer(arqConfig), "NFE_ConfigLer falhou")
}

func (c *Client) ConfigGravarValor(sessao, chave, valor string) error {
	return retErr(c.fConfigGravarValor(sessao, chave, valor), "NFE_ConfigGravarValor falhou")
}

func (c *Client) ConfigLerValor(sessao, chave string) (string, error) {
	buf := make([]byte, bufSize)
	sz := int32(bufSize)
	ret := c.fConfigLerValor(sessao, chave, uintptr(unsafe.Pointer(&buf[0])), &sz)
	s := cStr(buf)
	if ret < 0 {
		return s, errors.New(s)
	}
	return s, nil
}

func (c *Client) LimparLista()        { c.fLimparLista() }
func (c *Client) LimparListaEventos() { c.fLimparListaEventos() }

func (c *Client) CarregarINI(iniOuArquivo string) (string, error) {
	buf := make([]byte, bufSize)
	sz := int32(bufSize)
	ret := c.fCarregarINI(iniOuArquivo, uintptr(unsafe.Pointer(&buf[0])), &sz)
	s := cStr(buf)
	if ret < 0 {
		return s, errors.New(s)
	}
	return s, nil
}

func (c *Client) CarregarXML(xmlOuArquivo string) (string, error) {
	buf := make([]byte, bufSize)
	sz := int32(bufSize)
	ret := c.fCarregarXML(xmlOuArquivo, uintptr(unsafe.Pointer(&buf[0])), &sz)
	s := cStr(buf)
	if ret < 0 {
		return s, errors.New(s)
	}
	return s, nil
}

func (c *Client) Assinar() (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fAssinar("", buf, sz)
	})
}

func (c *Client) Validar() (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fValidar("", buf, sz)
	})
}

func (c *Client) Enviar(lote int, sincrono bool) (string, error) {
	sync := int32(0)
	if sincrono {
		sync = 1
	}
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fEnviar(int32(lote), sync, 0, buf, sz)
	})
}

func (c *Client) Consultar(chaveNFe string) (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fConsultar(chaveNFe, buf, sz)
	})
}

func (c *Client) ConsultarRecibo(recibo string) (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fConsultarRecibo(recibo, buf, sz)
	})
}

func (c *Client) StatusServico() (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fStatusServico(buf, sz)
	})
}

func (c *Client) UltimoRetorno() (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fUltimoRetorno(buf, sz)
	})
}

func (c *Client) Versao() (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fVersao(buf, sz)
	})
}

func (c *Client) Cancelar(chaveNFe, justificativa string, lote int) (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fCancelar(chaveNFe, justificativa, int32(lote), buf, sz)
	})
}

func (c *Client) CartaCorrecao(chaveNFe, texto string, sequencia int) (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fCartaCorrecao(chaveNFe, texto, int32(sequencia), buf, sz)
	})
}

func (c *Client) Inutilizar(cnpj, justificativa string, ano, modelo, serie, numIni, numFin int) (string, error) {
	return c.bufCall(func(buf uintptr, sz *int32) int32 {
		return c.fInutilizar(cnpj, justificativa,
			int32(ano), int32(modelo), int32(serie),
			int32(numIni), int32(numFin),
			buf, sz)
	})
}
