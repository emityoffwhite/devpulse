package ui

import (
	"fmt"
	"strings"
)

func StatusBar(width int,
	version string,
	widgets int,
	updated string) string {
	return fmt.Sprintf(
		"%s\nDevPulse %s │ Widgets: %d │ Updated: %s │ [r] Refresh │ [q] Quit",
		strings.Repeat("─", width),
		version,
		widgets,
		updated,
	)
}
