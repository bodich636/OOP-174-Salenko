package resources

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type EventDto struct {
	Action      domain.Action `json:"action"`
	CreatedDate time.Time     `json:"created_date"`
	UpdatedDate time.Time     `json:"updated_date"`
}

func (d EventDto) DomainToDto(o domain.Event) EventDto {
	return EventDto{
		Action:      o.Action,
		CreatedDate: o.CreatedDate,
		UpdatedDate: o.UpdatedDate,
	}
}

func (d EventDto) DomainToDtoCollection(evs []domain.Event) []EventDto {
	evsDto := make([]EventDto, len(evs))
	for i := range evs {
		evsDto[i] = d.DomainToDto(evs[i])
	}
	return evsDto
}

//func (d EventDto) DtoToDomainTo(o EventDto) domain.Event {
//	return domain.Event{
//		Action: o.Action,
//	}
//}
//
