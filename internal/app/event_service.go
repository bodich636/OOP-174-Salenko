package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type eventService struct {
	eventRepo database.EventRepository
}

type EventService interface {
	Save(o domain.Event) (domain.Event, error)
	Update(o domain.Event) (domain.Event, error)
	Delete(id uint64) error
	Find(eId uint64) (interface{}, error)
}

func NewEventService(ev database.EventRepository) EventService {
	return eventService{
		eventRepo: ev,
	}
}

func (s eventService) Save(o domain.Event) (domain.Event, error) {
	ev, err := s.eventRepo.Save(o)
	if err != nil {
		log.Printf("eventeService.Save(s.eventRepo.Save): %s", err)
		return domain.Event{}, err
	}
	return ev, nil
}

func (s eventService) Update(o domain.Event) (domain.Event, error) {
	ev, err := s.eventRepo.Update(o)
	if err != nil {
		log.Printf("eventService.Update(s.eventRepo.Update): %s", err)
		return domain.Event{}, err
	}

	return ev, nil
}

func (s eventService) Delete(id uint64) error {
	err := s.eventRepo.Delete(id)
	if err != nil {
		log.Printf("eventService.Delete(s.eventRepo.Delete): %s", err)
		return err
	}

	return nil
}

func (s eventService) Find(eId uint64) (interface{}, error) {
	ev, err := s.eventRepo.FindByEvId(eId)
	if err != nil {
		log.Printf("eventService.FindByEventId(s.eventRepo.FindByEventId): %s", err)
		return nil, err
	}
	return ev, nil
}
