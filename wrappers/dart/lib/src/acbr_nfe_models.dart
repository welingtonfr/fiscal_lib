/// Erro retornado pela ACBrLib (retorno < 0). [mensagem] vem do buffer de saída da lib.
class AcbrException implements Exception {
  final String funcao;
  final int codigo;
  final String mensagem;

  AcbrException(this.funcao, this.codigo, this.mensagem);

  @override
  String toString() => 'AcbrException($funcao, $codigo): $mensagem';
}
