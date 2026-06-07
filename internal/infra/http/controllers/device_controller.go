package controllers

import (
	"errors"
	"log"
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type DeviceController struct {
	deviceService app.DeviceService
	roomService   app.RoomService
}

func NewDeviceController(dv app.DeviceService, rm app.RoomService) DeviceController {
	return DeviceController{
		deviceService: dv,
		roomService:   rm,
	}
}

func (c DeviceController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dv, err := requests.Bind(r, requests.DeviceRequest{}, domain.Device{})
		if err != nil {
			log.Printf("DeviceController.Save(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		dv.OrgId = org.Id

		dv, err = c.deviceService.Save(dv)
		if err != nil {
			log.Printf("DeviceController.Save(c.deviceService.Save): %s", err)
			InternalServerError(w, err)
			return
		}

		deviceDto := resources.DeviceDto{}
		deviceDto = deviceDto.DomainToDto(dv)
		Success(w, deviceDto)
	}
}

func (c DeviceController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		//room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		newDevice, err := requests.Bind(r,
			requests.DeviceRequest{},
			domain.Device{})
		if err != nil {
			log.Printf("DeviceController.Update(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		if newDevice.RoomId != nil {
			room, err := c.roomService.Find(*newDevice.RoomId)
			if err != nil {
				log.Printf("DeviceController.Update(c.rmService.GetById): %s", err)
				BadRequest(w, errors.New("room not found"))
				return
			}

			rm, ok := room.(domain.Room)
			if !ok {
				InternalServerError(w, errors.New("invalid room type"))
				return
			}

			if rm.OrgId != org.Id {
				Forbidden(w, errors.New("room does not belong to organization"))
				return
			}
		}

		//if org.Rooms.RoomId != newDevice.RoomId{}

		//device.RoomId = newDevice.RoomId
		device.InvNumb = newDevice.InvNumb
		device.SerNumb = newDevice.SerNumb
		device.Char = newDevice.Char
		device.Category = newDevice.Category
		device.Units = newDevice.Units
		device.PowerConsum = newDevice.PowerConsum

		device, err = c.deviceService.Update(device)
		if err != nil {
			log.Printf("DeviceController.Update(c.deviceService.Update): %s", err)
			InternalServerError(w, err)
			return
		}

		Success(w, resources.DeviceDto{}.DomainToDto(device))
	}
}

func (c DeviceController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		device := r.Context().Value(DeviceKey).(domain.Device)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		Success(w, resources.DeviceDto{}.DomainToDto(device))
	}
}

func (c DeviceController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		device := r.Context().Value(DeviceKey).(domain.Device)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		err := c.deviceService.Delete(device.Id)
		if err != nil {
			log.Printf("deviceService.Delete(s.deviceRepo.Delete): %s", err)
			return
		}

		noContent(w)
	}
}
