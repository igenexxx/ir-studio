package input

import (
	"encoding/binary"
	"testing"
)

func TestMapLinuxKeyCode(t *testing.T) {
	cases := []struct {
		name string
		code uint16
		want KeyAction
	}{
		{"esc", codeEsc, KeyEsc},
		{"q", codeQ, KeyQ},
		{"tab", codeTab, KeyTab},
		{"key9_tab", code9, KeyTab},
		{"key0_tab", code0, KeyTab},
		{"enter", codeEnter, KeyEnter},
		{"space", codeSpace, KeySpace},
		{"up", codeUp, KeyUp},
		{"f_up", codeF, KeyUp},
		{"down", codeDown, KeyDown},
		{"x_down", codeX, KeyDown},
		{"left", codeLeft, KeyLeft},
		{"z_left", codeZ, KeyLeft},
		{"right", codeRight, KeyRight},
		{"c_right", codeC, KeyRight},
		{"soft4", code4, KeySoft4},
		{"soft5", code5, KeySoft5},
		{"soft6", code6, KeySoft6},
		{"soft7", code7, KeySoft7},
		{"soft8", code8, KeySoft8},
		{"r_rank", codeR, KeyR},
		{"h_help", codeH, KeyH},
		{"del", codeDelete, KeyDel},
		{"backspace", codeBackspace, KeyDel},
		{"key1_mark", code1, Key1},
		{"d_mark", codeD, Key1},
		{"unknown", 999, KeyNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MapLinuxKeyCode(tc.code); got != tc.want {
				t.Fatalf("MapLinuxKeyCode(%d) = %v, want %v", tc.code, got, tc.want)
			}
		})
	}
}

func TestDecoderActions(t *testing.T) {
	makeEvt := func(evType, code uint16, val int32) []byte {
		buf := make([]byte, evdevEventSize)
		binary.LittleEndian.PutUint16(buf[16:18], evType)
		binary.LittleEndian.PutUint16(buf[18:20], code)
		binary.LittleEndian.PutUint32(buf[20:24], uint32(val))
		return buf
	}
	cases := []struct {
		name   string
		buf    []byte
		want   KeyAction
		wantOK bool
	}{
		{"press_enter", makeEvt(evKey, codeEnter, keyValPress), KeyEnter, true},
		{"repeat_down", makeEvt(evKey, codeX, keyValRepeat), KeyDown, true},
		{"release_ignored", makeEvt(evKey, codeEnter, 0), KeyNone, false},
		{"non_key_ignored", makeEvt(0x00, codeEnter, keyValPress), KeyNone, false},
		{"unmapped_key", makeEvt(evKey, 250, keyValPress), KeyNone, false},
		{"short_buffer", make([]byte, 8), KeyNone, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var dec Decoder
			got, ok := dec.Decode(tc.buf)
			if got.Action != tc.want || ok != tc.wantOK {
				t.Fatalf("Decode = (%v, %v), want (%v, %v)", got.Action, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestMockReader(t *testing.T) {
	mr := NewMockReader()
	mr.Send(KeyTab)
	mr.Send(KeySoft4)
	if got := <-mr.Events(); got.Action != KeyTab {
		t.Fatalf("got %v, want KeyTab", got)
	}
	if got := <-mr.Events(); got.Action != KeySoft4 {
		t.Fatalf("got %v, want KeySoft4", got)
	}
	if err := mr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Double close must be safe.
	if err := mr.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestDecoderText(t *testing.T) {
	const press, release = keyValPress, int32(0)
	type key struct {
		code uint16
		val  int32
	}
	tap := func(codes ...uint16) []key {
		var out []key
		for _, c := range codes {
			out = append(out, key{c, press}, key{c, release})
		}
		return out
	}
	shifted := func(code uint16) []key {
		return []key{{codeLeftShift, press}, {code, press}, {code, release}, {codeLeftShift, release}}
	}
	cases := []struct {
		name string
		keys []key
		want string
	}{
		{"shortcut letters and digits type", tap(codeH, codeQ, codeF, code4, code0, codeSpace), "hqf40 "},
		{"letters without shortcut", tap(17, 24, 50), "wom"},
		{"shift applies to one key only", append(shifted(47), tap(24, 38)...), "Vol"},
		{"caps lock", append(tap(codeCapsLock), tap(47, code4)...), "V4"},
		{"sym layer, current overlay", tap(72, 71, 70), "+-_"},
		{"sym layer, earlier overlay", tap(0xc3, 0xc4, 0xd4), "+-_"},
		{"arrows, enter, esc and backspace type nothing", tap(codeUp, codeLeft, codeEnter, codeEsc, codeBackspace, codeTab), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var dec Decoder
			var got []byte
			for _, k := range tc.keys {
				buf := make([]byte, evdevEventSize)
				binary.LittleEndian.PutUint16(buf[16:18], evKey)
				binary.LittleEndian.PutUint16(buf[18:20], k.code)
				binary.LittleEndian.PutUint32(buf[20:24], uint32(k.val))
				if ev, ok := dec.Decode(buf); ok && ev.Char != 0 {
					got = append(got, ev.Char)
				}
			}
			if string(got) != tc.want {
				t.Fatalf("typed %q, want %q", got, tc.want)
			}
		})
	}
}
