package ui_test

import (
	"testing"

	"go.rockorager.dev/vaxis"
	"go.rockorager.dev/vaxis/ui"
)

type pasteHarness struct {
	field     bool
	value     string
	changes   int
	submitted int
}

func (h *pasteHarness) Build(ui.BuildContext) ui.Widget {
	onChanged := func(_ ui.EventContext, value string) {
		h.value = value
		h.changes++
	}
	if h.field {
		return ui.TextField{
			Value:       h.value,
			OnChanged:   onChanged,
			OnSubmitted: func(ui.EventContext, string) { h.submitted++ },
		}
	}
	return ui.TextArea{Value: h.value, OnChanged: onChanged}
}

func pasteKey(key vaxis.Key) vaxis.Key {
	key.EventType = vaxis.EventPaste
	return key
}

// sendPaste sends the events vaxis emits for "a<TAB>b<CR><LF>c<CR>d<LF>e" with
// Ctrl+a, DEL, and a cursor key sequence inside the pasted text.
func sendPaste(app *ui.App) {
	app.Send(vaxis.PasteStartEvent{})
	for _, key := range []vaxis.Key{
		{Keycode: 'a', Text: "a"},
		{Keycode: vaxis.KeyTab},
		{Keycode: 'b', Text: "b"},
		{Keycode: vaxis.KeyEnter},
		{Keycode: 'j', Modifiers: vaxis.ModCtrl},
		{Keycode: 'a', Modifiers: vaxis.ModCtrl},
		{Keycode: 'c', Text: "c"},
		{Keycode: vaxis.KeyBackspace},
		{Keycode: vaxis.KeyEnter},
		{Keycode: vaxis.KeyUp},
		{Keycode: 'd', Text: "d"},
		{Keycode: 'j', Modifiers: vaxis.ModCtrl},
		{Keycode: 'e', Text: "e"},
	} {
		app.Send(pasteKey(key))
	}
	app.Send(vaxis.PasteEndEvent{})
}

func TestTextAreaInsertsPasteAsOneEdit(t *testing.T) {
	h := &pasteHarness{value: "xy"}
	app := ui.NewApp(h)
	size := ui.Size{Width: 30, Height: 6}
	app.Pump(size)
	app.Send(vaxis.Key{Keycode: vaxis.KeyRight})

	sendPaste(app)

	if want := "xa\tb\nc\nd\ney"; h.value != want {
		t.Fatalf("value = %q, want %q", h.value, want)
	}
	if h.changes != 1 {
		t.Fatalf("changes = %d, want 1", h.changes)
	}

	app.UpdateRoot(h)
	app.Pump(size)
	app.Send(vaxis.Key{Keycode: 'z', Text: "z"})
	if want := "xa\tb\nc\nd\nezy"; h.value != want {
		t.Fatalf("value after typing = %q, want %q", h.value, want)
	}
}

func TestTextFieldPasteDoesNotSubmit(t *testing.T) {
	h := &pasteHarness{field: true}
	app := ui.NewApp(h)
	app.Pump(ui.Size{Width: 30, Height: 1})

	sendPaste(app)

	if h.submitted != 0 {
		t.Fatalf("submitted = %d, want 0", h.submitted)
	}
	if want := "a\tbcde"; h.value != want {
		t.Fatalf("value = %q, want %q", h.value, want)
	}
}
