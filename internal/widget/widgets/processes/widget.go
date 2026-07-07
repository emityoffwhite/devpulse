package processes

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

type Widget struct {
	sys   system.ProcessReader
	state State
}

func New(sys system.ProcessReader) *Widget {
	return &Widget{
		sys: sys,
	}
}

func (w *Widget) ID() string {
	return "processes"
}

func (w *Widget) Title() string {
	return "Processes"
}

func (w *Widget) Init(context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	items, err := w.sys.TopProcesses(3)
	if err != nil {
		return err
	}

	w.state.Items = items
	return nil
}

func (w *Widget) View() string {
	if len(w.state.Items) == 0 {
		return "No processes"
	}

	var lines []string

	for _, p := range w.state.Items {
		name := shortenName(p.Name)

		percent := ui.ColorizePercent(fmt.Sprintf("%.1f%%", p.CPU), p.CPU)

		lines = append(lines,
			fmt.Sprintf("%-16s %s", name, percent),
		)
	}

	return strings.Join(lines, "\n")
}

func shortenName(name string) string {
	switch name {
	case "chrome.exe":
		return "Chrome"

	case "goland64.exe":
		return "GoLand"

	case "Code.exe":
		return "VS Code"

	case "discord.exe":
		return "Discord"

	case "explorer.exe":
		return "Explorer"
	}

	if len(name) > 16 {
		return name[:13] + "..."
	}

	return name
}

func (w *Widget) Close() error {
	return nil
}

func (w *Widget) RefreshInterval() time.Duration {
	return 5 * time.Second
}
