package requests

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type DeviceRequest struct {
	RoomId      *uint64           `json:"roomId"`
	InvNumb     string            `json:"invNumb" validate:"required"`
	SerNumb     string            `json:"serNumb" validate:"required"`
	Char        string            `json:"char" validate:"required"`
	Category    domain.DeviceType `json:"category" validate:"required"`
	Units       string            `json:"units" validate:"required"`
	PowerConsum float64           `json:"powerConsum" validate:"required"`
}

func (r DeviceRequest) ToDomainModel() (interface{}, error) {
	return domain.Device{
		RoomId:      r.RoomId,
		InvNumb:     r.InvNumb,
		SerNumb:     r.SerNumb,
		Char:        r.Char,
		Category:    r.Category,
		Units:       r.Units,
		PowerConsum: r.PowerConsum,
	}, nil
}
