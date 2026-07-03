package system

type Metrics interface {
	CPUUsage() (float64, error)
}
