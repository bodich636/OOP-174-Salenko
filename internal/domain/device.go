package domain

import (
	"time"
)

type Device struct {
	Id          uint64
	OrgId       uint64
	RoomId      *uint64
	Guid        string
	InvNumb     string
	SerNumb     string
	Char        string
	Category    DeviceType
	Units       string
	Status      Action
	History     []Event
	PowerConsum float64
	CreatedDate time.Time
	UpdatedDate time.Time
	DeletedDate *time.Time
}

type DeviceType string

const (
	Sensor   DeviceType = "SENSOR"
	Actuator DeviceType = "ACTUATOR"
)

//	InvNumb     string
//	SerNumb     string
//	Char        string
//	Category    DeviceType
