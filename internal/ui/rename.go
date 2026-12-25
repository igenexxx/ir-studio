package ui

import (
	"strings"

	"ir-studio/internal/fb"
	"ir-studio/internal/input"
)

// renameMaxLen matches the button name limit of the Flipper Zero remote editor.
const renameMaxLen = 22

// RenameState holds the button-name text field of the Remote Deck.
type RenameState struct {
	Active  bool
	Text    []rune
	Cursor  int
	Replace bool // Prefilled name is selected: the next character replaces it.
}

func (a *App) startRemoteRename() {
	if !a.Remote.Loaded || a.Remote.Cursor >= len(a.Remote.Entry.Signals) {
		return
	}
	if a.Remote.Entry.ReadOnly {
		a.SetToast("Read-only DB - press 8 PROMO", fb.ColAmber)
		return
	}
	a.Remote.LearnPending = false
	name := []rune(a.Remote.Entry.Signals[a.Remote.Cursor].Name)
	a.Remote.Rename = RenameState{Active: true, Text: name, Cursor: len(name), Replace: true}
}

// handleRenameInput owns every key while the field is open, so letters and
// digits type text instead of triggering their usual shortcuts.
func (a *App) handleRenameInput(ev input.KeyEvent) {
	r := &a.Remote.Rename
	if ev.Char != 0 {
		r.insert(rune(ev.Char))
		return
	}
	switch ev.Action {
	case input.KeyEnter:
		a.commitRemoteRename()
	case input.KeyEsc:
		*r = RenameState{}
		a.SetToast("Rename cancelled", fb.ColMuted)
	case input.KeyDel:
		r.backspace()
	case input.KeyLeft:
		r.Replace = false
		r.Cursor = max(r.Cursor-1, 0)
	case input.KeyRight:
		r.Replace = false
		r.Cursor = min(r.Cursor+1, len(r.Text))
	}
}

func (r *RenameState) insert(ch rune) {
	if r.Replace {
		r.Text, r.Cursor, r.Replace = nil, 0, false
	}
	if len(r.Text) >= renameMaxLen {
		return
	}
	text := make([]rune, 0, len(r.Text)+1)
	text = append(text, r.Text[:r.Cursor]...)
	text = append(text, ch)
	r.Text = append(text, r.Text[r.Cursor:]...)
	r.Cursor++
}

func (r *RenameState) backspace() {
	if r.Replace {
		r.Text, r.Cursor, r.Replace = nil, 0, false
		return
	}
	if r.Cursor == 0 {
		return
	}
	r.Text = append(r.Text[:r.Cursor-1], r.Text[r.Cursor:]...)
	r.Cursor--
}

func (a *App) commitRemoteRename() {
	name := strings.TrimSpace(string(a.Remote.Rename.Text))
	if name == "" {
		a.SetToast("Name cannot be empty", fb.ColAmber)
		return
	}
	a.Remote.Rename = RenameState{}
	sig := &a.Remote.Entry.Signals[a.Remote.Cursor]
	old := sig.Name
	if name == old {
		return
	}
	sig.Name = name
	if !a.persistActiveRemote("Renamed to " + name) {
		sig.Name = old
	}
}

func (a *App) drawRenameField(c *fb.Canvas) {
	const (
		x, y, w, h = 20, 46, 280, 70
		textX      = x + 12
		textY      = y + 28
		charW      = 12
		visible    = 21 // Characters that fit the field, leaving room for the caret.
	)
	r := a.Remote.Rename
	c.FillRect(x, y, w, h, fb.ColSurface)
	c.DrawRect(x, y, w, h, fb.ColCyan)
	c.DrawText(x+8, y+7, "BUTTON NAME", fb.ColCyan, 1)
	c.FillRect(x+6, y+20, w-12, 28, fb.ColBg)
	c.DrawRect(x+6, y+20, w-12, 28, fb.ColBorder)

	start := max(r.Cursor-visible, 0)
	end := min(start+visible, len(r.Text))
	fg := fb.ColFg
	if r.Replace && end > start {
		c.FillRect(textX-2, textY-3, (end-start)*charW+2, 20, fb.ColCyan)
		fg = fb.ColBg
	}
	for i := start; i < end; i++ {
		ch := "?"
		if r.Text[i] < 0x80 {
			ch = string(r.Text[i])
		}
		c.DrawText(textX+(i-start)*charW, textY, ch, fg, 2)
	}
	if !r.Replace {
		c.FillRect(textX+(r.Cursor-start)*charW-2, textY-3, 2, 20, fb.ColCyan)
	}
	c.DrawText(x+8, y+55, "Shift: capitals   Sym: + - _ symbols", fb.ColMuted, 1)
}

// drawRenameNavBar replaces the softkeys, because 4..8 type digits here.
func drawRenameNavBar(c *fb.Canvas) {
	c.FillRect(0, NavBarY, fb.ScreenW, fb.ScreenH-NavBarY, fb.ColNavBg)
	c.HLine(0, NavBarY, fb.ScreenW, fb.ColBorder)
	c.DrawTextCentered(fb.ScreenW/2, NavKeyY, "[Enter] Save    [Esc] Cancel", fb.ColAmber, 1)
}
