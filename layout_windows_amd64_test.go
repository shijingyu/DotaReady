package main

import "unsafe"

// Compile-time checks against the Win64 ABI, including in cross-built tests.
var (
	_ [40]byte = [unsafe.Sizeof(keyboardInput{})]byte{}
	_ [24]byte = [unsafe.Offsetof(keyboardInput{}.extra)]byte{}
	_ [40]byte = [unsafe.Sizeof(bitmapInfo{})]byte{}
	_ [80]byte = [unsafe.Sizeof(windowClass{})]byte{}
	_ [48]byte = [unsafe.Sizeof(message{})]byte{}
	_ [72]byte = [unsafe.Sizeof(paintStruct{})]byte{}
	_ [64]byte = [unsafe.Sizeof(drawItem{})]byte{}
	_ [32]byte = [unsafe.Offsetof(drawItem{}.dc)]byte{}
)
