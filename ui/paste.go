package ui

import (
	"strings"
	"unicode"

	"go.rockorager.dev/vaxis"
)

// PasteEvent is a complete bracketed paste. It is dispatched to the focused
// widget like a key event, and replaces the vaxis.PasteStartEvent, Key, and
// vaxis.PasteEndEvent sequence, so pasted text never triggers key bindings.
type PasteEvent struct {
	// Text is the pasted text. Line endings are normalized to "\n", and control
	// characters other than newline and tab are removed. Text is empty when the
	// terminal sends a paste without text.
	Text string
}

// pastedKeyText returns the text that vaxis decoded into key.
func pastedKeyText(key Key) string {
	switch {
	case key.Text != "":
		return key.Text
	case key.Keycode == vaxis.KeyEnter:
		return "\r"
	case key.Keycode == vaxis.KeyTab && key.Modifiers == 0:
		return "\t"
	case key.Keycode == 'j' && key.Modifiers == vaxis.ModCtrl:
		// A line feed decodes as Ctrl+j.
		return "\n"
	default:
		return ""
	}
}

func normalizePaste(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}
