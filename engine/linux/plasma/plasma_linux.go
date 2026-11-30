package plasma

// #cgo pkg-config: wayland-client gio-2.0
// #include <glib.h>
// #include "plasma_linux.h"
import "C"

import (
	"errors"
	"image"
	"runtime"
)

var watching struct {
	found     func(text string, at image.Point)
	dismissed func(at image.Point)
	ended     string
}

func Usable() error {
	var why [256]C.char
	if C.tc_plasma_usable(&why[0], C.int(len(why))) == 0 {
		return errors.New(C.GoString(&why[0]))
	}
	return nil
}

func Watch(found func(text string, at image.Point), dismissed func(at image.Point)) error {
	runtime.LockOSThread()
	watching.found, watching.dismissed = found, dismissed
	var why [256]C.char
	if C.tc_plasma_start(&why[0], C.int(len(why))) == 0 {
		return errors.New(C.GoString(&why[0]))
	}
	for watching.ended == "" {
		C.g_main_context_iteration(nil, 1)
	}
	return errors.New(watching.ended)
}

//export tomoruPlasmaFound
func tomoruPlasmaFound(text *C.char, x, y C.int) {
	watching.found(C.GoString(text), image.Pt(int(x), int(y)))
}

//export tomoruPlasmaDismissed
func tomoruPlasmaDismissed(x, y C.int) { watching.dismissed(image.Pt(int(x), int(y))) }

//export tomoruPlasmaEnded
func tomoruPlasmaEnded(why *C.char) {
	if watching.ended == "" {
		watching.ended = C.GoString(why)
	}
}

func Stop() { C.tc_plasma_stop() }
