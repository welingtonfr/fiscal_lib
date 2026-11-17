cmake_minimum_required(VERSION 3.14)
project(fiscal_libs LANGUAGES CXX)

set(fiscal_libs_bundled_libraries
  "${CMAKE_CURRENT_SOURCE_DIR}/fiscal.dll"
  PARENT_SCOPE)
