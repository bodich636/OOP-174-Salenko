package resources

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type RoomDto struct {
	Id                 uint64      `json:"id"`
	OrgId              uint64      `json:"orgId"`
	Name               string      `json:"name"`
	Description        *string     `json:"description,omitempty"`
	ElectroConsumption float64     `json:"electroConsumption"`
	Devices            []DeviceDto `json:"devices"`
}

func (d RoomDto) DomainToDto(o domain.Room) RoomDto {
	devices := DeviceDto{}.DomainToDtoCollection(o.Devices)
	return RoomDto{
		Id:                 o.Id,
		OrgId:              o.OrgId,
		Name:               o.Name,
		Description:        o.Description,
		ElectroConsumption: o.ElectroConsumption,
		Devices:            devices,
	}
}

func (d RoomDto) DomainToDtoCollection(rms []domain.Room) []RoomDto {
	rmsDto := make([]RoomDto, len(rms))
	for i := range rms {
		rmsDto[i] = d.DomainToDto(rms[i])
	}
	return rmsDto
}
