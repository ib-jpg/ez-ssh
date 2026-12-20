package ssh

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMouseTrackerDECSETAndSplitChunks(t *testing.T) {
	var tr MouseTracker

	// Split across chunks: CSI ? 1002 ; 1006 ; 1049 h
	tr.Feed([]byte("\x1b[?10"))
	if tr.MouseMode() != 0 {
		t.Fatalf("premature MouseMode = %d", tr.MouseMode())
	}
	tr.Feed([]byte("02;1006;1049h"))
	if tr.MouseMode() != 1002 {
		t.Fatalf("MouseMode = %d, want 1002", tr.MouseMode())
	}
	if !tr.IsSGR() {
		t.Fatal("expected IsSGR() = true")
	}
	if !tr.IsAltScreen() {
		t.Fatal("expected IsAltScreen() = true")
	}

	// OSC title containing "?1000l" must NOT disable mouse mode.
	tr.Feed([]byte("\x1b]0;fake \x1b[?1002l title\x07"))
	if tr.MouseMode() != 1002 {
		t.Fatalf("OSC string polluted MouseMode = %d", tr.MouseMode())
	}

	// Soft reset (DECSTR) clears mouse & alt-screen modes.
	tr.Feed([]byte("\x1b[!p"))
	if tr.MouseMode() != 0 || tr.IsSGR() || tr.IsAltScreen() {
		t.Fatalf("expected DECSTR reset, got mode=%d sgr=%v alt=%v", tr.MouseMode(), tr.IsSGR(), tr.IsAltScreen())
	}

	// Hard reset (RIS) clears active mode too.
	tr.Feed([]byte("\x1b[?1003;1006h"))
	if tr.MouseMode() != 1003 {
		t.Fatalf("MouseMode = %d, want 1003", tr.MouseMode())
	}
	tr.Feed([]byte("\x1bc"))
	if tr.MouseMode() != 0 || tr.IsSGR() {
		t.Fatalf("expected RIS reset, got mode=%d sgr=%v", tr.MouseMode(), tr.IsSGR())
	}
}

func TestMouseTrackerEncodeSGRAndLegacy(t *testing.T) {
	var tr MouseTracker
	tr.Feed([]byte("\x1b[?1002;1006h"))

	// Press left at (10, 5) -> 1-based (11, 6)
	got := string(tr.EncodeMouse(tea.MouseMsg{X: 10, Y: 5, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}, 300, 100))
	if got != "\x1b[<0;11;6M" {
		t.Fatalf("SGR press = %q, want %q", got, "\x1b[<0;11;6M")
	}

	// High coordinate > 223 works cleanly in SGR mode
	got = string(tr.EncodeMouse(tea.MouseMsg{X: 250, Y: 40, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft}, 300, 100))
	if got != "\x1b[<0;251;41m" {
		t.Fatalf("SGR release = %q, want %q", got, "\x1b[<0;251;41m")
	}

	// Drag motion adds +32 bit
	got = string(tr.EncodeMouse(tea.MouseMsg{X: 12, Y: 6, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}, 300, 100))
	if got != "\x1b[<32;13;7M" {
		t.Fatalf("SGR motion = %q, want %q", got, "\x1b[<32;13;7M")
	}

	// Wheel up
	got = string(tr.EncodeMouse(tea.MouseMsg{X: 3, Y: 4, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp}, 80, 24))
	if got != "\x1b[<64;4;5M" {
		t.Fatalf("SGR wheel up = %q, want %q", got, "\x1b[<64;4;5M")
	}

	// Disable SGR, keep 1000 normal mode -> legacy X10 encoding
	tr.Feed([]byte("\x1b[?1006l\x1b[?1002l\x1b[?1000h"))
	seq := tr.EncodeMouse(tea.MouseMsg{X: 0, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}, 80, 24)
	want := []byte{0x1b, '[', 'M', 32, 33, 33}
	if string(seq) != string(want) {
		t.Fatalf("X10 press = %v, want %v", seq, want)
	}
	// Release in legacy mode sends button 3
	seq = tr.EncodeMouse(tea.MouseMsg{X: 0, Y: 0, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft}, 80, 24)
	want = []byte{0x1b, '[', 'M', 35, 33, 33}
	if string(seq) != string(want) {
		t.Fatalf("X10 release = %v, want %v", seq, want)
	}
	// Motion ignored in 1000 normal mode
	if m := tr.EncodeMouse(tea.MouseMsg{X: 1, Y: 1, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}, 80, 24); m != nil {
		t.Fatalf("expected motion ignored in 1000 mode, got %v", m)
	}
}

func TestGlobalSelectionStreamLineRanges(t *testing.T) {
	// Drag backwards across 3 lines: from (10, 5) up to (3, 3)
	sel := GlobalSelection{Active: true, AnchorX: 10, AnchorL: 5, EndX: 3, EndL: 3}

	x0, x1, hit := sel.lineRange(2, 80, 10)
	if hit {
		t.Fatalf("line 2 should not be selected (%d..%d)", x0, x1)
	}
	x0, x1, hit = sel.lineRange(3, 80, 10)
	if !hit || x0 != 3 || x1 != 79 {
		t.Fatalf("line 3 = (%d..%d, %v), want (3..79, true)", x0, x1, hit)
	}
	x0, x1, hit = sel.lineRange(4, 80, 10)
	if !hit || x0 != 0 || x1 != 79 {
		t.Fatalf("line 4 = (%d..%d, %v), want (0..79, true)", x0, x1, hit)
	}
	x0, x1, hit = sel.lineRange(5, 80, 10)
	if !hit || x0 != 0 || x1 != 10 {
		t.Fatalf("line 5 = (%d..%d, %v), want (0..10, true)", x0, x1, hit)
	}
}
