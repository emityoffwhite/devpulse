package event

import "time"

type Type string

const (
	EventCPUUpdated Type = "cpu.updated"
)

type Event struct {
	Type      Type
	Source    string
	Payload   any
	Timestamp time.Time
}
