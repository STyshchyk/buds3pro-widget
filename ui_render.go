package main

import (
	"math"
)

const (
	winWidth  = 520
	winHeight = 158

	circleCY     = 68
	circleRadius = 28
	trackHalfH   = 4
	colHalfW     = 60

	circleFirstCX  = 74
	circleSpacingX = 124

	statusDotX      = 20.0
	statusDotY      = 17.0
	statusDotRadius = 4.0
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type tileDef struct {
	Mode      NoiseControlMode
	Label     string
	Key       string
	CenterX   int32
	Rect      rect
	LabelRect rect
}

type colorRGB struct {
	R, G, B byte
}

type renderState struct {
	Connected    bool
	Connecting   bool
	CurrentMode  NoiseControlMode
	HoverIdx     int
	HoverConnect bool
}

// Samsung One UI dark-mode Noise Controls palette.
var (
	colCardBg              = colorRGB{24, 24, 26}
	colTrack               = colorRGB{62, 62, 65}
	colCircleInactive      = colorRGB{62, 62, 65}
	colCircleInactiveHover = colorRGB{78, 78, 82}
	colCircleActive        = colorRGB{62, 78, 108}
	colCircleActiveHover   = colorRGB{72, 91, 126}
	colIconInactive        = colorRGB{164, 164, 168}
	colIconInactiveHover   = colorRGB{192, 192, 196}
	colIconActive          = colorRGB{196, 206, 224}
	colLabelInactive       = colorRGB{142, 142, 147}
	colLabelInactiveHover  = colorRGB{182, 182, 188}
	colLabelActive         = colorRGB{86, 130, 224}
	colStatusText          = colorRGB{134, 134, 140}
	colHintText            = colorRGB{92, 92, 98}
	colDotConnected        = colorRGB{16, 185, 129}
	colDotDisconnected     = colorRGB{234, 179, 8}
	colConnectBg           = colorRGB{62, 78, 108}
	colConnectBgHover      = colorRGB{74, 94, 130}
	colConnectText         = colorRGB{216, 228, 250}
	colConnectDisabledBg   = colorRGB{48, 48, 52}
	colConnectDisabledText = colorRGB{142, 142, 147}
)

var tiles = []tileDef{
	{Mode: ModeOff, Label: "Вимкнено", Key: "1"},
	{Mode: ModeAmbient, Label: "Звуковий фон", Key: "2"},
	{Mode: ModeAdaptive, Label: "Адаптивний", Key: "3"},
	{Mode: ModeANC, Label: "Активне\nшумопоглинання", Key: "4"},
}

var connectBtnRect = rect{Left: winWidth - 118, Top: 6, Right: winWidth - 14, Bottom: 28}

func init() {
	computeTileRects()
}

func modeLabel(m NoiseControlMode) string {
	switch m {
	case ModeOff:
		return "Вимкнено"
	case ModeAmbient:
		return "Звуковий фон"
	case ModeAdaptive:
		return "Адаптивний"
	case ModeANC:
		return "Активне шумопоглинання"
	default:
		return "Невідомо"
	}
}

func computeTileRects() {
	for i := range tiles {
		cx := int32(circleFirstCX + i*circleSpacingX)
		tiles[i].CenterX = cx
		tiles[i].Rect = rect{
			Left:   cx - colHalfW,
			Top:    36,
			Right:  cx + colHalfW,
			Bottom: 150,
		}
		tiles[i].LabelRect = rect{
			Left:   cx - colHalfW,
			Top:    106,
			Right:  cx + colHalfW,
			Bottom: 148,
		}
	}
}

func hitTestTile(x, y int32) int {
	for i, t := range tiles {
		if x >= t.Rect.Left && x <= t.Rect.Right && y >= t.Rect.Top && y <= t.Rect.Bottom {
			return i
		}
	}
	return -1
}

func hitTestConnect(x, y int32) bool {
	return x >= connectBtnRect.Left && x <= connectBtnRect.Right && y >= connectBtnRect.Top && y <= connectBtnRect.Bottom
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func sdfAlpha(d float64) float64 {
	return clamp01(0.5 - d)
}

func smax(a, b, k float64) float64 {
	h := math.Max(k-math.Abs(a-b), 0.0) / k
	return math.Max(a, b) + h*h*k*0.25
}

func sdCircle(px, py, cx, cy, r float64) float64 {
	return math.Hypot(px-cx, py-cy) - r
}

func sdEllipseApprox(px, py, ecx, ecy, rx, ry float64) float64 {
	dx := (px - ecx) / rx
	dy := (py - ecy) / ry
	k0 := math.Hypot(dx, dy)
	if k0 == 0 {
		return -math.Min(rx, ry)
	}
	k1 := math.Hypot(dx/rx, dy/ry)
	return k0 * (k0 - 1.0) / k1
}

func sdRoundBox(px, py, cx, cy, hx, hy, r float64) float64 {
	qx := math.Abs(px-cx) - hx + r
	qy := math.Abs(py-cy) - hy + r
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
}

func sdSegment(px, py, ax, ay, bx, by, r float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	denom := bax*bax + bay*bay
	h := 0.0
	if denom > 0 {
		h = clamp01((pax*bax + pay*bay) / denom)
	}
	return math.Hypot(pax-bax*h, pay-bay*h) - r
}

// sdTopArc returns signed distance to a circular arc centered at (acx, acy)
// oriented around the top (-Y in screen coordinates) spanning +/- halfSpanRad.
func sdTopArc(px, py, acx, acy, ra, rb, halfSpanRad float64) float64 {
	ax := math.Abs(px - acx)
	ay := -(py - acy)
	scx := math.Sin(halfSpanRad)
	scy := math.Cos(halfSpanRad)
	if scy*ax > scx*ay {
		return math.Hypot(ax-scx*ra, ay-scy*ra) - rb
	}
	return math.Abs(math.Hypot(ax, ay)-ra) - rb
}

func lerpColor(a, b colorRGB, t float64) colorRGB {
	t = clamp01(t)
	return colorRGB{
		R: byte(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		G: byte(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		B: byte(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
	}
}

func setPixelBGRA(buf []byte, x, y int, c colorRGB) {
	if x < 0 || x >= winWidth || y < 0 || y >= winHeight {
		return
	}
	idx := (y*winWidth + x) * 4
	buf[idx+0] = c.B
	buf[idx+1] = c.G
	buf[idx+2] = c.R
	buf[idx+3] = 255
}

func blendPixelBGRA(buf []byte, x, y int, c colorRGB, alpha float64) {
	if alpha <= 0 || x < 0 || x >= winWidth || y < 0 || y >= winHeight {
		return
	}
	if alpha >= 1 {
		setPixelBGRA(buf, x, y, c)
		return
	}
	idx := (y*winWidth + x) * 4
	inv := 1.0 - alpha
	buf[idx+0] = byte(math.Round(float64(buf[idx+0])*inv + float64(c.B)*alpha))
	buf[idx+1] = byte(math.Round(float64(buf[idx+1])*inv + float64(c.G)*alpha))
	buf[idx+2] = byte(math.Round(float64(buf[idx+2])*inv + float64(c.R)*alpha))
	buf[idx+3] = 255
}

func drawPersonSDF(px, py, cx, cy, u float64) float64 {
	head := sdCircle(px, py, cx, cy-2.5*u, 4.2*u)
	shoulders := smax(sdEllipseApprox(px, py, cx, cy+12.2*u, 9.6*u, 8.4*u), py-(cy+11.2*u), 2.0*u)
	return math.Min(head, shoulders)
}

func drawModeIconBGRA(buf []byte, mode NoiseControlMode, cx, cy, r float64, circleFill, iconColor colorRGB) {
	u := r / 22.0
	dimArcColor := lerpColor(circleFill, iconColor, 0.38)
	arcHalfSpan := 115.0 * math.Pi / 180.0

	x0 := int(math.Floor(cx - r))
	x1 := int(math.Ceil(cx + r))
	y0 := int(math.Floor(cy - r))
	y1 := int(math.Ceil(cy + r))

	for y := y0; y <= y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x <= x1; x++ {
			px := float64(x) + 0.5

			// Clip icon anti-aliasing cleanly inside the circle.
			if sdCircle(px, py, cx, cy, r) > 1.0 {
				continue
			}

			switch mode {
			case ModeOff:
				dArc := sdTopArc(px, py, cx, cy-2.5*u, 8.8*u, 0.68*u, arcHalfSpan)
				if a := sdfAlpha(dArc); a > 0 {
					blendPixelBGRA(buf, x, y, dimArcColor, a)
				}
				dPerson := drawPersonSDF(px, py, cx, cy, u)
				if a := sdfAlpha(dPerson); a > 0 {
					blendPixelBGRA(buf, x, y, iconColor, a)
				}

			case ModeAmbient:
				dPerson := drawPersonSDF(px, py, cx, cy, u)
				dDots := math.Inf(1)
				const numDots = 9
				for k := 0; k < numDots; k++ {
					deg := -200.0 + float64(k)*27.5
					rad := deg * math.Pi / 180.0
					dx := cx + 9.4*u*math.Cos(rad)
					dy := (cy - 2.5*u) + 9.4*u*math.Sin(rad)
					dDots = math.Min(dDots, sdCircle(px, py, dx, dy, 1.10*u))
				}
				if a := sdfAlpha(math.Min(dPerson, dDots)); a > 0 {
					blendPixelBGRA(buf, x, y, iconColor, a)
				}

			case ModeAdaptive:
				head := sdCircle(px, py, cx-1.0*u, cy-5.5*u, 4.3*u)
				dBase := smax(sdEllipseApprox(px, py, cx-1.0*u, cy+10.6*u, 9.4*u, 8.4*u), py-(cy+10.2*u), 2.0*u)
				cutout := sdRoundBox(px, py, cx+6.0*u, cy+12.0*u, 8.6*u, 8.6*u, 2.8*u)
				shoulder := smax(dBase, -cutout, 1.2*u)
				shoulder = smax(shoulder, px-(cx+0.6*u), 1.5*u)

				yMid := cy + 7.2*u
				rBar := 0.85 * u
				b1 := sdSegment(px, py, cx-0.5*u, yMid-2.2*u, cx-0.5*u, yMid+2.2*u, rBar)
				b2 := sdSegment(px, py, cx+2.8*u, yMid-4.2*u, cx+2.8*u, yMid+4.2*u, rBar)
				b3 := sdSegment(px, py, cx+6.1*u, yMid-2.2*u, cx+6.1*u, yMid+2.2*u, rBar)
				b4 := sdSegment(px, py, cx+9.4*u, yMid-2.9*u, cx+9.4*u, yMid+2.9*u, rBar)
				bars := math.Min(math.Min(b1, b2), math.Min(b3, b4))

				d := math.Min(head, math.Min(shoulder, bars))
				if a := sdfAlpha(d); a > 0 {
					blendPixelBGRA(buf, x, y, iconColor, a)
				}

			case ModeANC:
				dArc := sdTopArc(px, py, cx, cy-2.5*u, 8.8*u, 1.10*u, arcHalfSpan)
				dPerson := drawPersonSDF(px, py, cx, cy, u)
				if a := sdfAlpha(math.Min(dArc, dPerson)); a > 0 {
					blendPixelBGRA(buf, x, y, iconColor, a)
				}
			}
		}
	}
}

// renderWidgetBGRA renders the anti-aliased Samsung One UI dark-mode widget background,
// status indicator dot, optional Connect pill button, connecting track, mode circles,
// and mode icons as a top-down 32-bit BGRA bitmap (winWidth x winHeight).
func renderWidgetBGRA(st renderState) []byte {
	buf := make([]byte, winWidth*winHeight*4)
	for i := 0; i < winWidth*winHeight; i++ {
		idx := i * 4
		buf[idx+0] = colCardBg.B
		buf[idx+1] = colCardBg.G
		buf[idx+2] = colCardBg.R
		buf[idx+3] = 255
	}

	// Status dot in top header bar.
	dotColor := colDotDisconnected
	if st.Connected {
		dotColor = colDotConnected
	}
	for y := int(statusDotY - statusDotRadius - 2); y <= int(statusDotY+statusDotRadius+2); y++ {
		py := float64(y) + 0.5
		for x := int(statusDotX - statusDotRadius - 2); x <= int(statusDotX+statusDotRadius+2); x++ {
			px := float64(x) + 0.5
			if a := sdfAlpha(sdCircle(px, py, statusDotX, statusDotY, statusDotRadius)); a > 0 {
				blendPixelBGRA(buf, x, y, dotColor, a)
			}
		}
	}

	// Connect pill button when disconnected.
	if !st.Connected {
		btnColor := colConnectBg
		if st.Connecting {
			btnColor = colConnectDisabledBg
		} else if st.HoverConnect {
			btnColor = colConnectBgHover
		}
		bcx := float64(connectBtnRect.Left+connectBtnRect.Right) * 0.5
		bcy := float64(connectBtnRect.Top+connectBtnRect.Bottom) * 0.5
		bhx := float64(connectBtnRect.Right-connectBtnRect.Left) * 0.5
		bhy := float64(connectBtnRect.Bottom-connectBtnRect.Top) * 0.5
		br := bhy
		for y := int(connectBtnRect.Top) - 2; y <= int(connectBtnRect.Bottom)+2; y++ {
			py := float64(y) + 0.5
			for x := int(connectBtnRect.Left) - 2; x <= int(connectBtnRect.Right)+2; x++ {
				px := float64(x) + 0.5
				if a := sdfAlpha(sdRoundBox(px, py, bcx, bcy, bhx, bhy, br)); a > 0 {
					blendPixelBGRA(buf, x, y, btnColor, a)
				}
			}
		}
	}

	// Horizontal connecting track drawn behind the 4 mode circles.
	firstX := float64(tiles[0].CenterX)
	lastX := float64(tiles[len(tiles)-1].CenterX)
	tcx := (firstX + lastX) * 0.5
	thx := (lastX - firstX) * 0.5
	tcy := float64(circleCY)
	thy := float64(trackHalfH)
	for y := circleCY - trackHalfH - 2; y <= circleCY+trackHalfH+2; y++ {
		py := float64(y) + 0.5
		for x := int(firstX) - 2; x <= int(lastX)+2; x++ {
			px := float64(x) + 0.5
			if a := sdfAlpha(sdRoundBox(px, py, tcx, tcy, thx, thy, 0)); a > 0 {
				blendPixelBGRA(buf, x, y, colTrack, a)
			}
		}
	}

	// Draw 4 mode circles and icons.
	r := float64(circleRadius)
	cy := float64(circleCY)
	for i, t := range tiles {
		isActive := st.CurrentMode == t.Mode
		isHover := i == st.HoverIdx

		circleFill := colCircleInactive
		iconColor := colIconInactive
		if isActive {
			circleFill = colCircleActive
			iconColor = colIconActive
			if isHover {
				circleFill = colCircleActiveHover
			}
		} else if isHover {
			circleFill = colCircleInactiveHover
			iconColor = colIconInactiveHover
		}

		cx := float64(t.CenterX)
		for y := circleCY - circleRadius - 2; y <= circleCY+circleRadius+2; y++ {
			py := float64(y) + 0.5
			for x := int(t.CenterX) - circleRadius - 2; x <= int(t.CenterX)+circleRadius+2; x++ {
				px := float64(x) + 0.5
				if a := sdfAlpha(sdCircle(px, py, cx, cy, r)); a > 0 {
					blendPixelBGRA(buf, x, y, circleFill, a)
				}
			}
		}

		drawModeIconBGRA(buf, t.Mode, cx, cy, r, circleFill, iconColor)
	}

	return buf
}
