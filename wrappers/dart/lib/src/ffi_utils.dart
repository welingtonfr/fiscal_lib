import 'dart:ffi';
import 'package:ffi/ffi.dart';

/// Converte uma String Dart para *Char C (UTF-8), executa [fn] e libera a memória.
T withCString<T>(String s, T Function(Pointer<Utf8> ptr) fn) {
  final ptr = s.toNativeUtf8();
  try {
    return fn(ptr);
  } finally {
    malloc.free(ptr);
  }
}

/// Lê um *Char C como String Dart sem liberar (use quando o ponteiro é gerenciado pela lib).
String cStringToDart(Pointer<Utf8> ptr) => ptr.toDartString();
