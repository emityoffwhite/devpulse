package widget

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockWidget struct {
	id string
}

func (m *mockWidget) RefreshInterval() time.Duration {
	return time.Second
}

func (m *mockWidget) ID() string {
	return m.id
}

func (m *mockWidget) Title() string {
	return m.id
}

func (m *mockWidget) Init(context.Context) error {
	return nil
}

func (m *mockWidget) Update(context.Context) error {
	return nil
}

func (m *mockWidget) View() string {
	return ""
}

func (m *mockWidget) Close() error {
	return nil
}

func TestRegisterWidget(t *testing.T) {
	manager := NewManager()

	err := manager.Register(&mockWidget{id: "cpu"})

	require.NoError(t, err)
	assert.Len(t, manager.Widgets(), 1)
}

func TestRegisterNilWidget(t *testing.T) {
	manager := NewManager()

	err := manager.Register(nil)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNilWidget)
}

func TestRegisterDuplicateWidget(t *testing.T) {
	manager := NewManager()

	first := &mockWidget{id: "cpu"}
	second := &mockWidget{id: "cpu"}

	require.NoError(t, manager.Register(first))

	err := manager.Register(second)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDuplicateWidget)
}

func TestGetWidget(t *testing.T) {
	manager := NewManager()

	cpu := &mockWidget{id: "cpu"}

	require.NoError(t, manager.Register(cpu))

	w, ok := manager.Get("cpu")

	assert.True(t, ok)
	assert.Equal(t, cpu, w)
}

func TestGetUnknownWidget(t *testing.T) {
	manager := NewManager()

	_, ok := manager.Get("unknown")

	assert.False(t, ok)
}

func TestRemoveWidget(t *testing.T) {
	manager := NewManager()

	cpu := &mockWidget{id: "cpu"}

	require.NoError(t, manager.Register(cpu))

	manager.Remove("cpu")

	_, ok := manager.Get("cpu")

	assert.False(t, ok)
	assert.Len(t, manager.Widgets(), 0)
}

func TestWidgetsOrder(t *testing.T) {
	manager := NewManager()

	require.NoError(t, manager.Register(&mockWidget{id: "cpu"}))
	require.NoError(t, manager.Register(&mockWidget{id: "ram"}))
	require.NoError(t, manager.Register(&mockWidget{id: "clock"}))

	widgets := manager.Widgets()

	require.Len(t, widgets, 3)

	assert.Equal(t, "cpu", widgets[0].ID())
	assert.Equal(t, "ram", widgets[1].ID())
	assert.Equal(t, "clock", widgets[2].ID())
}
