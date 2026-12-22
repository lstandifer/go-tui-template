package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/lstandifer/go-tui-template/internal/buildinfo"
	"github.com/lstandifer/go-tui-template/internal/config"
)

func TestMain(m *testing.M) {
	// The global zone manager must exist before any View call that marks zones.
	zone.NewGlobal()
	defer zone.Close()

	m.Run()
}

func testModel() Model {
	return New(&config.Config{
		LogLevel: "info",
		UI:       config.UI{Theme: "dark", Mouse: true},
	}, "", buildinfo.Info{Version: "v0.0.0-test"})
}

func TestViewRendersWithoutWindowSize(t *testing.T) {
	m := testModel()

	v := m.View()

	if v.Content == "" {
		t.Fatal("View().Content is empty")
	}
	if !v.AltScreen {
		t.Error("AltScreen = false, want true")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("MouseMode = %v, want MouseModeCellMotion", v.MouseMode)
	}
}

func TestMouseDisabledByConfig(t *testing.T) {
	m := New(&config.Config{
		LogLevel: "info",
		UI:       config.UI{Theme: "dark", Mouse: false},
	}, "", buildinfo.Info{Version: "v0.0.0-test"})

	if got := m.View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("MouseMode = %v, want MouseModeNone", got)
	}
}

func TestTabCyclingWraps(t *testing.T) {
	m := testModel()
	m.input.Blur() // tab bindings are live regardless, but keep intent explicit

	// Forward past the last tab wraps to the first.
	for i := range tabNames {
		if got, want := m.active, tab(i); got != want {
			t.Fatalf("after %d next-tab presses: active = %v, want %v", i, got, want)
		}
		m = press(t, m, "tab")
	}
	if got := m.active; got != tabHome {
		t.Errorf("after full cycle: active = %v, want %v", got, tabHome)
	}

	// Backward from the first tab wraps to the last.
	m = press(t, m, "shift+tab")
	if got, want := m.active, tab(len(tabNames)-1); got != want {
		t.Errorf("after prev-tab from first: active = %v, want %v", got, want)
	}
}

func TestEachTabRenders(t *testing.T) {
	for i, name := range tabNames {
		t.Run(name, func(t *testing.T) {
			m := testModel()
			m.active = tab(i)
			m.width, m.height = 80, 24

			if content := m.View().Content; !strings.Contains(content, name) {
				t.Errorf("rendered view does not mention tab %q", name)
			}
		})
	}
}

// TestFocusedInputSwallowsQuitKey guards the focus rule in handleKey: a
// single-letter binding must not fire while the user is typing.
func TestFocusedInputSwallowsQuitKey(t *testing.T) {
	m := testModel()
	if cmd := m.input.Focus(); cmd != nil {
		_ = cmd()
	}
	if !m.input.Focused() {
		t.Fatal("input did not take focus")
	}

	quit, _ := m.handleKey(keyPress("q"))
	if quit {
		t.Error("handleKey reported quit for 'q' while the input was focused")
	}

	m.input.Blur()
	if quit, _ = m.handleKey(keyPress("q")); !quit {
		t.Error("handleKey did not report quit for 'q' while unfocused")
	}
}

func TestCtrlCAlwaysQuits(t *testing.T) {
	m := testModel()
	if cmd := m.input.Focus(); cmd != nil {
		_ = cmd()
	}

	if quit, _ := m.handleKey(keyPress("ctrl+c")); !quit {
		t.Error("ctrl+c did not quit while the input was focused")
	}
}

// press sends a key to the model and returns the updated Model.
func press(t *testing.T, m Model, keystroke string) Model {
	t.Helper()

	updated, _ := m.Update(keyPress(keystroke))

	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want tui.Model", updated)
	}
	return got
}
