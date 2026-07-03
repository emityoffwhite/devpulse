package clock

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWidgetID(t *testing.T) {
	w := New()

	assert.Equal(t, "clock", w.ID())
}

func TestInit(t *testing.T) {
	w := New()

	assert.NoError(t, w.Init(context.Background()))
}

func TestViewReturnsTime(t *testing.T) {
	w := New()

	assert.NotEmpty(t, w.View())
}
