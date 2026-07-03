package ram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeMetrics struct{}

func (f fakeMetrics) CPUUsage() (float64, error) {
	return 0, nil
}

func (f fakeMetrics) MemoryUsage() (float64, float64, error) {
	return 60.5, 8000, nil
}

func TestRAMUpdate(t *testing.T) {
	w := New(fakeMetrics{})

	err := w.Update(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, 60.5, w.state.UsedPercent)
}

func TestRAMView(t *testing.T) {
	w := New(fakeMetrics{})
	w.state.UsedPercent = 42.3

	view := w.View()

	assert.Contains(t, view, "42.3")
}
