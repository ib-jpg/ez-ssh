package ssh

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

type ansiParseState uint8

const (
	ansiGround ansiParseState = iota
	ansiEsc
	ansiCSI
	ansiString    // OSC / DCS / APC / PM string payload
	ansiStringEsc // saw ESC inside string, waiting for '\'
)

// MouseTracker incrementally parses terminal output bytes to track DECSET/DECRST
// mouse tracking modes, alternate screen mode, and SGR extended mouse encoding.
// It uses fixed-size storage with zero heap allocations on Feed.
type MouseTracker struct {
	state ansiParseState
	param [64]byte
	pLen  int

	mouseNormal bool // ?1000
	mouseButton bool // ?1002
	mouseAny    bool // ?1003
	mouseSGR    bool // ?1006
	altScreen   bool // ?47 / ?1047 / ?1049
}

// MouseMode returns the highest active XTerm mouse tracking mode
// (0 = disabled, 1000 = normal, 1002 = button-event, 1003 = any-event).
func (t *MouseTracker) MouseMode() int {
	switch {
	case t.mouseAny:
		return 1003
	case t.mouseButton:
		return 1002
	case t.mouseNormal:
		return 1000
	default:
		return 0
	}
}

// IsSGR reports whether SGR extended mouse encoding (?1006) is active.
func (t *MouseTracker) IsSGR() bool {
	return t.mouseSGR
}

// IsAltScreen reports whether an alternate screen mode (?47/?1047/?1049) is active.
func (t *MouseTracker) IsAltScreen() bool {
	return t.altScreen
}

// Reset clears all tracked mouse and alt-screen modes (e.g. on RIS/DECSTR).
func (t *MouseTracker) Reset() {
	t.mouseNormal = false
	t.mouseButton = false
	t.mouseAny = false
	t.mouseSGR = false
	t.altScreen = false
}

// Feed updates tracked modes from a raw chunk of remote PTY output.
func (t *MouseTracker) Feed(data []byte) {
	for _, b := range data {
		switch t.state {
		case ansiGround:
			if b == 0x1b {
				t.state = ansiEsc
			}

		case ansiEsc:
			switch b {
			case '[':
				t.state = ansiCSI
				t.pLen = 0
			case ']', 'P', '_', '^', 'X':
				t.state = ansiString
			case 'c':
				// RIS (Full Reset)
				t.Reset()
				t.state = ansiGround
			case 0x1b:
				t.state = ansiEsc
			default:
				t.state = ansiGround
			}

		case ansiString:
			switch b {
			case 0x07, 0x18, 0x1a: // BEL, CAN, SUB
				t.state = ansiGround
			case 0x1b:
				t.state = ansiStringEsc
			}

		case ansiStringEsc:
			if b == '\\' {
				t.state = ansiGround
			} else if b == 0x1b {
				t.state = ansiStringEsc
			} else {
				t.state = ansiString
			}

		case ansiCSI:
			switch {
			case b == 0x18 || b == 0x1a: // CAN, SUB
				t.state = ansiGround
				t.pLen = 0
			case b == 0x1b:
				t.state = ansiEsc
				t.pLen = 0
			case b >= 0x20 && b <= 0x3f:
				if t.pLen < len(t.param) {
					t.param[t.pLen] = b
					t.pLen++
				}
			case b >= 0x40 && b <= 0x7e:
				t.handleCSI(t.param[:t.pLen], b)
				t.state = ansiGround
				t.pLen = 0
			default:
				// Ignore control bytes inside CSI safely.
			}
		}
	}
}

func (t *MouseTracker) handleCSI(params []byte, final byte) {
	if len(params) == 0 {
		return
	}
	// Soft terminal reset: CSI ! p
	if final == 'p' && len(params) == 1 && params[0] == '!' {
		t.Reset()
		return
	}
	// Private DEC modes: CSI ? Ps ; Ps ... h/l
	if params[0] != '?' || (final != 'h' && final != 'l') {
		return
	}
	enable := final == 'h'
	num := 0
	hasDigit := false
	apply := func() {
		if !hasDigit {
			return
		}
		switch num {
		case 1000:
			t.mouseNormal = enable
		case 1002:
			t.mouseButton = enable
		case 1003:
			t.mouseAny = enable
		case 1006:
			t.mouseSGR = enable
		case 47, 1047, 1049:
			t.altScreen = enable
		}
		num = 0
		hasDigit = false
	}

	for _, c := range params[1:] {
		if c >= '0' && c <= '9' {
			hasDigit = true
			if num < 100000 {
				num = num*10 + int(c-'0')
			}
		} else if c == ';' {
			apply()
		}
	}
	apply()
}

// EncodeMouse encodes a Bubble Tea mouse event into the escape sequence expected
// by the remote PTY according to active mouse tracking & SGR mode.
// Returns nil if mouse tracking is disabled or the event should be ignored.
func (t *MouseTracker) EncodeMouse(msg tea.MouseMsg, cols, rows int) []byte {
	mode := t.MouseMode()
	if mode == 0 || cols <= 0 || rows <= 0 {
		return nil
	}

	x := msg.X + 1
	y := msg.Y + 1
	if x < 1 {
		x = 1
	} else if x > cols {
		x = cols
	}
	if y < 1 {
		y = 1
	} else if y > rows {
		y = rows
	}

	mods := 0
	if msg.Shift {
		mods |= 4
	}
	if msg.Alt {
		mods |= 8
	}
	if msg.Ctrl {
		mods |= 16
	}

	// Wheel events
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if msg.Action == tea.MouseActionRelease {
			return nil
		}
		return t.encodeSeq(64|mods, x, y, false)
	case tea.MouseButtonWheelDown:
		if msg.Action == tea.MouseActionRelease {
			return nil
		}
		return t.encodeSeq(65|mods, x, y, false)
	case tea.MouseButtonWheelLeft:
		if msg.Action == tea.MouseActionRelease {
			return nil
		}
		return t.encodeSeq(66|mods, x, y, false)
	case tea.MouseButtonWheelRight:
		if msg.Action == tea.MouseActionRelease {
			return nil
		}
		return t.encodeSeq(67|mods, x, y, false)
	}

	btn := -1
	switch msg.Button {
	case tea.MouseButtonLeft:
		btn = 0
	case tea.MouseButtonMiddle:
		btn = 1
	case tea.MouseButtonRight:
		btn = 2
	}

	switch msg.Action {
	case tea.MouseActionPress:
		if btn < 0 {
			return nil
		}
		return t.encodeSeq(btn|mods, x, y, false)

	case tea.MouseActionRelease:
		if t.mouseSGR {
			if btn < 0 {
				btn = 0
			}
			return t.encodeSeq(btn|mods, x, y, true)
		}
		return t.encodeSeq(3|mods, x, y, true)

	case tea.MouseActionMotion:
		if mode < 1002 {
			return nil
		}
		if mode == 1002 && btn < 0 {
			return nil
		}
		cb := 32 | mods
		if btn >= 0 {
			cb |= btn
		} else {
			cb |= 3
		}
		return t.encodeSeq(cb, x, y, false)
	}
	return nil
}

func (t *MouseTracker) encodeSeq(cb, x, y int, release bool) []byte {
	if t.mouseSGR {
		buf := make([]byte, 0, 24)
		buf = append(buf, 0x1b, '[', '<')
		buf = strconv.AppendInt(buf, int64(cb), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(x), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(y), 10)
		if release {
			buf = append(buf, 'm')
		} else {
			buf = append(buf, 'M')
		}
		return buf
	}

	if x > 223 {
		x = 223
	}
	if y > 223 {
		y = 223
	}
	return []byte{
		0x1b, '[', 'M',
		byte(cb + 32),
		byte(x + 32),
		byte(y + 32),
	}
}
