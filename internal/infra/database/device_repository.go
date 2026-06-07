package database

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/google/uuid"
	"github.com/upper/db/v4"
)

const deviceTableName = "devices"

type Device struct {
	Id          uint64            `db:"id,omitempty"`
	OrgId       uint64            `db:"organization_id"`
	RoomId      *uint64           `db:"room_id"`
	Guid        string            `db:"guid"`
	InvNumb     string            `db:"inventory_number"`
	SerNumb     string            `db:"serial_number"`
	Char        string            `db:"characteristics"`
	Category    domain.DeviceType `db:"category"`
	Units       string            `db:"units"`
	PowerConsum float64           `db:"power_consumption"`
	CreatedDate time.Time         `db:"created_date"`
	UpdatedDate time.Time         `db:"updated_date"`
	DeletedDate *time.Time        `db:"deleted_date"`
}
type DeviceRepository interface {
	FindByDevId(dId uint64) (domain.Device, error)
	FindByRoomId(rId uint64) ([]domain.Device, error)
	FindByOrgId(oId uint64) ([]domain.Device, error)
	Save(o domain.Device) (domain.Device, error)
	Update(o domain.Device) (domain.Device, error)
	Delete(id uint64) error
}

type deviceRepository struct {
	coll db.Collection
	sess db.Session
}

func NewDeviceRepository(session db.Session) DeviceRepository {
	return deviceRepository{
		coll: session.Collection(deviceTableName),
		sess: session,
	}
}

func (d deviceRepository) Save(o domain.Device) (domain.Device, error) {
	dv := d.mapDomainToModel(o)
	now := time.Now()
	dv.CreatedDate = now
	dv.UpdatedDate = now
	dv.Guid = uuid.NewString()

	err := d.coll.InsertReturning(&dv)
	if err != nil {
		return domain.Device{}, err
	}

	o = d.mapModelToDomain(dv)
	return o, nil
}

func (d deviceRepository) FindByDevId(dId uint64) (domain.Device, error) {
	var dv Device

	err := d.coll.
		Find(db.Cond{"id": dId, "deleted_date": nil}).
		One(&dv)
	if err != nil {
		return domain.Device{}, err
	}

	o := d.mapModelToDomain(dv)
	return o, nil
}

func (d deviceRepository) FindByRoomId(rId uint64) ([]domain.Device, error) {
	var devices []Device

	err := d.coll.Find(db.Cond{"room_id": rId, "deleted_date": nil}).All(&devices)
	if err != nil {
		return nil, err
	}

	dvs := d.mapModelToDomainCollection(devices)
	return dvs, nil
}

func (d deviceRepository) FindByOrgId(oId uint64) ([]domain.Device, error) {
	var devices []Device

	err := d.coll.Find(db.Cond{"organization_id": oId, "deleted_date": nil}).All(&devices)
	if err != nil {
		return nil, err
	}

	dvs := d.mapModelToDomainCollection(devices)
	return dvs, nil
}

func (d deviceRepository) Update(o domain.Device) (domain.Device, error) {
	dv := d.mapDomainToModel(o)
	dv.UpdatedDate = time.Now()

	err := d.coll.
		Find(db.Cond{"id": o.Id, "deleted_date": nil}).
		Update(&dv)
	if err != nil {
		return domain.Device{}, err
	}

	o = d.mapModelToDomain(dv)
	return o, nil
}

func (d deviceRepository) Delete(id uint64) error {
	return d.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{"deleted_date": time.Now()})
}

func (d deviceRepository) mapModelToDomain(dv Device) domain.Device {
	return domain.Device{
		Id:          dv.Id,
		OrgId:       dv.OrgId,
		RoomId:      dv.RoomId,
		Guid:        dv.Guid,
		InvNumb:     dv.InvNumb,
		SerNumb:     dv.SerNumb,
		Char:        dv.Char,
		Category:    dv.Category,
		Units:       dv.Units,
		PowerConsum: dv.PowerConsum,
		CreatedDate: dv.CreatedDate,
		UpdatedDate: dv.UpdatedDate,
		DeletedDate: dv.DeletedDate,
	}
}

func (d deviceRepository) mapDomainToModel(dv domain.Device) Device {
	return Device{
		Id:          dv.Id,
		OrgId:       dv.OrgId,
		RoomId:      dv.RoomId,
		Guid:        dv.Guid,
		InvNumb:     dv.InvNumb,
		SerNumb:     dv.SerNumb,
		Char:        dv.Char,
		Category:    dv.Category,
		Units:       dv.Units,
		PowerConsum: dv.PowerConsum,
		CreatedDate: dv.CreatedDate,
		UpdatedDate: dv.UpdatedDate,
		DeletedDate: dv.DeletedDate,
	}
}

func (d deviceRepository) mapModelToDomainCollection(devices []Device) []domain.Device {
	dvs := make([]domain.Device, len(devices))
	for i := range devices {
		dvs[i] = d.mapModelToDomain(devices[i])
	}
	return dvs
}
