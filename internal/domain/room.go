package domain

import "time"

type Room struct {
	Id                 uint64
	OrgId              uint64
	Name               string
	Description        *string
	Devices            []Device
	ElectroConsumption float64
	CreatedDate        time.Time
	UpdatedDate        time.Time
	DeletedDate        *time.Time
}
