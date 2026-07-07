package registry

import (
	"github.com/emityoffwhite/devpulse/internal/widget"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/clock"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/cpu"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/disk"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/network"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/processes"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/ram"
)

func RegisterDefaults(r *Registry) {
	r.Register("clock", func(d Dependencies) widget.Widget {
		return clock.New()
	})

	r.Register("cpu", func(d Dependencies) widget.Widget {
		return cpu.New(d.System)
	})

	r.Register("ram", func(d Dependencies) widget.Widget {
		return ram.New(d.System)
	})

	r.Register("disk", func(d Dependencies) widget.Widget {
		return disk.New(d.System)
	})

	r.Register("network", func(d Dependencies) widget.Widget {
		return network.New(d.System)
	})

	r.Register("processes", func(d Dependencies) widget.Widget {
		return processes.New(d.System)
	})
}
