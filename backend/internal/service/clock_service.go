package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type ClockService struct {
    clockRepo *repository.ClockRepository
}

func NewClockService() *ClockService {
    return &ClockService{
        clockRepo: repository.NewClockRepository(),
    }
}

func (s *ClockService) CreateClock(record *model.ClockRecord) error {
    return s.clockRepo.Create(record)
}

func (s *ClockService) GetClockByID(id int) (*model.ClockRecord, error) {
    return s.clockRepo.GetByID(id)
}

func (s *ClockService) ListClocks(userID *int, team, startDate, endDate, status string, page, pageSize int) ([]*model.ClockRecord, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.clockRepo.List(userID, team, startDate, endDate, status, page, pageSize)
}

func (s *ClockService) UpdateClock(record *model.ClockRecord) error {
    return s.clockRepo.Update(record)
}

func (s *ClockService) DeleteClock(id int) error {
    return s.clockRepo.Delete(id)
}