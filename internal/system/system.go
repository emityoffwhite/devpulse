package system

type CPUReader interface {
	CPUUsage() (float64, error)
}

type MemoryReader interface {
	MemoryUsage() (float64, float64, error)
}

type DiskReader interface {
	DiskUsage() (usedPercent float64, total uint64, free uint64, err error)
}
