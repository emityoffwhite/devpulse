package event

type Handler func(Event)

type Bus interface {
	Publish(Event)
	Subscribe(Type, Handler)
	Close()
}
