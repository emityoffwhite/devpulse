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

func (fakeMetrics) MemoryUsage() (float64, uint64, uint64, error) {
	return 42,
		8 * 1024 * 1024 * 1024,
		16 * 1024 * 1024 * 1024,
		nil
}

func TestRAMUpdate(t *testing.T) {
	w := New(fakeMetrics{})

	err := w.Update(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, 42.0, w.state.Usage)
}

func TestRAMView(t *testing.T) {
	w := New(fakeMetrics{})
	w.state.Usage = 42.3

	view := w.View()

	assert.Contains(t, view, "42.3")
}
