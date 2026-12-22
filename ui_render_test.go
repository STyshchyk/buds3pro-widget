package main

import "testing"

func pixelAt(buf []byte, x, y int) colorRGB {
	idx := (y*winWidth + x) * 4
	return colorRGB{R: buf[idx+2], G: buf[idx+1], B: buf[idx+0]}
}

func TestTilesOrderAndLabels(t *testing.T) {
	want := []struct {
		mode  NoiseControlMode
		label string
		tray  string
		key   string
	}{
		{ModeOff, "Вимкнено", "Вимкнено", "1"},
		{ModeAmbient, "Звуковий фон", "Звуковий фон", "2"},
		{ModeAdaptive, "Адаптивний", "Адаптивний", "3"},
		{ModeANC, "Активне\nшумопоглинання", "Активне шумопоглинання", "4"},
	}

	if len(tiles) != len(want) {
		t.Fatalf("expected %d tiles, got %d", len(want), len(tiles))
	}
	for i, w := range want {
		got := tiles[i]
		if got.Mode != w.mode {
			t.Errorf("tile %d mode: got %v, want %v", i, got.Mode, w.mode)
		}
		if got.Label != w.label {
			t.Errorf("tile %d label: got %q, want %q", i, got.Label, w.label)
		}
		if got.Key != w.key {
			t.Errorf("tile %d key: got %q, want %q", i, got.Key, w.key)
		}
		if ml := modeLabel(w.mode); ml != w.tray {
			t.Errorf("modeLabel(%v): got %q, want %q", w.mode, ml, w.tray)
		}
	}
	if ml := modeLabel(ModeUnknown); ml != "Невідомо" {
		t.Errorf("modeLabel(ModeUnknown): got %q, want %q", ml, "Невідомо")
	}
}

func TestLayoutAndHitTesting(t *testing.T) {
	computeTileRects()
	wantCX := []int32{74, 198, 322, 446}
	for i, cx := range wantCX {
		if tiles[i].CenterX != cx {
			t.Errorf("tile %d CenterX: got %d, want %d", i, tiles[i].CenterX, cx)
		}
		if got := hitTestTile(cx, circleCY); got != i {
			t.Errorf("hitTestTile(circle %d center): got %d, want %d", i, got, i)
		}
		if got := hitTestTile(cx, tiles[i].LabelRect.Top+10); got != i {
			t.Errorf("hitTestTile(label %d): got %d, want %d", i, got, i)
		}
		if i > 0 && tiles[i-1].Rect.Right >= tiles[i].Rect.Left {
			t.Errorf("tiles %d and %d overlap: %d >= %d", i-1, i, tiles[i-1].Rect.Right, tiles[i].Rect.Left)
		}
	}

	if got := hitTestTile(5, circleCY); got != -1 {
		t.Errorf("hitTestTile(outside left): got %d, want -1", got)
	}
	if got := hitTestTile(wantCX[0], 10); got != -1 {
		t.Errorf("hitTestTile(header): got %d, want -1", got)
	}
	if got := hitTestTile(wantCX[0], winHeight-1); got != -1 {
		t.Errorf("hitTestTile(below bottom): got %d, want -1", got)
	}

	bcx := (connectBtnRect.Left + connectBtnRect.Right) / 2
	bcy := (connectBtnRect.Top + connectBtnRect.Bottom) / 2
	if !hitTestConnect(bcx, bcy) {
		t.Errorf("expected hitTestConnect(%d, %d) to be true", bcx, bcy)
	}
	if hitTestConnect(10, 10) {
		t.Errorf("expected hitTestConnect(10, 10) to be false")
	}
}

func TestRenderWidgetBGRA(t *testing.T) {
	cases := []struct {
		name string
		st   renderState
	}{
		{
			name: "connected_ambient_active",
			st:   renderState{Connected: true, CurrentMode: ModeAmbient, HoverIdx: -1},
		},
		{
			name: "connected_off_active",
			st:   renderState{Connected: true, CurrentMode: ModeOff, HoverIdx: -1},
		},
		{
			name: "disconnected_anc_active_connect_btn",
			st:   renderState{Connected: false, CurrentMode: ModeANC, HoverIdx: -1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := renderWidgetBGRA(tc.st)
			if wantLen := winWidth * winHeight * 4; len(buf) != wantLen {
				t.Fatalf("buffer length: got %d, want %d", len(buf), wantLen)
			}

			// Background pixel
			if bg := pixelAt(buf, 4, winHeight-4); bg != colCardBg {
				t.Errorf("background pixel: got %+v, want %+v", bg, colCardBg)
			}

			// Status dot color
			wantDot := colDotDisconnected
			if tc.st.Connected {
				wantDot = colDotConnected
			}
			if dot := pixelAt(buf, int(statusDotX), int(statusDotY)); dot != wantDot {
				t.Errorf("status dot: got %+v, want %+v", dot, wantDot)
			}

			// Connect button visibility
			btnX := int((connectBtnRect.Left + connectBtnRect.Right) / 2)
			btnY := int((connectBtnRect.Top + connectBtnRect.Bottom) / 2)
			wantBtn := colCardBg
			if !tc.st.Connected {
				wantBtn = colConnectBg
			}
			if gotBtn := pixelAt(buf, btnX, btnY); gotBtn != wantBtn {
				t.Errorf("connect button center: got %+v, want %+v", gotBtn, wantBtn)
			}

			// Connecting track pixel between circle 0 and circle 1
			midX := int((tiles[0].CenterX + tiles[1].CenterX) / 2)
			if trk := pixelAt(buf, midX, circleCY); trk != colTrack {
				t.Errorf("track pixel at (%d,%d): got %+v, want %+v", midX, circleCY, trk, colTrack)
			}

			// Check circle fill tint and icon pixel presence inside each circle
			for i, tile := range tiles {
				isActive := tc.st.CurrentMode == tile.Mode
				wantFill := colCircleInactive
				if isActive {
					wantFill = colCircleActive
				}
				fillPx := pixelAt(buf, int(tile.CenterX)-20, circleCY-12)
				if fillPx != wantFill {
					t.Errorf("tile %d circle fill: got %+v, want %+v", i, fillPx, wantFill)
				}
				if isActive && !(fillPx.B > fillPx.R+20) {
					t.Errorf("active tile %d fill should be blue-tinted, got %+v", i, fillPx)
				}

				hasIconPx := false
				for y := circleCY - 16; y <= circleCY+16; y++ {
					for x := int(tile.CenterX) - 16; x <= int(tile.CenterX)+16; x++ {
						p := pixelAt(buf, x, y)
						if p != wantFill {
							hasIconPx = true
							break
						}
					}
					if hasIconPx {
						break
					}
				}
				if !hasIconPx {
					t.Errorf("tile %d has no icon pixels drawn inside circle", i)
				}
			}
		})
	}
}
