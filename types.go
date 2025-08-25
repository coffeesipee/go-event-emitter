package event_emitter

type EventHandler func(args ...any)

type Handler struct {
	Handler EventHandler
	Once    bool
}

type Job struct {
	Handler EventHandler
	Args    []any
}
