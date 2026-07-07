package registry

import (
	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/widget"
)

type Dependencies struct {
	System *system.GopsutilMetrics
}

type Factory func(Dependencies) widget.Widget

type Entry struct {
	ID      string
	Factory Factory
}

type Registry struct {
	entries []Entry
}

func New() *Registry {
	return &Registry{}
}

func (r *Registry) Register(id string, factory Factory) {
	r.entries = append(r.entries, Entry{
		ID:      id,
		Factory: factory,
	})
}

func (r *Registry) Build(
	deps Dependencies,
	enabled []string,
) []widget.Widget {
	widgets := make([]widget.Widget, 0, len(r.entries))

	for _, entry := range r.entries {

		if !contains(enabled, entry.ID) {
			continue
		}

		widgets = append(
			widgets,
			entry.Factory(deps),
		)
	}

	return widgets
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
