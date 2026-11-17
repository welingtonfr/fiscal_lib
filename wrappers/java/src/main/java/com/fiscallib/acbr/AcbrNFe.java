package com.fiscallib.acbr;

import com.fiscallib.common.AcbrException;
import com.sun.jna.Library;
import com.sun.jna.Native;
import com.sun.jna.ptr.IntByReference;

import java.nio.charset.StandardCharsets;
import java.util.Map;

/**
 * Wrapper JNA fino da ACBrLibNFe. A ACBrLib NAO e distribuida aqui: o app fornece o binario
 * (e as DLLs dependentes / pasta dep) e passa o caminho em {@link #open(String)}.
 * Retorno menor que zero vira {@link AcbrException}.
 */
public final class AcbrNFe {
    private static final int BUF = 128 * 1024;

    private interface Lib extends Library {
        int NFE_Inicializar(String arqConfig, String chaveCrypt);
        int NFE_Finalizar();
        int NFE_ConfigGravar(String arqConfig);
        int NFE_ConfigLer(String arqConfig);
        int NFE_ConfigGravarValor(String sessao, String chave, String valor);
        int NFE_ConfigLerValor(String sessao, String chave, byte[] buf, IntByReference sz);
        int NFE_LimparLista();
        int NFE_LimparListaEventos();
        int NFE_CarregarINI(String arq, byte[] buf, IntByReference sz);
        int NFE_CarregarXML(String arq, byte[] buf, IntByReference sz);
        int NFE_Assinar(String arq, byte[] buf, IntByReference sz);
        int NFE_Validar(String arq, byte[] buf, IntByReference sz);
        int NFE_Enviar(int lote, int sincrono, int imprimir, byte[] buf, IntByReference sz);
        int NFE_Consultar(String chave, byte[] buf, IntByReference sz);
        int NFE_ConsultarRecibo(String recibo, byte[] buf, IntByReference sz);
        int NFE_Cancelar(String chave, String just, int lote, byte[] buf, IntByReference sz);
        int NFE_CartaCorrecao(String chave, String texto, int seq, byte[] buf, IntByReference sz);
        int NFE_Inutilizar(String cnpj, String just, int ano, int mod, int ser, int ini, int fim, byte[] buf, IntByReference sz);
        int NFE_StatusServico(byte[] buf, IntByReference sz);
        int NFE_UltimoRetorno(byte[] buf, IntByReference sz);
        int NFE_Versao(byte[] buf, IntByReference sz);
    }

    @FunctionalInterface
    private interface BufCall {
        int call(byte[] buf, IntByReference sz);
    }

    private final Lib lib;

    private AcbrNFe(Lib lib) {
        this.lib = lib;
    }

    /** path: caminho de libacbrnfe64.so / ACBrNFe64.dll. */
    public static AcbrNFe open(String path) {
        return new AcbrNFe(Native.load(path, Lib.class, Map.of(Library.OPTION_STRING_ENCODING, "UTF-8")));
    }

    private static String out(String nome, BufCall fn) {
        byte[] buf = new byte[BUF];
        int ret = fn.call(buf, new IntByReference(BUF));
        int n = 0;
        while (n < buf.length && buf[n] != 0) n++;
        String msg = new String(buf, 0, n, StandardCharsets.UTF_8);
        if (ret < 0) throw new AcbrException(nome, ret, msg);
        return msg;
    }

    private static void check(String nome, int ret) {
        if (ret < 0) throw new AcbrException(nome, ret, nome + " falhou");
    }

    public void inicializar(String arqConfig, String chaveCrypt) {
        check("Inicializar", lib.NFE_Inicializar(arqConfig, chaveCrypt));
    }

    public void finalizar() { lib.NFE_Finalizar(); }

    public void configGravar(String arq) { check("ConfigGravar", lib.NFE_ConfigGravar(arq)); }
    public void configLer(String arq) { check("ConfigLer", lib.NFE_ConfigLer(arq)); }

    public void configGravarValor(String sessao, String chave, String valor) {
        check("ConfigGravarValor", lib.NFE_ConfigGravarValor(sessao, chave, valor));
    }

    public String configLerValor(String sessao, String chave) {
        return out("ConfigLerValor", (b, z) -> lib.NFE_ConfigLerValor(sessao, chave, b, z));
    }

    public void limparLista() { lib.NFE_LimparLista(); }
    public void limparListaEventos() { lib.NFE_LimparListaEventos(); }

    public String carregarIni(String iniOuArquivo) { return out("CarregarINI", (b, z) -> lib.NFE_CarregarINI(iniOuArquivo, b, z)); }
    public String carregarXml(String xmlOuArquivo) { return out("CarregarXML", (b, z) -> lib.NFE_CarregarXML(xmlOuArquivo, b, z)); }
    public String assinar() { return out("Assinar", (b, z) -> lib.NFE_Assinar("", b, z)); }
    public String validar() { return out("Validar", (b, z) -> lib.NFE_Validar("", b, z)); }

    public String enviar(int lote, boolean sincrono, boolean imprimir) {
        return out("Enviar", (b, z) -> lib.NFE_Enviar(lote, sincrono ? 1 : 0, imprimir ? 1 : 0, b, z));
    }

    public String consultar(String chave) { return out("Consultar", (b, z) -> lib.NFE_Consultar(chave, b, z)); }
    public String consultarRecibo(String recibo) { return out("ConsultarRecibo", (b, z) -> lib.NFE_ConsultarRecibo(recibo, b, z)); }

    public String cancelar(String chave, String justificativa, int lote) {
        return out("Cancelar", (b, z) -> lib.NFE_Cancelar(chave, justificativa, lote, b, z));
    }

    public String cartaCorrecao(String chave, String texto, int sequencia) {
        return out("CartaCorrecao", (b, z) -> lib.NFE_CartaCorrecao(chave, texto, sequencia, b, z));
    }

    public String inutilizar(String cnpj, String justificativa, int ano, int modelo, int serie, int numIni, int numFin) {
        return out("Inutilizar", (b, z) -> lib.NFE_Inutilizar(cnpj, justificativa, ano, modelo, serie, numIni, numFin, b, z));
    }

    public String statusServico() { return out("StatusServico", lib::NFE_StatusServico); }
    public String ultimoRetorno() { return out("UltimoRetorno", lib::NFE_UltimoRetorno); }
    public String versao() { return out("Versao", lib::NFE_Versao); }
}
