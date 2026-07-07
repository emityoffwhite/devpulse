package widget

import (
	"context"
	"time"
)

type Widget interface {
	ID() string
	Title() string
	View() string
	Update(context.Context) error
	Init(context.Context) error
	Close() error
	RefreshInterval() time.Duration
}
