package database

import (
	"fmt"
	"math"
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/upper/db/v4"
)

const measurementTableName = "measurements"

type Measurement struct {
	Id          uint64     `db:"id,omitempty"`
	DeviceId    uint64     `db:"device_id"`
	RoomId      uint64     `db:"room_id"`
	Value       float64    `db:"value"`
	CreatedDate time.Time  `db:"created_date"`
	UpdatedDate time.Time  `db:"updated_date"`
	DeletedDate *time.Time `db:"deleted_date"`
}

type measurementRepository struct {
	coll db.Collection
	sess db.Session
}

type MeasurementRepository interface {
	Save(o domain.Measurement) (domain.Measurement, error)
	FindList(p domain.Pagination, mf domain.MeasurementFilters) (domain.Measurements, error)
	FindByMesId(mId uint64) (domain.Measurement, error)
	Update(o domain.Measurement) (domain.Measurement, error)
	Delete(id uint64) error
}

func NewMeasurementRepository(session db.Session) MeasurementRepository {
	return measurementRepository{
		sess: session,
		coll: session.Collection(measurementTableName),
	}
}

func (m measurementRepository) Save(o domain.Measurement) (domain.Measurement, error) {
	ms := m.mapDomainToModel(o)
	now := time.Now()
	ms.CreatedDate = now
	ms.UpdatedDate = now

	err := m.coll.InsertReturning(&ms)
	if err != nil {
		return domain.Measurement{}, err
	}

	o = m.mapModelToDomain(ms)
	return o, nil
}

func (m measurementRepository) FindByMesId(mId uint64) (domain.Measurement, error) {
	var ms Measurement

	err := m.coll.
		Find(db.Cond{"id": mId, "deleted_date": nil}).
		One(&ms)
	if err != nil {
		return domain.Measurement{}, err
	}

	o := m.mapModelToDomain(ms)
	return o, nil
}

func (r measurementRepository) FindList(
	p domain.Pagination,
	mf domain.MeasurementFilters,
) (domain.Measurements, error) {
	var ms []Measurement

	if mf.DeviceId == 0 {
		return domain.Measurements{}, fmt.Errorf("device_id is required")
	}

	if mf.RoomId == 0 {
		return domain.Measurements{}, fmt.Errorf("room_id is required")
	}

	if p.Page == 0 {
		p.Page = 1
	}

	if p.CountPerPage == 0 {
		p.CountPerPage = 20
	}

	query := r.coll.
		Find(db.Cond{
			"device_id":    mf.DeviceId,
			"room_id":      mf.RoomId,
			"deleted_date": nil,
		})

	if mf.CreatedDateFrom != nil {
		query = query.And("created_date >= ?", *mf.CreatedDateFrom)
	}

	if mf.CreatedDateTo != nil {
		query = query.And("created_date <= ?", *mf.CreatedDateTo)
	}

	switch mf.Sort {
	case "created_date":
		query = query.OrderBy("created_date")
	case "-created_date":
		query = query.OrderBy("-created_date")
	case "value":
		query = query.OrderBy("value")
	case "-value":
		query = query.OrderBy("-value")
	default:
		query = query.OrderBy("-created_date")
	}

	res := query.Paginate(uint(p.CountPerPage))

	err := res.Page(uint(p.Page)).All(&ms)
	if err != nil {
		return domain.Measurements{}, err
	}

	measurements := r.mapModelToDomainPagination(ms)

	totalCount, err := res.TotalEntries()
	if err != nil {
		return domain.Measurements{}, err
	}

	measurements.Total = totalCount
	measurements.Pages = uint(math.Ceil(float64(measurements.Total) / float64(p.CountPerPage)))

	return measurements, nil
}

func (m measurementRepository) Update(o domain.Measurement) (domain.Measurement, error) {
	ms := m.mapDomainToModel(o)
	ms.UpdatedDate = time.Now()

	err := m.coll.
		Find(db.Cond{"id": o.Id, "deleted_date": nil}).
		Update(&ms)
	if err != nil {
		return domain.Measurement{}, err
	}

	o = m.mapModelToDomain(ms)
	return o, nil
}

func (m measurementRepository) Delete(id uint64) error {
	return m.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{"deleted_date": time.Now()})
}

func (r measurementRepository) mapModelToDomainPagination(ms []Measurement) domain.Measurements {
	measurements := make([]domain.Measurement, 0, len(ms))

	for _, m := range ms {
		measurements = append(measurements, domain.Measurement{
			Id:          m.Id,
			DeviceId:    m.DeviceId,
			RoomId:      m.RoomId,
			Value:       m.Value,
			CreatedDate: m.CreatedDate,
			UpdatedDate: m.UpdatedDate,
			DeletedDate: m.DeletedDate,
		})
	}

	return domain.Measurements{
		Items: measurements,
	}
}

func (m measurementRepository) mapDomainToModel(ms domain.Measurement) Measurement {
	return Measurement{
		Id:          ms.Id,
		DeviceId:    ms.DeviceId,
		RoomId:      ms.RoomId,
		Value:       ms.Value,
		CreatedDate: ms.CreatedDate,
		UpdatedDate: ms.UpdatedDate,
		DeletedDate: ms.DeletedDate,
	}
}

func (m measurementRepository) mapModelToDomain(ms Measurement) domain.Measurement {
	return domain.Measurement{
		Id:          ms.Id,
		DeviceId:    ms.DeviceId,
		RoomId:      ms.RoomId,
		Value:       ms.Value,
		CreatedDate: ms.CreatedDate,
		UpdatedDate: ms.UpdatedDate,
		DeletedDate: ms.DeletedDate,
	}
}
