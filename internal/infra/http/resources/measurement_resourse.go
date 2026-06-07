package resources

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type MeasurementDto struct {
	Id       uint64  `json:"id"`
	DeviceId uint64  `json:"deviceId"`
	RoomId   uint64  `json:"roomId"`
	Value    float64 `json:"value"`
}

func (md MeasurementDto) DomainToDto(m domain.Measurement) MeasurementDto {
	return MeasurementDto{
		Id:       m.Id,
		DeviceId: m.DeviceId,
		RoomId:   m.RoomId,
		Value:    m.Value,
	}
}
