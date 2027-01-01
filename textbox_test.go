package main

import (
	"image"
	"strings"
	"testing"
)

func newTextBox(value string) *textBox {
	b := &textBox{}
	b.open(value, image.Rect(0, 0, 160, 28))
	return b
}

// typing does what the input method does: insert at the cursor.
func (b *textBox) typing(typed string) {
	options := b.startTyping()
	b.insert(options.TextBeforeCaret, typed, options.TextAfterCaret)
}

func TestTextBoxTyping(t *testing.T) {
	b := newTextBox("Custom 1")
	b.typing("夜")
	b.typing(" drive")
	if got := string(b.letters); got != "夜 drive" {
		t.Errorf("typing should replace the selected name, got %q", got)
	}

	b.moveTo(1)
	b.typing("の")
	b.remove(b.caret, b.caret+1) // Delete removes the space
	if got := string(b.letters); got != "夜のdrive" || b.caret != 2 {
		t.Errorf("got %q with the cursor at %d", got, b.caret)
	}
	b.remove(b.caret-1, b.caret) // Backspace removes の
	if got := string(b.letters); got != "夜drive" || b.caret != 1 {
		t.Errorf("got %q with the cursor at %d", got, b.caret)
	}
}

func TestTextBoxEdges(t *testing.T) {
	b := newTextBox("abc")
	b.typing("\x7f")
	if got := string(b.letters); got != "abc" || !b.all {
		t.Errorf("a control key changed the text to %q", got)
	}
	b.remove(b.caret-1, b.caret)
	if len(b.letters) != 0 {
		t.Errorf("Backspace should clear the selected name, got %q", string(b.letters))
	}
	b.remove(b.caret-1, b.caret)
	b.moveTo(-5)
	b.typing(strings.Repeat("x", 100))
	if len(b.letters) != textBoxLimit || b.caret != textBoxLimit {
		t.Errorf("got %d letters with the cursor at %d", len(b.letters), b.caret)
	}
}
