package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type DailyReportService struct {
    dailyRepo *repository.DailyReportRepository
}

func NewDailyReportService() *DailyReportService {
    return &DailyReportService{
        dailyRepo: repository.NewDailyReportRepository(),
    }
}

func (s *DailyReportService) CreateDailyLog(log *model.DailyLog) error {
    existing, _ := s.dailyRepo.GetByUserAndDate(log.UserID, log.LogDate)
    if existing != nil {
        log.ID = existing.ID
        return s.dailyRepo.Update(log)
    }
    err := s.dailyRepo.Create(log)
    return err
}

func (s *DailyReportService) GetDailyLogByID(id int) (*model.DailyLog, error) {
    return s.dailyRepo.GetByID(id)
}

func (s *DailyReportService) ListDailyLogs(userID *int, startDate, endDate string, page, pageSize int) ([]*model.DailyLog, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.dailyRepo.List(userID, startDate, endDate, page, pageSize)
}

func (s *DailyReportService) UpdateDailyLog(log *model.DailyLog) error {
    return s.dailyRepo.Update(log)
}

func (s *DailyReportService) DeleteDailyLog(id int) error {
    return s.dailyRepo.Delete(id)
}