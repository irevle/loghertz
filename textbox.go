package main

import (
	"image"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const textBoxLimit = 40 // letters

// textBox is one line of text that can be edited in place
type textBox struct {
	active  bool
	area    image.Rectangle
	allowed string
	letters []rune
	caret   int  // how many letters are before the cursor
	all     bool // everything is selected, so typing replaces it

	// While typing Japanese, Chinese or Korean, this is the unfinished part
	composing string
	composer  textinput.Composer
	ticks     int // for blinking
}

// open starts editing, with everything selected
func (b *textBox) open(value string, area image.Rectangle) {
	b.active, b.area, b.all = true, area, true
	b.letters = []rune(value)
	b.caret = len(b.letters)
	b.ticks = 0
	b.composer.OnNewSession = b.startTyping
	b.composer.OnComposition = func(c *textinput.Composition) { b.composing = c.Text() }
	b.composer.OnCommit = func(c *textinput.Commit) {
		before, after := c.SurroundingText()
		b.insert(before, c.Text(), after)
	}
}

// close stops editing and returns the text
func (b *textBox) close() string {
	b.composer.Confirm()
	b.active = false
	return strings.TrimSpace(string(b.letters))
}

// startTyping tells the input method where the cursor is and what is around it
func (b *textBox) startTyping() *textinput.SessionOptions {
	x := b.area.Min.X + 8 + b.caretX() - b.scroll()
	options := &textinput.SessionOptions{CaretBounds: image.Rect(x, b.area.Min.Y, x+1, b.area.Max.Y)}
	if !b.all {
		options.TextBeforeCaret = string(b.letters[:b.caret])
		options.TextAfterCaret = string(b.letters[b.caret:])
	}
	return options
}

// insert puts typed text between what comes before and after the cursor
func (b *textBox) insert(before, typed, after string) {
	typed = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || b.allowed != "" && !strings.ContainsRune(b.allowed, r) {
			return -1 // drops keys like Enter and Delete
		}
		return r
	}, typed)
	if typed == "" {
		return
	}

	left, middle, right := []rune(before), []rune(typed), []rune(after)
	room := max(textBoxLimit-len(left)-len(right), 0)
	middle = middle[:min(len(middle), room)]
	b.letters = append(append(left, middle...), right...)
	b.caret = len(left) + len(middle)
	b.all = false
	b.ticks = 0
}

// remove deletes the letters between two positions, or all if selected
func (b *textBox) remove(from, to int) {
	if b.all {
		from, to = 0, len(b.letters)
	}
	from, to = max(from, 0), min(to, len(b.letters))
	b.letters = append(b.letters[:from:from], b.letters[to:]...)
	b.moveTo(from)
}

func (b *textBox) moveTo(caret int) {
	b.caret = min(max(caret, 0), len(b.letters))
	b.all = false
	b.ticks = 0
}

type textBoxResult int

const (
	stillTyping textBoxResult = iota
	typingDone
	typingCanceled
)

func (b *textBox) update() (textBoxResult, error) {
	b.ticks++
	handled, err := b.composer.Update()
	if err != nil || handled {
		return stillTyping, err
	}

	control := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		return typingDone, nil
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		return typingCanceled, nil
	case control && inpututil.IsKeyJustPressed(ebiten.KeyA):
		b.composer.Confirm()
		b.caret, b.all = len(b.letters), true
	case held(ebiten.KeyBackspace):
		b.composer.Confirm()
		b.remove(b.caret-1, b.caret)
	case held(ebiten.KeyDelete):
		b.composer.Confirm()
		b.remove(b.caret, b.caret+1)
	case held(ebiten.KeyArrowLeft):
		b.composer.Confirm()
		b.moveTo(b.caret - 1)
	case held(ebiten.KeyArrowRight):
		b.composer.Confirm()
		b.moveTo(b.caret + 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		b.composer.Confirm()
		b.moveTo(0)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		b.composer.Confirm()
		b.moveTo(len(b.letters))
	}
	return stillTyping, nil
}

// held is true when a key goes down, and then repeatedly while it's held
func held(key ebiten.Key) bool {
	ticks := inpututil.KeyPressDuration(key)
	return inpututil.IsKeyJustPressed(key) || (ticks > 30 && ticks%3 == 0)
}

// caretX is how far the cursor is from the start of the text
func (b *textBox) caretX() int {
	before := string(b.letters[:b.caret]) + b.composing
	return int(text.AdvanceAt(before, len(before), labelFont))
}

// scroll moves long text to the left, so the cursor stays visible
func (b *textBox) scroll() int {
	return max(b.caretX()-(b.area.Dx()-18), 0)
}

func (b *textBox) draw(screen *ebiten.Image) {
	fillCard(screen, b.area, 8, fade(inkColor, 20))
	strokeCard(screen, b.area, 8, fade(inkColor, 150))

	inside := screen.SubImage(b.area.Inset(4)).(*ebiten.Image)
	before, after := string(b.letters[:b.caret]), string(b.letters[b.caret:])
	left := b.area.Min.X + 8 - b.scroll()
	caret := left + b.caretX()
	top, bottom := b.area.Min.Y+6, b.area.Max.Y-6

	if b.all && b.composing == "" {
		fillArea(inside, image.Rect(left, top, caret, bottom), fade(inkColor, 70))
	} else if b.ticks/30%2 == 0 {
		fillArea(inside, image.Rect(caret, top, caret+1, bottom), inkColor)
	}
	if b.composing != "" {
		if b.all {
			before, after = "", "" // about to be replaced
		}
		start := left + int(text.AdvanceAt(before, len(before), labelFont))
		fillArea(inside, image.Rect(start, bottom-1, caret, bottom), inkColor)
	}
	drawText(inside, before+b.composing+after, float64(left), float64(b.area.Min.Y+3), inkColor, text.AlignStart)
}
