package main

/*
#include <stdint.h>
*/
import "C"

// FLVersion returns the native bridge protocol version.
//
//export FLVersion
func FLVersion() C.uint32_t {
	return C.uint32_t(1)
}

// FLAdd is a temporary native ABI test.
//
//export FLAdd
func FLAdd(a C.int32_t, b C.int32_t) C.int32_t {
	return a + b
}

func main() {}
