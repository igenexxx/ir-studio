package input

import "encoding/binary"

// KeyEvent is one key press: its shortcut action plus the printable character
// it types. Either may be zero: Fn+F is KeyUp with no Char, while W has a Char
// but no shortcut. Screens with a text field use Char; all others use Action.
type KeyEvent struct {
	Action KeyAction
	Char   byte
}

const (
	codeLeftShift  uint16 = 42
	codeRightShift uint16 = 54
	codeCapsLock   uint16 = 58
)

// baseChars maps unmodified keycodes to {plain, shifted} US-layout characters.
var baseChars = map[uint16][2]byte{
	2: {'1', '!'}, 3: {'2', '@'}, 4: {'3', '#'}, 5: {'4', '$'}, 6: {'5', '%'},
	7: {'6', '^'}, 8: {'7', '&'}, 9: {'8', '*'}, 10: {'9', '('}, 11: {'0', ')'},
	16: {'q', 'Q'}, 17: {'w', 'W'}, 18: {'e', 'E'}, 19: {'r', 'R'}, 20: {'t', 'T'},
	21: {'y', 'Y'}, 22: {'u', 'U'}, 23: {'i', 'I'}, 24: {'o', 'O'}, 25: {'p', 'P'},
	30: {'a', 'A'}, 31: {'s', 'S'}, 32: {'d', 'D'}, 33: {'f', 'F'}, 34: {'g', 'G'},
	35: {'h', 'H'}, 36: {'j', 'J'}, 37: {'k', 'K'}, 38: {'l', 'L'},
	44: {'z', 'Z'}, 45: {'x', 'X'}, 46: {'c', 'C'}, 47: {'v', 'V'}, 48: {'b', 'B'},
	49: {'n', 'N'}, 50: {'m', 'M'}, 57: {' ', ' '},
}

// symChars maps the keycodes emitted by the CardputerZero Sym layer. The driver
// repurposes unrelated keycodes for symbols, so these are NOT the US-layout
// meanings. Source: m5stack-linux-dtoverlays tca8418_keypad_m5stack_keymap.map,
// which lists the current keycode and the one used by earlier overlays.
var symChars = map[uint16]byte{
	// Current overlays.
	26: '!', 27: '@', 39: '#', 40: '$', 41: '%', 43: '^', 51: '&', 52: '*',
	53: '(', 94: ')', 55: '~', 69: '`', 70: '_', 71: '-', 72: '+', 73: '=',
	74: '[', 75: ']', 76: '{', 77: '}', 79: ';', 80: ':', 81: '\'', 82: '"',
	83: '<', 85: '>', 86: '\\', 89: '|', 90: ',', 91: '.', 92: '/', 93: '?',
	// Earlier overlays.
	0xb7: '!', 0xb8: '@', 0xb9: '#', 0xba: '$', 0xbb: '%', 0xbc: '^', 0xbd: '&',
	0xbe: '*', 0xbf: '(', 0xc0: ')', 0xc1: '~', 0xc2: '`', 0xc3: '+', 0xc4: '-',
	0xc5: '/', 0xc6: '\\', 0xc7: '{', 0xc8: '}', 0xc9: '[', 0xca: ']', 0xd1: '=',
	0xd2: ':', 0xd3: ';', 0xd4: '_', 0xd5: '?', 0xd6: '<', 0xd7: '>', 0xd8: '\'',
	0xd9: '"', 0xe7: ',', 0xe8: '.', 0xe9: '|',
}

// Decoder turns raw evdev events from one keyboard into KeyEvents, tracking
// Shift. The driver holds Shift down for its own one-shot and lock modes, so
// following press/release is enough to support them.
type Decoder struct {
	shift bool
	caps  bool
}

// Decode consumes one 24-byte Linux input_event. It reports false for events
// that neither trigger a shortcut nor type a character.
func (d *Decoder) Decode(buf []byte) (KeyEvent, bool) {
	if len(buf) < evdevEventSize || binary.LittleEndian.Uint16(buf[16:18]) != evKey {
		return KeyEvent{}, false
	}
	code := binary.LittleEndian.Uint16(buf[18:20])
	val := int32(binary.LittleEndian.Uint32(buf[20:24]))
	switch code {
	case codeLeftShift, codeRightShift:
		d.shift = val != 0
		return KeyEvent{}, false
	case codeCapsLock:
		if val == keyValPress {
			d.caps = !d.caps
		}
		return KeyEvent{}, false
	}
	if val != keyValPress && val != keyValRepeat {
		return KeyEvent{}, false
	}
	ev := KeyEvent{Action: MapLinuxKeyCode(code), Char: d.char(code)}
	return ev, ev != KeyEvent{}
}

func (d *Decoder) char(code uint16) byte {
	pair, ok := baseChars[code]
	if !ok {
		return symChars[code]
	}
	upper := d.shift
	if pair[0] >= 'a' && pair[0] <= 'z' {
		upper = d.shift != d.caps
	}
	if upper {
		return pair[1]
	}
	return pair[0]
}
