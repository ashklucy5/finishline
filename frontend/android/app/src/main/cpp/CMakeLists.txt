cmake_minimum_required(VERSION 3.22.1)

project(finishline_jni LANGUAGES C)

add_library(
  finishline_jni
  SHARED
  finishline_jni.c
  finishline_recurrence_jni.c
)

target_compile_features(
  finishline_jni
  PRIVATE
  c_std_11
)

target_link_libraries(
  finishline_jni
  PRIVATE
  log
  dl
)
