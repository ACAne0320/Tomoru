package main

// #include "engine_windows.h"
import "C"

import (
	"image"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func watchSelection(found func(text string, at image.Point), dismissed func(at image.Point)) error {
	runtime.LockOSThread()
	if r := C.tc_selection_start(); r != 0 {
		return hresult(r)
	}
	for {
		var text *C.wchar_t
		var n, x, y, w, h C.int
		next := C.tc_selection_next(&text, &n, &x, &y)
		C.tc_to_dips(&x, &y, &w, &h)
		switch next {
		case C.TC_SELECTION_FOUND:
			s := windows.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(text)), int(n)))
			C.tc_selection_free(text)
			found(s, image.Pt(int(x), int(y)))
		case C.TC_SELECTION_DISMISSED:
			dismissed(image.Pt(int(x), int(y)))
		default:
			return nil
		}
	}
}
