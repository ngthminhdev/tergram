package app

type Layout struct {
	LeftW    int
	RightW   int
	ContentH int
}

func computeLayout(w, h int) Layout {
	// Screen layout accounting (must fit within terminal):
	// title bar (1) + outer border (2) + status bar (1) = 4 lines overhead.
	// outer border adds 2 columns overhead.
	const (
		titleH      = 1
		statusH     = 1
		outerBorder = 2
		minPanelW   = 12
	)

	innerW := w - outerBorder
	if innerW < minPanelW*2 {
		innerW = minPanelW * 2
	}

	innerH := h - titleH - statusH - outerBorder
	if innerH < 1 {
		innerH = 1
	}

	leftW := 32
	if leftW > innerW/2 {
		leftW = innerW / 3
	}
	if leftW < minPanelW {
		leftW = minPanelW
	}

	rightW := innerW - leftW
	if rightW < minPanelW {
		rightW = minPanelW
		leftW = innerW - rightW
		if leftW < minPanelW {
			leftW = minPanelW
		}
	}

	return Layout{LeftW: leftW, RightW: rightW, ContentH: innerH}
}
