package system

import (
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

type GopsutilMetrics struct{}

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

func (g *GopsutilMetrics) MemoryUsage() (float64, float64, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, err
	}

	return v.UsedPercent, float64(v.Total), nil
}
