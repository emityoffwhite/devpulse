package cpu

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeMetrics struct{}

func (f fakeMetrics) CPUUsage() (float64, error) {
	return 42.5, nil
}

func (f fakeMetrics) MemoryUsage() (float64, float64, error) {
	return 0, 0, nil
}

func TestCPUWidgetUpdate(t *testing.T) {
	w := New(fakeMetrics{})

	err := w.Update(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, 42.5, w.state.Usage)
}

func TestCPUWidgetView(t *testing.T) {
	w := New(fakeMetrics{})
	w.state.Usage = 55.5

	view := w.View()

	assert.Contains(t, view, "55.5")
}
