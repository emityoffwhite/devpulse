package processes

import (
	"context"
	"fmt"
	"strings"

	"github.com/emityoffwhite/devpulse/internal/system"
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
		return "No data"
	}

	var lines []string

	for _, p := range w.state.Items {
		name := shortenName(p.Name)

		lines = append(lines,
			fmt.Sprintf("%-14s %5.1f%%", name, p.CPU),
		)
	}

	return strings.Join(lines, "\n")
}

func (w *Widget) Close() error {
	return nil
}

func shortenName(name string) string {
	switch name {
	case "chrome.exe":
		return "Chrome"

	case "discord.exe":
		return "Discord"

	case "goland64.exe":
		return "GoLand"

	case "Code.exe":
		return "VS Code"

	case "explorer.exe":
		return "Explorer"

	case "System Idle Process":
		return "Idle"
	}

	if len(name) > 14 {
		return name[:11] + "..."
	}

	return name
}
