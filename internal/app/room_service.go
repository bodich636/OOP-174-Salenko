package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type roomService struct {
	roomRepo   database.RoomRepository
	deviceRepo database.DeviceRepository
	eventRepo  database.EventRepository
}

type RoomService interface {
	Save(o domain.Room) (domain.Room, error)
	Update(o domain.Room) (domain.Room, error)
	Delete(id uint64) error
	Find(rId uint64) (interface{}, error)
	CurrentDevicesStatusCollection(devices []domain.Device) ([]domain.Device, error)
}

func NewRoomService(rm database.RoomRepository, dv database.DeviceRepository, ev database.EventRepository) RoomService {
	return roomService{
		roomRepo:   rm,
		deviceRepo: dv,
		eventRepo:  ev,
	}
}

func (s roomService) Save(o domain.Room) (domain.Room, error) {
	rm, err := s.roomRepo.Save(o)
	if err != nil {
		log.Printf("roomService.Save(s.roomRepo.Save): %s", err)
		return domain.Room{}, err
	}

	return rm, nil
}

func (s roomService) Update(o domain.Room) (domain.Room, error) {
	rm, err := s.roomRepo.Update(o)
	if err != nil {
		log.Printf("roomService.Update(s.roomRepo.Update): %s", err)
		return domain.Room{}, err
	}

	return rm, nil
}

func (s roomService) Delete(id uint64) error {
	err := s.roomRepo.Delete(id)
	if err != nil {
		log.Printf("roomService.Delete(s.roomRepo.Delete): %s", err)
		return err
	}

	return nil
}

func (s roomService) Find(rId uint64) (interface{}, error) {
	rm, err := s.roomRepo.FindByRoomId(rId)
	if err != nil {
		log.Printf("roomService.FindByRoomId(s.roomRepo.FindByRoomId): %s", err)
		return nil, err
	}

	rm.Devices, err = s.deviceRepo.FindByRoomId(rm.Id)
	if err != nil {
		log.Printf("roomService.FindDevice(s.deviceRepo.FindByRoomId): %s", err)
		return nil, err
	}

	statusTransfer, err := s.CurrentDevicesStatusCollection(rm.Devices)

	var totalPower float64

	for _, device := range statusTransfer {
		if device.Status == domain.On {
			totalPower += device.PowerConsum
		}
	}
	for i := range rm.Devices {
		dv, err := s.OnlyCurrentDeviceStatus(rm.Devices[i])
		if err != nil {
			return nil, err
		}

		rm.Devices[i] = dv
	}
	rm.ElectroConsumption = totalPower

	return rm, nil
}

func (s roomService) CurrentDeviceStatus(o domain.Device) (domain.Device, error) {
	dv := o
	var err error
	dv.History, err = s.eventRepo.FindByDevId(dv.Id)
	if err != nil {
		log.Printf("deviceService.FindByDevId(s.eventRepo.FindByDevId): %s", err)
		return domain.Device{}, err
	}

	if len(dv.History) > 0 {
		latest := dv.History[0]

		for _, event := range dv.History[1:] {
			if event.CreatedDate.After(latest.CreatedDate) {
				latest = event
			}
		}

		dv.Status = latest.Action
	}
	if dv.Status == "" {
		dv.Status = domain.Off
	}
	return dv, nil
}

func (s roomService) CurrentDevicesStatusCollection(devices []domain.Device) ([]domain.Device, error) {
	result := make([]domain.Device, 0, len(devices))

	for _, device := range devices {
		dv, err := s.CurrentDeviceStatus(device)
		if err != nil {
			return nil, err
		}

		result = append(result, dv)
	}

	return result, nil
}

func (s roomService) OnlyCurrentDeviceStatus(o domain.Device) (domain.Device, error) {
	dv := o
	var err error
	dv.History, err = s.eventRepo.FindByDevId(dv.Id)
	if err != nil {
		log.Printf("deviceService.FindByDevId(s.eventRepo.FindByDevId): %s", err)
		return domain.Device{}, err
	}

	if len(dv.History) > 0 {
		latest := dv.History[0]

		for _, event := range dv.History[1:] {
			if event.CreatedDate.After(latest.CreatedDate) {
				latest = event
			}
		}

		dv.Status = latest.Action
	}
	if dv.Status == "" {
		dv.Status = domain.Off
	}
	dv.History = nil
	return dv, nil
}
