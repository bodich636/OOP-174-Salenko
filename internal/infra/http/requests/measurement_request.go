package requests

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type MeasurementRequest struct {
	DeviceId uint64  `json:"deviceId"`
	RoomId   uint64  `json:"roomId"`
	Value    float64 `json:"value" validate:"required"`
}

func (r MeasurementRequest) ToDomainModel() (interface{}, error) {
	return domain.Measurement{
		DeviceId: r.DeviceId,
		RoomId:   r.RoomId,
		Value:    r.Value,
	}, nil
}

type MeasurementFilterRequest struct {
	CreatedDateFrom *time.Time `query:"createdDateFrom"`
	CreatedDateTo   *time.Time `query:"createdDateTo"`
	Sort            string     `query:"sort"`
}
