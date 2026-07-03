package system

type CPUReader interface {
	CPUUsage() (float64, error)
}

type MemoryReader interface {
	MemoryUsage() (float64, float64, error)
}
