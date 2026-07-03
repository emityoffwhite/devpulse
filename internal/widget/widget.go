package widget

import "context"

type Widget interface {
	ID() string
	Title() string
	View() string
	Update(context.Context) error
	Init(context.Context) error
	Close() error
}
