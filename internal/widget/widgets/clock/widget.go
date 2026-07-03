package clock

import (
	"context"
	"time"
)

type Widget struct {
	current string
}

func New() *Widget {
	return &Widget{
		current: time.Now().Format("15:04:05"),
	}
}

func (w *Widget) ID() string {
	return "clock"
}

func (w *Widget) Title() string {
	return "Clock"
}

func (w *Widget) Init(context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	w.current = time.Now().Format("15:04:05")
	return nil
}

func (w *Widget) View() string {
	return w.current
}

func (w *Widget) Close() error {
	return nil
}
