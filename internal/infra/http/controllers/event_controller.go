package controllers

import (
	"errors"
	"log"
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type EventController struct {
	eventService app.EventService
}

func NewEventController(ev app.EventService) EventController {
	return EventController{
		eventService: ev,
	}
}

func (c EventController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ev, err := requests.Bind(r, requests.EventRequest{}, domain.Event{})
		if err != nil {
			log.Printf("EventController.Save(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		ev.RoomId = room.Id
		ev.DeviceId = device.Id

		ev, err = c.eventService.Save(ev)
		if err != nil {
			log.Printf("eventController.Save(c.eventService.Save): %s", err)
			InternalServerError(w, err)
			return
		}

		eventDto := resources.EventDto{}
		eventDto = eventDto.DomainToDto(ev)
		Success(w, eventDto)
	}
}

func (c EventController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		event := r.Context().Value(EventKey).(domain.Event)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		newEvent, err := requests.Bind(r,
			requests.EventRequest{},
			domain.Event{})
		if err != nil {
			log.Printf("EventController.Update(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		event.Action = newEvent.Action

		event, err = c.eventService.Update(event)
		if err != nil {
			log.Printf("eventController.Update(c.eventService.Update): %s", err)
			InternalServerError(w, err)
			return
		}

		Success(w, resources.EventDto{}.DomainToDto(event))
	}
}

func (c EventController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		event := r.Context().Value(EventKey).(domain.Event)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		err := c.eventService.Delete(event.Id)
		if err != nil {
			log.Printf("eventService.Delete(s.eventRepo.Delete): %s", err)
			return
		}

		noContent(w)
	}
}

func (c EventController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		event := r.Context().Value(EventKey).(domain.Event)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		Success(w, resources.EventDto{}.DomainToDto(event))
	}
}
