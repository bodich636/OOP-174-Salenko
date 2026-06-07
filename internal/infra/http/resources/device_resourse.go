package resources

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type DeviceDto struct {
	Id          uint64            `json:"id"`
	OrgId       uint64            `json:"orgId"`
	RoomId      *uint64           `json:"roomId,omitempty"`
	Guid        string            `json:"guid"`
	InvNumb     string            `json:"invNumb"`
	SerNumb     string            `json:"serNumb"`
	Char        string            `json:"char"`
	Category    domain.DeviceType `json:"category"`
	Units       string            `json:"units"`
	PowerConsum float64           `json:"powerConsum"`
	Status      domain.Action     `json:"status"`
	History     []EventDto        `json:"history"`
}

func (d DeviceDto) DomainToDto(o domain.Device) DeviceDto {
	events := EventDto{}.DomainToDtoCollection(o.History)
	return DeviceDto{
		Id:          o.Id,
		OrgId:       o.OrgId,
		RoomId:      o.RoomId,
		Guid:        o.Guid,
		InvNumb:     o.InvNumb,
		SerNumb:     o.SerNumb,
		Char:        o.Char,
		Category:    o.Category,
		Units:       o.Units,
		PowerConsum: o.PowerConsum,
		History:     events,
		Status:      o.Status,
	}
}

func (d DeviceDto) DomainToDtoCollection(dvs []domain.Device) []DeviceDto {
	dvsDto := make([]DeviceDto, len(dvs))
	for i := range dvs {
		dvsDto[i] = d.DomainToDto(dvs[i])
	}
	return dvsDto
}
