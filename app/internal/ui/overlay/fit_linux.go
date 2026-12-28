package overlay

import "github.com/egoist/mygo"

const fitsWindow = true

const shortOfScreen = 0

func hasChildWindows(*mygo.Window) bool { return false }

func anchorBottomLeft(*mygo.Window) {}
