package system

import "github.com/shirou/gopsutil/v4/cpu"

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
