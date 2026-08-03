package tui

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// keyPress builds the tea.KeyPressMsg that the given keystroke would produce.
// Bubble Tea v2 models keys as a code plus modifiers rather than a string, so
// tests have to construct them explicitly.
func keyPress(keystroke string) tea.KeyPressMsg {
	switch keystroke {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		r := []rune(keystroke)[0]
		return tea.KeyPressMsg{Code: r, Text: string(r)}
	}
}

// TestKeyPressHelper pins the helper itself: if the v2 key encoding changes,
// this fails loudly instead of silently making every other key test vacuous.
func TestKeyPressHelper(t *testing.T) {
	t.Parallel()

	tests := []string{"tab", "shift+tab", "enter", "esc", "ctrl+c", "q"}

	for _, want := range tests {
		if got := keyPress(want).String(); got != want {
			t.Errorf("keyPress(%q).String() = %q, want %q", want, got, want)
		}
	}
}

func TestDefaultKeyMapMatchesBindings(t *testing.T) {
	t.Parallel()

	km := DefaultKeyMap()

	tests := []struct {
		keystroke string
		binding   key.Binding
		name      string
	}{
		{"tab", km.NextTab, "NextTab"},
		{"shift+tab", km.PrevTab, "PrevTab"},
		{"q", km.Quit, "Quit"},
		{"?", km.Help, "Help"},
	}

	for _, tc := range tests {
		if !key.Matches(keyPress(tc.keystroke), tc.binding) {
			t.Errorf("%s does not match %q", tc.name, tc.keystroke)
		}
	}
}

func TestHelpKeyMapIsPopulated(t *testing.T) {
	t.Parallel()

	km := DefaultKeyMap()

	if len(km.ShortHelp()) == 0 {
		t.Error("ShortHelp() is empty")
	}
	for _, b := range km.ShortHelp() {
		if b.Help().Key == "" || b.Help().Desc == "" {
			t.Errorf("binding %v is missing help text", b.Keys())
		}
	}
	if len(km.FullHelp()) == 0 {
		t.Error("FullHelp() is empty")
	}
}
