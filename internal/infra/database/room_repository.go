package database

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/upper/db/v4"
)

const roomTableName = "rooms"

type Room struct {
	Id          uint64     `db:"id,omitempty"`
	OrgId       uint64     `db:"organization_id"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	CreatedDate time.Time  `db:"created_date"`
	UpdatedDate time.Time  `db:"updated_date"`
	DeletedDate *time.Time `db:"deleted_date"`
}

type RoomRepository interface {
	FindByOrgId(oId uint64) ([]domain.Room, error)
	FindByRoomId(rId uint64) (domain.Room, error)
	Save(o domain.Room) (domain.Room, error)
	Update(o domain.Room) (domain.Room, error)
	Delete(id uint64) error
}

type roomRepository struct {
	coll db.Collection
	sess db.Session
}

func NewRoomRepository(session db.Session) RoomRepository {
	return roomRepository{
		coll: session.Collection(roomTableName),
		sess: session,
	}
}

func (r roomRepository) FindByOrgId(oId uint64) ([]domain.Room, error) {
	var rooms []Room

	err := r.coll.Find(db.Cond{"organization_id": oId, "deleted_date": nil}).All(&rooms)
	if err != nil {
		return nil, err
	}

	rms := r.mapModelToDomainCollection(rooms)
	return rms, nil
}

func (r roomRepository) FindByRoomId(rId uint64) (domain.Room, error) {
	var rm Room

	err := r.coll.
		Find(db.Cond{"id": rId, "deleted_date": nil}).
		One(&rm)
	if err != nil {
		return domain.Room{}, err
	}

	o := r.mapModelToDomain(rm)
	return o, nil
}

func (r roomRepository) Save(o domain.Room) (domain.Room, error) {
	rm := r.mapDomainToModel(o)
	now := time.Now()
	rm.CreatedDate = now
	rm.UpdatedDate = now

	err := r.coll.InsertReturning(&rm)
	if err != nil {
		return domain.Room{}, err
	}

	o = r.mapModelToDomain(rm)
	return o, nil
}

func (r roomRepository) Update(o domain.Room) (domain.Room, error) {
	rm := r.mapDomainToModel(o)
	rm.UpdatedDate = time.Now()

	err := r.coll.
		Find(db.Cond{"id": o.Id, "deleted_date": nil}).
		Update(&rm)
	if err != nil {
		return domain.Room{}, err
	}

	o = r.mapModelToDomain(rm)
	return o, nil
}

func (r roomRepository) Delete(id uint64) error {
	return r.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{"deleted_date": time.Now()})
}

func (r roomRepository) mapDomainToModel(rm domain.Room) Room {
	return Room{
		Id:          rm.Id,
		OrgId:       rm.OrgId,
		Name:        rm.Name,
		Description: rm.Description,
		CreatedDate: rm.CreatedDate,
		UpdatedDate: rm.UpdatedDate,
		DeletedDate: rm.DeletedDate,
	}
}

func (r roomRepository) mapModelToDomain(rm Room) domain.Room {
	return domain.Room{
		Id:          rm.Id,
		OrgId:       rm.OrgId,
		Name:        rm.Name,
		Description: rm.Description,
		CreatedDate: rm.CreatedDate,
		UpdatedDate: rm.UpdatedDate,
		DeletedDate: rm.DeletedDate,
	}
}

func (r roomRepository) mapModelToDomainCollection(rooms []Room) []domain.Room {
	rms := make([]domain.Room, len(rooms))
	for i := range rooms {
		rms[i] = r.mapModelToDomain(rooms[i])
	}
	return rms
}
