package system

type CPUReader interface {
	CPUUsage() (float64, error)
}

type MemoryReader interface {
	MemoryUsage() (usedPercent float64, used uint64, total uint64, err error)
}

type DiskReader interface {
	DiskUsage() (usedPercent float64, total uint64, free uint64, err error)
}

type NetworkReader interface {
	NetworkUsage() (uint64, uint64, error)
}

type ProcessReader interface {
	TopProcesses(limit int) ([]Process, error)
}
