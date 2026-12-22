package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/lstandifer/go-tui-template/internal/buildinfo"
	"github.com/lstandifer/go-tui-template/internal/config"
)

// Run starts the TUI and blocks until the user quits or ctx is cancelled.
//
// bubblezone's global manager runs a background goroutine, so it must be
// initialised before the first render and closed on the way out.
func Run(ctx context.Context, cfg *config.Config, configFile string, build buildinfo.Info) error {
	zone.NewGlobal()
	defer zone.Close()

	p := tea.NewProgram(
		New(cfg, configFile, build),
		tea.WithContext(ctx),
	)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("run tui: %w", err)
	}

	return nil
}
