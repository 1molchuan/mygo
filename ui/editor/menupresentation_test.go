package editor

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The editor's context menu draws in the window while the window draws its
// menus (ui.Context.SetMenuPresentation).
func TestCodeEditorMenuDrawnInTheWindow(t *testing.T) {
	st := &State{Buffer: NewBuffer("hello world")}
	tt := newTester(func() {
		c := ui.Current()
		c.SetMenuPresentation(ui.PopoverMenus)
		focus(View(st).Style(fillStyle))
	}, 600, 400)
	tt.Frame()
	tt.RightClickAt(ui.Point{X: 300, Y: 200})
	if menu := tt.Menu(); len(menu) != 0 || !tt.HasText("Select All") {
		t.Fatalf("Menu() %q, drawn %v", menu, tt.HasText("Select All"))
	}
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	ct := &editorTest{t: t, st: st, tt: tt}
	ct.want("[hello world]")
	if tt.HasText("Select All") {
		t.Fatal("the menu stayed open after a choice")
	}
}

// The menu shows the keys the editor runs a command on: an app's binding
// in place of the default, none for a key it takes away.
func TestCodeEditorMenuShowsTheKeysBound(t *testing.T) {
	st := &State{Buffer: NewBuffer("hello world"), Bindings: []Binding{
		{Mods: ui.Cmd | ui.Alt, Key: ui.KeyC, Command: ToggleComment}, {Mods: ui.Cmd, Key: ui.KeySlash, Command: NoCommand},
		{Mods: ui.Cmd, Key: ui.KeyA, Command: NoCommand},
	}}
	tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 600, 400)
	tt.Frame()
	tt.RightClickAt(ui.Point{X: 300, Y: 200})
	accelerators := map[string]string{}
	for _, it := range tt.SystemMenu().Items {
		accelerators[it.Label] = it.Accelerator
	}
	if got, want := accelerators["Toggle Comment"], (ui.KeyShortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyC}).Accelerator(); got != want {
		t.Errorf("Toggle Comment shows %q, want %q", got, want)
	}
	if got := accelerators["Select All"]; got != "" {
		t.Errorf("Select All shows %q, its key taken away", got)
	}
	if got, want := accelerators["Copy"], (ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyC}).Accelerator(); got != want {
		t.Errorf("Copy shows %q, want its default %q", got, want)
	}
}
