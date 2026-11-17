import 'dart:ffi';
import 'package:ffi/ffi.dart';

import 'acbr_nfe_models.dart';

const _bufSize = 128 * 1024;

typedef _InitN = Int32 Function(Pointer<Utf8>, Pointer<Utf8>);
typedef _InitD = int Function(Pointer<Utf8>, Pointer<Utf8>);
typedef _VoidN = Int32 Function();
typedef _VoidD = int Function();
typedef _StrN = Int32 Function(Pointer<Utf8>);
typedef _StrD = int Function(Pointer<Utf8>);
typedef _Str3N = Int32 Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);
typedef _Str3D = int Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);

typedef _BufN = Int32 Function(Pointer<Utf8>, Pointer<Int32>);
typedef _BufD = int Function(Pointer<Utf8>, Pointer<Int32>);
typedef _StrBufN = Int32 Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _StrBufD = int Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _CfgBufN = Int32 Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _CfgBufD = int Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _EnviarN = Int32 Function(Int32, Int32, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _EnviarD = int Function(int, int, int, Pointer<Utf8>, Pointer<Int32>);
typedef _CancelarN = Int32 Function(Pointer<Utf8>, Pointer<Utf8>, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _CancelarD = int Function(Pointer<Utf8>, Pointer<Utf8>, int, Pointer<Utf8>, Pointer<Int32>);
typedef _InutN = Int32 Function(Pointer<Utf8>, Pointer<Utf8>, Int32, Int32, Int32, Int32, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _InutD = int Function(Pointer<Utf8>, Pointer<Utf8>, int, int, int, int, int, Pointer<Utf8>, Pointer<Int32>);

/// Wrapper fino da ACBrLibNFe (libacbrnfe64.so / ACBrNFe64.dll). Um por processo.
///
/// No Windows, as DLLs dependentes (libxml2, openssl...) devem estar na mesma pasta da DLL.
/// Erros (retorno < 0) viram [AcbrException].
class AcbrNFe {
  final DynamicLibrary _lib;

  AcbrNFe._(this._lib);

  factory AcbrNFe.open(String path) => AcbrNFe._(DynamicLibrary.open(path));


  /// Chama [fn] com buffer de saída e devolve a mensagem; lança se ret < 0.
  String _out(String nome, int Function(Pointer<Utf8>, Pointer<Int32>) fn) {
    final buf = calloc<Uint8>(_bufSize).cast<Utf8>();
    final sz = calloc<Int32>()..value = _bufSize;
    try {
      final ret = fn(buf, sz);
      final msg = buf.toDartString();
      if (ret < 0) throw AcbrException(nome, ret, msg);
      return msg;
    } finally {
      calloc.free(buf);
      calloc.free(sz);
    }
  }

  T _str<T>(String s, T Function(Pointer<Utf8>) fn) {
    final p = s.toNativeUtf8();
    try {
      return fn(p);
    } finally {
      malloc.free(p);
    }
  }

  void _check(String nome, int ret) {
    if (ret < 0) throw AcbrException(nome, ret, '$nome falhou');
  }

  /// [arqConfig] = caminho do .ini de configuração ('' usa o padrão).
  void inicializar(String arqConfig, {String chaveCrypt = ''}) {
    final f = _lib.lookupFunction<_InitN, _InitD>('NFE_Inicializar');
    _str(arqConfig, (a) => _str(chaveCrypt, (c) => _check('Inicializar', f(a, c))));
  }

  void finalizar() => _lib.lookupFunction<_VoidN, _VoidD>('NFE_Finalizar')();

  void configGravar([String arqConfig = '']) {
    final f = _lib.lookupFunction<_StrN, _StrD>('NFE_ConfigGravar');
    _str(arqConfig, (a) => _check('ConfigGravar', f(a)));
  }

  void configLer([String arqConfig = '']) {
    final f = _lib.lookupFunction<_StrN, _StrD>('NFE_ConfigLer');
    _str(arqConfig, (a) => _check('ConfigLer', f(a)));
  }

  void configGravarValor(String sessao, String chave, String valor) {
    final f = _lib.lookupFunction<_Str3N, _Str3D>('NFE_ConfigGravarValor');
    _str(sessao, (s) => _str(chave, (c) => _str(valor, (v) => _check('ConfigGravarValor', f(s, c, v)))));
  }

  String configLerValor(String sessao, String chave) {
    final f = _lib.lookupFunction<_CfgBufN, _CfgBufD>('NFE_ConfigLerValor');
    return _str(sessao, (s) => _str(chave, (c) => _out('ConfigLerValor', (b, z) => f(s, c, b, z))));
  }

  void limparLista() => _lib.lookupFunction<_VoidN, _VoidD>('NFE_LimparLista')();
  void limparListaEventos() => _lib.lookupFunction<_VoidN, _VoidD>('NFE_LimparListaEventos')();

  String _strBuf(String nome, String arg) {
    final f = _lib.lookupFunction<_StrBufN, _StrBufD>('NFE_' + nome);
    return _str(arg, (a) => _out(nome, (b, z) => f(a, b, z)));
  }

  String _buf(String nome) {
    final f = _lib.lookupFunction<_BufN, _BufD>('NFE_' + nome);
    return _out(nome, f);
  }

  /// Carrega a nota a partir de conteúdo INI ou caminho de arquivo .ini.
  String carregarIni(String iniOuArquivo) => _strBuf('CarregarINI', iniOuArquivo);
  String carregarXml(String xmlOuArquivo) => _strBuf('CarregarXML', xmlOuArquivo);

  String assinar() => _strBuf('Assinar', '');
  String validar() => _strBuf('Validar', '');
  String consultar(String chaveNFe) => _strBuf('Consultar', chaveNFe);
  String consultarRecibo(String recibo) => _strBuf('ConsultarRecibo', recibo);
  String statusServico() => _buf('StatusServico');
  String ultimoRetorno() => _buf('UltimoRetorno');
  String versao() => _buf('Versao');

  String enviar({int lote = 1, bool sincrono = true, bool imprimir = false}) {
    final f = _lib.lookupFunction<_EnviarN, _EnviarD>('NFE_Enviar');
    return _out('Enviar', (b, z) => f(lote, sincrono ? 1 : 0, imprimir ? 1 : 0, b, z));
  }

  String cancelar(String chaveNFe, String justificativa, {int lote = 1}) {
    final f = _lib.lookupFunction<_CancelarN, _CancelarD>('NFE_Cancelar');
    return _str(chaveNFe, (c) => _str(justificativa, (j) => _out('Cancelar', (b, z) => f(c, j, lote, b, z))));
  }

  String cartaCorrecao(String chaveNFe, String texto, int sequencia) {
    final f = _lib.lookupFunction<_CancelarN, _CancelarD>('NFE_CartaCorrecao');
    return _str(chaveNFe, (c) => _str(texto, (t) => _out('CartaCorrecao', (b, z) => f(c, t, sequencia, b, z))));
  }

  String inutilizar(String cnpj, String justificativa, int ano, int modelo, int serie, int numIni, int numFin) {
    final f = _lib.lookupFunction<_InutN, _InutD>('NFE_Inutilizar');
    return _str(cnpj, (c) => _str(justificativa, (j) =>
        _out('Inutilizar', (b, z) => f(c, j, ano, modelo, serie, numIni, numFin, b, z))));
  }

  void close() => _lib.close();
}
