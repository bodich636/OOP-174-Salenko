package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type deviceService struct {
	deviceRepo database.DeviceRepository
	roomRepo   database.RoomRepository
	eventRepo  database.EventRepository
}

type DeviceService interface {
	Save(o domain.Device) (domain.Device, error)
	Update(o domain.Device) (domain.Device, error)
	Delete(id uint64) error
	Find(dId uint64) (interface{}, error)
	CurrentDeviceStatus(o domain.Device) (domain.Device, error)
}

func NewDeviceService(dv database.DeviceRepository, rm database.RoomRepository, ev database.EventRepository) DeviceService {
	return deviceService{
		deviceRepo: dv,
		roomRepo:   rm,
		eventRepo:  ev,
	}
}

func (s deviceService) Save(o domain.Device) (domain.Device, error) {
	dv, err := s.deviceRepo.Save(o)
	if err != nil {
		log.Printf("deviceService.Save(s.deviceRepo.Save): %s", err)
		return domain.Device{}, err
	}
	return dv, nil
}

func (s deviceService) Update(o domain.Device) (domain.Device, error) {
	dv, err := s.deviceRepo.Update(o)
	if err != nil {
		log.Printf("deviceService.Update(s.deviceRepo.Update): %s", err)
		return domain.Device{}, err
	}
	dv.History, err = s.eventRepo.FindByDevId(dv.Id)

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

func (s deviceService) Delete(id uint64) error {
	err := s.deviceRepo.Delete(id)
	if err != nil {
		log.Printf("deviceService.Delete(s.deviceRepo.Delete): %s", err)
		return err
	}

	return nil
}

func (s deviceService) Find(dId uint64) (interface{}, error) {
	dv, err := s.deviceRepo.FindByDevId(dId)
	if err != nil {
		log.Printf("deviceService.FindByRoomId(s.deviceRepo.FindByDeviceId): %s", err)
		return nil, err
	}
	ndv, err := s.CurrentDeviceStatus(dv)
	if err != nil {
		log.Printf("deviceService.CurrentDeviceStaus(s.deviceRepo.FindByDeviceId): %s", err)
		return nil, err
	}
	dv.History = ndv.History
	dv.Status = ndv.Status
	//dv.History, err = s.eventRepo.FindByDevId(dv.Id)
	//if err != nil {
	//	log.Printf("deviceService.FindByDevId(s.eventRepo.FindByDevId): %s", err)
	//	return nil, err
	//}
	//
	//if len(dv.History) > 0 {
	//	latest := dv.History[0]
	//
	//	for _, event := range dv.History[1:] {
	//		if event.CreatedDate.After(latest.CreatedDate) {
	//			latest = event
	//		}
	//	}
	//
	//	dv.Status = latest.Action
	//}
	//if dv.Status == "" {
	//	dv.Status = domain.Off
	//}
	return dv, nil
}

func (s deviceService) CurrentDeviceStatus(o domain.Device) (domain.Device, error) {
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

func (s deviceService) CurrentDevicesStatusCollection(devices []domain.Device) ([]domain.Device, error) {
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
