package widget

import "context"

type Widget interface {
	ID() string

	Init(ctx context.Context) error

	Update(ctx context.Context) error

	View() string

	Close() error
}
