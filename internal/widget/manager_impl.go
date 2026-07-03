package widget

import (
	"errors"
)

var (
	ErrNilWidget       = errors.New("widget is nil")
	ErrDuplicateWidget = errors.New("widget already registered")
)

type manager struct {
	widgets map[string]Widget
	order   []string
}

func NewManager() Manager {
	return &manager{
		widgets: make(map[string]Widget),
		order:   make([]string, 0),
	}
}

func (m *manager) Register(w Widget) error {
	if w == nil {
		return ErrNilWidget
	}

	if _, exists := m.widgets[w.ID()]; exists {
		return ErrDuplicateWidget
	}

	m.widgets[w.ID()] = w
	m.order = append(m.order, w.ID())

	return nil
}

func (m *manager) Remove(id string) {
	delete(m.widgets, id)

	for i, widgetID := range m.order {
		if widgetID == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

func (m *manager) Get(id string) (Widget, bool) {
	w, ok := m.widgets[id]
	return w, ok
}

func (m *manager) Widgets() []Widget {
	result := make([]Widget, 0, len(m.order))

	for _, id := range m.order {
		result = append(result, m.widgets[id])
	}

	return result
}
