package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type measurementService struct {
	measurementRepo database.MeasurementRepository
}

type MeasurementService interface {
	Save(o domain.Measurement) (domain.Measurement, error)
	Update(o domain.Measurement) (domain.Measurement, error)
	Delete(id uint64) error
	Find(mId uint64) (interface{}, error)
	FindList(p domain.Pagination, mf domain.MeasurementFilters) (domain.Measurements, error)
}

func NewMeasurementService(ms database.MeasurementRepository) MeasurementService {
	return measurementService{
		measurementRepo: ms,
	}
}

func (s measurementService) Save(o domain.Measurement) (domain.Measurement, error) {
	ms, err := s.measurementRepo.Save(o)
	if err != nil {
		log.Printf("measurementService.Save(s.measurementRepo.Save): %s", err)
		return domain.Measurement{}, err
	}
	return ms, nil
}

func (s measurementService) Update(o domain.Measurement) (domain.Measurement, error) {
	ms, err := s.measurementRepo.Update(o)
	if err != nil {
		log.Printf("measurementService.Update(s.measurementRepo.Update): %s", err)
		return domain.Measurement{}, err
	}

	return ms, nil
}

func (s measurementService) Delete(id uint64) error {
	err := s.measurementRepo.Delete(id)
	if err != nil {
		log.Printf("measurementService.Delete(s.measurementRepo.Delete): %s", err)
		return err
	}

	return nil
}

func (s measurementService) Find(mId uint64) (interface{}, error) {
	ms, err := s.measurementRepo.FindByMesId(mId)
	if err != nil {
		log.Printf("measurementService.FindByMesId(s.measurementRepo.FindByMesId): %s", err)
		return nil, err
	}
	return ms, nil
}

func (s measurementService) FindList(p domain.Pagination, mf domain.MeasurementFilters) (domain.Measurements, error) {
	mss, err := s.measurementRepo.FindList(p, mf)
	if err != nil {
		log.Printf("measurementService.FindList(s.measurementRepo.FindList): %s", err)
		return domain.Measurements{}, err
	}

	return mss, nil
}
