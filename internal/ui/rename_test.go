package ui

import (
	"os"
	"strings"
	"testing"

	"ir-studio/internal/input"
)

func openFirstUserRemote(t *testing.T) *App {
	t.Helper()
	app, _ := newTestApp(t)
	app.Set.Settings.ExpertMode = false
	app.openRemoteEntry(app.Saved.UserEntries[0])
	app.SwitchTab(TabRemote)
	return app
}

// typeText sends s the way the keyboard does: characters that double as
// shortcuts carry both the shortcut action and the character.
func typeText(app *App, s string) bool {
	shortcuts := map[rune]input.KeyAction{
		'q': input.KeyQ, 'h': input.KeyH, 'f': input.KeyUp, 'r': input.KeyR,
		'0': input.KeyTab, '1': input.Key1, '4': input.KeySoft4, '7': input.KeySoft7,
		'8': input.KeySoft8, ' ': input.KeySpace,
	}
	for _, ch := range s {
		if app.HandleInput(input.KeyEvent{Action: shortcuts[ch], Char: byte(ch)}) {
			return true
		}
	}
	return false
}

func pressKey(app *App, act input.KeyAction) { app.HandleInput(input.KeyEvent{Action: act}) }

func TestRenameTypesNameAndSaves(t *testing.T) {
	app := openFirstUserRemote(t)
	path := app.Remote.Entry.FullPath
	app.HandleInput(input.KeyEvent{Action: input.KeySoft6, Char: '6'})
	if !app.Remote.Rename.Active || string(app.Remote.Rename.Text) != "Power" {
		t.Fatalf("6 NAME must open the field with the current name and without typing 6, got %+v", app.Remote.Rename)
	}
	if typeText(app, "hq f0r1478") {
		t.Fatal("typing must not exit the app")
	}
	if app.Chrome.HelpOpen || app.Chrome.Tab != TabRemote || app.Remote.AC.Active || app.Remote.ConfirmDel || app.Remote.TXActive {
		t.Fatal("typing triggered a shortcut")
	}
	pressKey(app, input.KeyEnter)
	if app.Remote.Rename.Active {
		t.Fatal("Enter must close the field")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: hq f0r1478\n") || strings.Contains(string(data), "name: Power\n") {
		t.Fatalf("file not renamed:\n%s", data)
	}
	if got := app.Remote.Entry.Signals[1].Name; got != "Vol_up" {
		t.Fatalf("other button changed to %q", got)
	}
}

func TestRenameEditing(t *testing.T) {
	cases := []struct {
		name string
		do   func(*App)
		want string
	}{
		{"typing replaces the prefilled name", func(a *App) { typeText(a, "TV") }, "TV"},
		{"right keeps the name and appends", func(a *App) { pressKey(a, input.KeyRight); typeText(a, "+") }, "Power+"},
		{"left inserts before the last character", func(a *App) { pressKey(a, input.KeyLeft); typeText(a, "x") }, "Powexr"},
		{"backspace clears the prefilled name", func(a *App) { pressKey(a, input.KeyDel) }, ""},
		{"backspace deletes one typed character", func(a *App) { typeText(a, "abc"); pressKey(a, input.KeyDel) }, "ab"},
		{"length is capped", func(a *App) { typeText(a, strings.Repeat("a", 40)) }, strings.Repeat("a", renameMaxLen)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := openFirstUserRemote(t)
			pressKey(app, input.KeyR)
			tc.do(app)
			if got := string(app.Remote.Rename.Text); got != tc.want {
				t.Fatalf("text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRenameCancelEmptyReadOnlyAndSaveError(t *testing.T) {
	app := openFirstUserRemote(t)
	name := func() string { return app.Remote.Entry.Signals[0].Name }

	pressKey(app, input.KeySoft6)
	typeText(app, "nope")
	pressKey(app, input.KeyEsc)
	if app.Remote.Rename.Active || name() != "Power" || app.Chrome.Tab != TabRemote {
		t.Fatalf("Esc must only close the field, name=%q tab=%v", name(), app.Chrome.Tab)
	}

	pressKey(app, input.KeySoft6)
	typeText(app, "  ")
	pressKey(app, input.KeyEnter)
	if !app.Remote.Rename.Active || name() != "Power" {
		t.Fatal("a blank name must be rejected with the field still open")
	}
	pressKey(app, input.KeyEsc)

	relPath := app.Remote.Entry.RelPath
	app.Remote.Entry.RelPath = "../escape.ir"
	pressKey(app, input.KeySoft6)
	typeText(app, "Lost")
	pressKey(app, input.KeyEnter)
	if name() != "Power" {
		t.Fatalf("failed save must keep the old name, got %q", name())
	}
	app.Remote.Entry.RelPath = relPath

	app.Remote.Entry.ReadOnly = true
	pressKey(app, input.KeySoft6)
	if app.Remote.Rename.Active {
		t.Fatal("read-only remotes must not open the field")
	}
}
