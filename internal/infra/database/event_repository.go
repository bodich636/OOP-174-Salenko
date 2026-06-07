package database

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/upper/db/v4"
)

const eventTableName = "events"

type Event struct {
	Id          uint64        `db:"id,omitempty"`
	DeviceId    uint64        `db:"device_id"`
	RoomId      uint64        `db:"room_id"`
	Action      domain.Action `db:"action"`
	CreatedDate time.Time     `db:"created_date"`
	UpdatedDate time.Time     `db:"updated_date"`
	DeletedDate *time.Time    `db:"deleted_date"`
}

type EventRepository interface {
	Save(o domain.Event) (domain.Event, error)
	FindByEvId(eId uint64) (domain.Event, error)
	FindByDevId(dId uint64) ([]domain.Event, error)
	FindByRoomId(rId uint64) ([]domain.Event, error)
	Update(o domain.Event) (domain.Event, error)
	Delete(id uint64) error
}

type eventRepository struct {
	coll db.Collection
	sess db.Session
}

func NewEventRepository(session db.Session) EventRepository {
	return eventRepository{
		coll: session.Collection(eventTableName),
		sess: session,
	}
}

func (e eventRepository) Save(o domain.Event) (domain.Event, error) {
	ev := e.mapDomainToModel(o)
	now := time.Now()
	ev.CreatedDate = now
	ev.UpdatedDate = now

	err := e.coll.InsertReturning(&ev)
	if err != nil {
		return domain.Event{}, err
	}

	o = e.mapModelToDomain(ev)
	return o, nil
}

func (e eventRepository) FindByEvId(eId uint64) (domain.Event, error) {
	var ev Event

	err := e.coll.
		Find(db.Cond{"id": eId, "deleted_date": nil}).
		One(&ev)
	if err != nil {
		return domain.Event{}, err
	}

	o := e.mapModelToDomain(ev)
	return o, nil
}

func (e eventRepository) FindByDevId(dId uint64) ([]domain.Event, error) {
	var events []Event

	err := e.coll.Find(db.Cond{"device_id": dId, "deleted_date": nil}).All(&events)
	if err != nil {
		return nil, err
	}

	evs := e.mapModelToDomainCollection(events)
	return evs, nil
}

func (e eventRepository) FindByRoomId(rId uint64) ([]domain.Event, error) {
	var events []Event

	err := e.coll.Find(db.Cond{"room_id": rId, "deleted_date": nil}).All(&events)
	if err != nil {
		return nil, err
	}

	evs := e.mapModelToDomainCollection(events)
	return evs, nil
}

func (e eventRepository) Update(o domain.Event) (domain.Event, error) {
	ev := e.mapDomainToModel(o)
	ev.UpdatedDate = time.Now()

	err := e.coll.
		Find(db.Cond{"id": o.Id, "deleted_date": nil}).
		Update(&ev)
	if err != nil {
		return domain.Event{}, err
	}

	o = e.mapModelToDomain(ev)
	return o, nil
}

func (e eventRepository) Delete(id uint64) error {
	return e.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{"deleted_date": time.Now()})
}

func (e eventRepository) mapDomainToModel(ev domain.Event) Event {
	return Event{
		Id:          ev.Id,
		DeviceId:    ev.DeviceId,
		RoomId:      ev.RoomId,
		Action:      ev.Action,
		CreatedDate: ev.CreatedDate,
		UpdatedDate: ev.UpdatedDate,
		DeletedDate: ev.DeletedDate,
	}
}

func (e eventRepository) mapModelToDomain(ev Event) domain.Event {
	return domain.Event{
		Id:          ev.Id,
		DeviceId:    ev.DeviceId,
		RoomId:      ev.RoomId,
		Action:      ev.Action,
		CreatedDate: ev.CreatedDate,
		UpdatedDate: ev.UpdatedDate,
		DeletedDate: ev.DeletedDate,
	}
}

func (e eventRepository) mapModelToDomainCollection(events []Event) []domain.Event {
	evs := make([]domain.Event, len(events))
	for i := range events {
		evs[i] = e.mapModelToDomain(events[i])
	}
	return evs
}
