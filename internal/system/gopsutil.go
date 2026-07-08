package system

import (
	"sort"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"

	ps "github.com/shirou/gopsutil/v4/process"
)

type GopsutilMetrics struct {
	lastRx uint64
	lastTx uint64
	lastAt time.Time
}

func New() *GopsutilMetrics {
	return &GopsutilMetrics{}
}

func (g *GopsutilMetrics) CPUUsage() (float64, error) {
	values, err := cpu.Percent(0, false)
	if err != nil {
		return 0, err
	}

	if len(values) == 0 {
		return 0, nil
	}

	return values[0], nil
}

func (g *GopsutilMetrics) MemoryUsage() (float64, uint64, uint64, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0, err
	}

	return v.UsedPercent, v.Used, v.Total, nil
}

func (g *GopsutilMetrics) DiskUsage() (float64, uint64, uint64, error) {
	v, err := disk.Usage("/")
	if err != nil {
		return 0, 0, 0, err
	}

	return v.UsedPercent, v.Total, v.Free, nil
}

func (g *GopsutilMetrics) NetworkUsage() (uint64, uint64, error) {
	stats, err := net.IOCounters(false)
	if err != nil {
		return 0, 0, err
	}

	if len(stats) == 0 {
		return 0, 0, nil
	}

	now := time.Now()

	if g.lastAt.IsZero() {
		g.lastRx = stats[0].BytesRecv
		g.lastTx = stats[0].BytesSent
		g.lastAt = now
		return 0, 0, nil
	}

	elapsed := now.Sub(g.lastAt).Seconds()
	if elapsed <= 0 {
		return 0, 0, nil
	}

	download := uint64(float64(stats[0].BytesRecv-g.lastRx) / elapsed)
	upload := uint64(float64(stats[0].BytesSent-g.lastTx) / elapsed)

	g.lastRx = stats[0].BytesRecv
	g.lastTx = stats[0].BytesSent
	g.lastAt = now

	return download, upload, nil
}

func (g *GopsutilMetrics) TopProcesses(limit int) ([]Process, error) {
	procs, err := ps.Processes()
	if err != nil {
		return nil, err
	}

	items := make([]Process, 0)

	for _, p := range procs {
		name, err := p.Name()
		if err != nil || name == "" {
			continue
		}

		cpuPercent, err := p.CPUPercent()
		if err != nil {
			continue
		}

		items = append(items, Process{
			Name: name,
			CPU:  cpuPercent,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CPU > items[j].CPU
	})

	if len(items) > limit {
		items = items[:limit]
	}

	return items, nil
}
