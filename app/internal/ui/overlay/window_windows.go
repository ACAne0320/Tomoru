package overlay

import (
	"sync"
	"unsafe"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	getWindowLongPtr    = user32.NewProc("GetWindowLongPtrW")
	setWindowLongPtr    = user32.NewProc("SetWindowLongPtrW")
	setWindowPos        = user32.NewProc("SetWindowPos")
	setWinEventHook     = user32.NewProc("SetWinEventHook")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	findWindowEx        = user32.NewProc("FindWindowExW")
	getAncestor         = user32.NewProc("GetAncestor")
)

const gwlExStyle, wsExToolWindow, wsExAppWindow, wsExNoActivate = ^uintptr(19), 0x80, 0x40000, 0x08000000

var (
	watchForeground sync.Once
	fore            foreground
)

func toolWindow(w *mygo.Window) {
	const swpNoSize, swpNoMove, swpNoZOrder, swpNoActivate, swpFrameChanged = 0x1, 0x2, 0x4, 0x10, 0x20
	hwnd := w.NativeHandle()
	setWindowLongPtr.Call(hwnd, gwlExStyle, exStyle(windows.HWND(hwnd))|wsExToolWindow|wsExNoActivate)
	setWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged)
	watchForeground.Do(fore.watch)
}

func GiveBackForeground(w *mygo.Window) {
	if foregroundWindow() == windows.HWND(w.NativeHandle()) {
		fore.giveBack()
	}
}

type foreground struct {
	pid  uint32
	last windows.HWND
}

func (f *foreground) watch() {
	const eventSystemForeground, eventSystemMenuPopupEnd = 0x3, 0x7
	f.pid = windows.GetCurrentProcessId()
	f.settle()
	settle := windows.NewCallback(func(hook, event, hwnd, object, child, thread, at uintptr) uintptr {
		f.settle()
		return 0
	})
	setWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, settle, 0, 0, 0)
	setWinEventHook.Call(eventSystemMenuPopupEnd, eventSystemMenuPopupEnd, 0, settle, uintptr(f.pid), 0, 0)
}

func (f *foreground) settle() {
	fg := foregroundWindow()
	if fg == 0 {
		return
	}
	var pid uint32
	windows.GetWindowThreadProcessId(fg, &pid)
	ex := exStyle(fg)
	switch {
	case pid != f.pid:
		if ex&wsExNoActivate == 0 && (ex&wsExToolWindow == 0 || ex&wsExAppWindow != 0) {
			f.last = fg
		}
	case ex&wsExNoActivate != 0 && !inMenu():
		f.giveBack()
	}
}

func (f *foreground) giveBack() {
	if windows.IsWindow(f.last) && windows.IsWindowVisible(f.last) {
		setForegroundWindow.Call(uintptr(f.last))
	}
}

func foregroundWindow() windows.HWND {
	const gaRoot = 2
	root, _, _ := getAncestor.Call(uintptr(windows.GetForegroundWindow()), gaRoot)
	return windows.HWND(root)
}

func exStyle(h windows.HWND) uintptr {
	ex, _, _ := getWindowLongPtr.Call(uintptr(h), gwlExStyle)
	return ex
}

func inMenu() bool {
	menuClass, _ := windows.UTF16PtrFromString("#32768")
	thread := windows.GetCurrentThreadId()
	var h uintptr
	for {
		h, _, _ = findWindowEx.Call(0, h, uintptr(unsafe.Pointer(menuClass)), 0)
		if h == 0 {
			return false
		}
		if t, _ := windows.GetWindowThreadProcessId(windows.HWND(h), nil); t == thread && windows.IsWindowVisible(windows.HWND(h)) {
			return true
		}
	}
}

const pointerUnseen = false

const panelFloats, nativeEdges, nativeInset = false, false, 0

func isWaylandWindow() bool { return false }
