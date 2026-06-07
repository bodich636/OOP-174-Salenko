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

type MeasurementController struct {
	measurementService app.MeasurementService
}

func NewMeasurementController(ms app.MeasurementService) MeasurementController {
	return MeasurementController{
		measurementService: ms,
	}
}

func (c MeasurementController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ms, err := requests.Bind(r, requests.MeasurementRequest{}, domain.Measurement{})
		if err != nil {
			log.Printf("DeviceController.Save(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		dev := r.Context().Value(DeviceKey).(domain.Device)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if dev.Category != "SENSOR" {
			Forbidden(w, errors.New("cannot complete this action, invalid device type"))
			return
		}
		if dev.Status == domain.Off {
			Forbidden(w, errors.New("cannot complete this action, turn on the device"))
			return
		}

		ms.DeviceId = dev.Id
		ms.RoomId = room.Id

		ms, err = c.measurementService.Save(ms)
		if err != nil {
			log.Printf("MeasurementController.Save(c.MeasurementService.Save): %s", err)
			InternalServerError(w, err)
			return
		}

		measurementDto := resources.MeasurementDto{}
		measurementDto = measurementDto.DomainToDto(ms)
		Success(w, measurementDto)
	}
}

func (c MeasurementController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		measurement := r.Context().Value(MeasurementKey).(domain.Measurement)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		Success(w, resources.MeasurementDto{}.DomainToDto(measurement))
	}
}

func (c MeasurementController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		//measurement := r.Context().Value(MeasurementKey).(domain.Measurement)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		//pg, err := requests.PaginationRequest(r)
		//if err != nil {
		//	BadRequest(w, err)
		//	return
		//}
		//
		//mf, err := requests.MeasurementFilterRequest(r)
		//if err != nil {
		//	BadRequest(w, err)
		//	return
		//}
	}
}

func (c MeasurementController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		measurement := r.Context().Value(MeasurementKey).(domain.Measurement)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		newMeasurement, err := requests.Bind(r,
			requests.MeasurementRequest{},
			domain.Measurement{})
		if err != nil {
			log.Printf("MeasurementController.Update(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		//measurement.DeviceId = newMeasurement.DeviceId
		//measurement.RoomId = newMeasurement.RoomId
		measurement.Value = newMeasurement.Value

		measurement, err = c.measurementService.Update(measurement)
		if err != nil {
			log.Printf("MeasurementController.Update(c.MeasurementService.Update): %s", err)
			InternalServerError(w, err)
			return
		}

		Success(w, resources.MeasurementDto{}.DomainToDto(measurement))
	}
}

func (c MeasurementController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		org := r.Context().Value(OrgKey).(domain.Organization)
		room := r.Context().Value(RoomKey).(domain.Room)
		device := r.Context().Value(DeviceKey).(domain.Device)
		measurement := r.Context().Value(MeasurementKey).(domain.Measurement)

		if user.Id != org.UserId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != room.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}
		if org.Id != device.OrgId {
			Forbidden(w, errors.New("access denied"))
			return
		}

		err := c.measurementService.Delete(measurement.Id)
		if err != nil {
			log.Printf("measurementService.Delete(s.measurementRepo.Delete): %s", err)
			return
		}

		noContent(w)
	}
}
