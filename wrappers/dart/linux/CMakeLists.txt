cmake_minimum_required(VERSION 3.10)
project(fiscal_libs LANGUAGES CXX)

# O Flutter copia estas libs para o bundle do app.
set(fiscal_libs_bundled_libraries
  "${CMAKE_CURRENT_SOURCE_DIR}/libfiscal.so"
  PARENT_SCOPE)
