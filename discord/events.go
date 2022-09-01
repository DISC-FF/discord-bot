package discord

import "github.com/bwmarrin/discordgo"

type (
	EventHandler interface {
		GetFunc() interface{}
		RunOnlyOnce() bool
	}

	eventHandler struct {
		f    interface{}
		once bool
	}
)

func (handler *eventHandler) GetFunc() interface{} {
	return handler.f
}

func (handler *eventHandler) RunOnlyOnce() bool {
	return handler.once
}

func AddEventHandler[E any](f func(session *discordgo.Session, evt E)) {
	if session != nil {
		session.AddHandler(f)
	} else {
		handlers = append(handlers, &eventHandler{
			f: f, once: false,
		})
	}
}

func AddEventHandlerOnce[E any](f func(session *discordgo.Session, evt E)) {
	if session != nil {
		session.AddHandlerOnce(f)
	} else {
		handlers = append(handlers, &eventHandler{
			f: f, once: true,
		})
	}
}
