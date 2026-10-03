package main

import (
	"strings"
	"testing"
)

func TestFramePaintStrategies(t *testing.T) {
	for _, mode := range []int{0, 1, 2} {
		t.Run(paintModeName(mode), func(t *testing.T) {
			d := newDemo(30)
			d.width, d.height = minimumWidth, minimumHeight
			d.paintMode = mode
			frame := string(d.frame())
			if !strings.Contains(frame, "\x1b[48;2;0;0;139m") {
				t.Fatal("frame does not paint the dark-blue outside")
			}
			if !strings.Contains(frame, "\x1b[48;2;211;211;211m") {
				t.Fatal("frame does not paint the light-gray area")
			}
			if !strings.Contains(frame, "FPS target 30") || !strings.Contains(frame, "measured") || !strings.Contains(frame, "avg") || !strings.Contains(frame, "q quit") {
				t.Fatal("frame does not include timing and hotkey HUD")
			}
		})
	}
}

func TestBackgroundClearOnlyPaintsArea(t *testing.T) {
	d := newDemo(30)
	d.width, d.height = minimumWidth+16, minimumHeight+6
	d.background = 1
	frame := string(d.frame())
	if !strings.Contains(frame, "\x1b[48;2;0;0;139m\x1b[2J") {
		t.Fatal("background-plus-clear strategy does not set blue background and clear")
	}
	if !strings.Contains(frame, cursor(4, 9)+"\x1b[48;2;211;211;211m") {
		t.Fatal("clear strategy does not paint the centered area")
	}
	if strings.Contains(frame, cursor(1, 1)) {
		t.Fatal("clear strategy unexpectedly paints the outside row")
	}
}

func TestHUDExplainsPartialRepaintWhenClearIsOff(t *testing.T) {
	d := newDemo(30)
	d.width, d.height = minimumWidth+16, minimumHeight+6
	d.background = 1
	d.clearEach = false
	if !strings.Contains(string(d.frame()), "outside retains previous contents") {
		t.Fatal("HUD does not explain partial repaint behavior when clear is disabled")
	}
}

func TestResizeAndAreaControls(t *testing.T) {
	d := newDemo(30)
	d.width, d.height = minimumWidth+16, minimumHeight+6
	d.key('+')
	if d.areaWidth != minimumWidth+16 || d.areaHeight != minimumHeight+6 {
		t.Fatalf("grow area = %dx%d", d.areaWidth, d.areaHeight)
	}
	d.key('-')
	if d.areaWidth != minimumWidth || d.areaHeight != minimumHeight {
		t.Fatalf("shrink area = %dx%d", d.areaWidth, d.areaHeight)
	}
	d.key('p')
	d.key('b')
	d.key('c')
	if d.paintMode != 1 || d.background != 1 || d.clearEach {
		t.Fatalf("mode controls not applied: paint=%d background=%d clear=%t", d.paintMode, d.background, d.clearEach)
	}
}
