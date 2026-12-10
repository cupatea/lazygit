package gocui

import (
	"testing"
	"time"

	"github.com/stefanhaller/tcell/v3"
	"github.com/stefanhaller/tcell/v3/vt"
	"github.com/stretchr/testify/assert"
)

// keyEventFromTerminal sends tcell what a terminal sends for key presses, in
// the kitty keyboard protocol with the flags that tcell.OptPhysicalKeys asks
// for, and returns what gocui makes of the first key event.
func keyEventFromTerminal(t *testing.T, sequences ...string) GocuiEvent {
	t.Helper()

	mt := vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24})
	s, err := tcell.NewTerminfoScreenFromTty(mt, tcell.OptPhysicalKeys(true))
	if !assert.NoError(t, err) || !assert.NoError(t, s.Init()) {
		t.FailNow()
	}
	t.Cleanup(s.Fini)

	for _, sequence := range sequences {
		mt.SendRaw([]byte(sequence))
	}

	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-s.EventQ():
			if keyEvent, ok := ev.(*tcell.EventKey); ok {
				return gocuiEventFromTcellEvent(keyEvent)
			}
		case <-timeout:
			t.Fatal("no key event")
		}
	}
}

func TestKeyEventsFromTheKittyKeyboardProtocol(t *testing.T) {
	for _, test := range []struct {
		name             string
		sequence         string
		expectedKey      Key
		expectedPhysical Key
	}{
		// What Ghostty sends with the Ukrainian layout of macOS
		{
			name:             "a letter",
			sequence:         "\x1b[1081::113;;1081u",
			expectedKey:      NewKeyRune('й'),
			expectedPhysical: NewKeyRune('q'),
		},
		{
			name:             "a letter with shift",
			sequence:         "\x1b[1081:1049:113;2;1049u",
			expectedKey:      NewKeyRune('Й'),
			expectedPhysical: NewKeyRune('Q'),
		},
		{
			name:             "a letter with caps lock",
			sequence:         "\x1b[1081::113;65;1049u",
			expectedKey:      NewKeyRune('Й'),
			expectedPhysical: NewKeyRune('Q'),
		},
		{
			name:             "punctuation in another place",
			sequence:         "\x1b[46::47;;46u",
			expectedKey:      NewKeyRune('.'),
			expectedPhysical: NewKeyRune('/'),
		},
		{
			name:             "punctuation in another place, with shift",
			sequence:         "\x1b[46:44:47;2;44u",
			expectedKey:      NewKeyRune(','),
			expectedPhysical: NewKeyRune('?'),
		},
		{
			name:             "a letter with ctrl",
			sequence:         "\x1b[1081::113;5u",
			expectedKey:      NewKeyStrMod("й", ModCtrl),
			expectedPhysical: NewKeyStrMod("q", ModCtrl),
		},
		{
			name:             "a letter with alt and shift",
			sequence:         "\x1b[1081:1049:113;4u",
			expectedKey:      NewKeyStrMod("й", ModAlt|ModShift),
			expectedPhysical: NewKeyStrMod("q", ModAlt|ModShift),
		},

		// What Ghostty sends with the US layout, which must come out as without
		// physical keys
		{name: "a US letter", sequence: "\x1b[113;;113u", expectedKey: NewKeyRune('q')},
		{name: "a US letter with shift", sequence: "\x1b[113:81;2;81u", expectedKey: NewKeyRune('Q')},
		{name: "a US letter with caps lock", sequence: "\x1b[113;65;81u", expectedKey: NewKeyRune('Q')},
		{name: "a US letter with ctrl", sequence: "\x1b[113;5u", expectedKey: NewKeyStrMod("q", ModCtrl)},
		{name: "shift+tab", sequence: "\x1b[9;2u", expectedKey: NewKeyName(KeyBacktab)},
		{name: "enter", sequence: "\x1b[13u", expectedKey: NewKeyName(KeyEnter)},
		{name: "backspace", sequence: "\x1b[127u", expectedKey: NewKeyName(KeyBackspace)},
		{name: "escape", sequence: "\x1b[27u", expectedKey: NewKeyName(KeyEsc)},
		{name: "a character composed with the option key of macOS", sequence: "\x1b[113;3;339u", expectedKey: NewKeyRune('œ')},
	} {
		t.Run(test.name, func(t *testing.T) {
			event := keyEventFromTerminal(t, test.sequence)

			assert.Equal(t, eventKey, event.Type)
			assert.Equal(t, test.expectedKey, event.Key)
			assert.Equal(t, test.expectedPhysical, event.PhysicalKey)
		})
	}
}

func TestPressesOfModifierKeysOnTheirOwnAreIgnored(t *testing.T) {
	leftShift, isoLevel3Shift, q := "\x1b[57441;2u", "\x1b[57453u", "\x1b[113;;113u"

	event := keyEventFromTerminal(t, leftShift, isoLevel3Shift, q)

	assert.Equal(t, NewKeyRune('q'), event.Key)
}

func setupFocusedView(t *testing.T, g *Gui) *View {
	t.Helper()

	v, _ := g.SetView("view", 0, 0, 20, 10, 0)
	_, err := g.SetCurrentView(v.Name())
	assert.NoError(t, err)

	return v
}

func TestKeyRunsTheKeybindingOfItsPhysicalKey(t *testing.T) {
	for _, viewName := range []string{"view", ""} {
		g := newTestGui(t)
		setupFocusedView(t, g)

		pressed := []string{}
		g.SetKeybinding(viewName, NewKeyRune('q'), func(*Gui, *View) error {
			pressed = append(pressed, "q")
			return nil
		})

		assert.NoError(t, g.onKey(&GocuiEvent{Type: eventKey, Key: NewKeyRune('й'), PhysicalKey: NewKeyRune('q')}))

		assert.Equal(t, []string{"q"}, pressed, "keybinding of view %q", viewName)
	}
}

func TestPhysicalKeyWinsOverTheCharacterTyped(t *testing.T) {
	g := newTestGui(t)
	v := setupFocusedView(t, g)

	pressed := []string{}
	for _, ch := range []rune{'/', '.'} {
		g.SetKeybinding(v.Name(), NewKeyRune(ch), func(*Gui, *View) error {
			pressed = append(pressed, string(ch))
			return nil
		})
	}

	assert.NoError(t, g.onKey(&GocuiEvent{Type: eventKey, Key: NewKeyRune('.'), PhysicalKey: NewKeyRune('/')}))

	assert.Equal(t, []string{"/"}, pressed)
}

func TestCharacterTypedRunsItsKeybindingIfThePhysicalKeyHasNone(t *testing.T) {
	g := newTestGui(t)
	v := setupFocusedView(t, g)

	pressed := []string{}
	g.SetKeybinding(v.Name(), NewKeyRune('й'), func(*Gui, *View) error {
		pressed = append(pressed, "й")
		return nil
	})

	assert.NoError(t, g.onKey(&GocuiEvent{Type: eventKey, Key: NewKeyRune('й'), PhysicalKey: NewKeyRune('q')}))

	assert.Equal(t, []string{"й"}, pressed)
}

func TestFieldBeingTypedInGetsTheCharacterTyped(t *testing.T) {
	g := newTestGui(t)
	v := setupFocusedView(t, g)
	v.Editable = true

	edited := []Key{}
	v.Editor = EditorFunc(func(_ *View, key Key) bool {
		edited = append(edited, key)
		return true
	})
	pressed := 0
	g.SetKeybinding("", NewKeyRune('q'), func(*Gui, *View) error {
		pressed++
		return nil
	})

	assert.NoError(t, g.onKey(&GocuiEvent{Type: eventKey, Key: NewKeyRune('й'), PhysicalKey: NewKeyRune('q')}))
	assert.NoError(t, g.onKey(&GocuiEvent{Type: eventKey, Key: NewKeyStrMod("ф", ModCtrl), PhysicalKey: NewKeyStrMod("a", ModCtrl)}))

	assert.Equal(t, []Key{NewKeyRune('й'), NewKeyStrMod("a", ModCtrl)}, edited)
	assert.Equal(t, 0, pressed)
}
