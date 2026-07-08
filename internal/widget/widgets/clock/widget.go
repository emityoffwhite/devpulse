package clock

import (
	"context"
	"fmt"
	"time"
)

type Widget struct {
	current string
	date    string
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
	now := time.Now()

	w.current = now.Format("15:04:05")
	w.date = now.Format("02 Jan 2006")

	return nil
}

func (w *Widget) View() string {
	return fmt.Sprintf(
		"%s\n%s",
		w.current,
		w.date,
	)
}

func (w *Widget) Close() error {
	return nil
}

func (w *Widget) RefreshInterval() time.Duration {
	return time.Second
}
