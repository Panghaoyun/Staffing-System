package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type WeeklyReportService struct {
    weeklyRepo *repository.WeeklyReportRepository
}

func NewWeeklyReportService() *WeeklyReportService {
    return &WeeklyReportService{
        weeklyRepo: repository.NewWeeklyReportRepository(),
    }
}

func (s *WeeklyReportService) CreateWeeklyReport(report *model.WeeklyReport) error {
    existing, _ := s.weeklyRepo.GetByUserAndWeek(report.UserID, report.YearWeek)
    if existing != nil {
        report.ID = existing.ID
        return s.weeklyRepo.Update(report)
    }
    err := s.weeklyRepo.Create(report)
    return err
}

func (s *WeeklyReportService) GetWeeklyReportByID(id int) (*model.WeeklyReport, error) {
    return s.weeklyRepo.GetByID(id)
}

func (s *WeeklyReportService) ListWeeklyReports(userID *int, startDate, endDate string, page, pageSize int) ([]*model.WeeklyReport, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.weeklyRepo.List(userID, startDate, endDate, page, pageSize)
}

func (s *WeeklyReportService) UpdateWeeklyReport(report *model.WeeklyReport) error {
    return s.weeklyRepo.Update(report)
}

func (s *WeeklyReportService) DeleteWeeklyReport(id int) error {
    return s.weeklyRepo.Delete(id)
}