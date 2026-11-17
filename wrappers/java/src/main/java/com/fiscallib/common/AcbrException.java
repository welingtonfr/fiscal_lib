package com.fiscallib.common;

/** Erro retornado pela ACBrLib (retorno menor que zero). */
public class AcbrException extends RuntimeException {
    private final int codigo;

    public AcbrException(String funcao, int codigo, String mensagem) {
        super(funcao + " (" + codigo + "): " + mensagem);
        this.codigo = codigo;
    }

    public int getCodigo() {
        return codigo;
    }
}
