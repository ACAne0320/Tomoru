//go:build !windows && !linux

package overlay

import "github.com/egoist/mygo"

func toolWindow(*mygo.Window) {}

func GiveBackForeground(*mygo.Window) {}

const pointerUnseen = false

const panelFloats, nativeEdges, nativeInset = false, false, 0

func isWaylandWindow() bool { return false }
