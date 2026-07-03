package widget

// Manager управляет всеми зарегистрированными виджетами.
type Manager interface {
	Register(w Widget) error
	Remove(id string)
	Get(id string) (Widget, bool)
	Widgets() []Widget
}
