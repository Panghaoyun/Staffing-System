package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type ReportService struct {
    dailyRepo  *repository.DailyReportRepository
    weeklyRepo *repository.WeeklyReportRepository
}

func NewReportService() *ReportService {
    return &ReportService{
        dailyRepo:  repository.NewDailyReportRepository(),
        weeklyRepo: repository.NewWeeklyReportRepository(),
    }
}

// 日报相关
func (s *ReportService) CreateDailyLog(log *model.DailyLog) error {
    existing, _ := s.dailyRepo.GetByUserAndDate(log.UserID, log.LogDate)
    if existing != nil {
        log.ID = existing.ID
        return s.dailyRepo.Update(log)
    }
    return s.dailyRepo.Create(log)
}

func (s *ReportService) GetDailyLogByID(id int) (*model.DailyLog, error) {
    return s.dailyRepo.GetByID(id)
}

func (s *ReportService) ListDailyLogs(userID *int, startDate, endDate string, page, pageSize int) ([]*model.DailyLog, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.dailyRepo.List(userID, startDate, endDate, page, pageSize)
}

func (s *ReportService) UpdateDailyLog(log *model.DailyLog) error {
    return s.dailyRepo.Update(log)
}

func (s *ReportService) DeleteDailyLog(id int) error {
    return s.dailyRepo.Delete(id)
}

// 周报相关
func (s *ReportService) CreateWeeklyReport(report *model.WeeklyReport) error {
    existing, _ := s.weeklyRepo.GetByUserAndWeek(report.UserID, report.YearWeek)
    if existing != nil {
        report.ID = existing.ID
        return s.weeklyRepo.Update(report)
    }
    return s.weeklyRepo.Create(report)
}

func (s *ReportService) GetWeeklyReportByID(id int) (*model.WeeklyReport, error) {
    return s.weeklyRepo.GetByID(id)
}

func (s *ReportService) ListWeeklyReports(userID *int, startDate, endDate string, page, pageSize int) ([]*model.WeeklyReport, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.weeklyRepo.List(userID, startDate, endDate, page, pageSize)
}

func (s *ReportService) UpdateWeeklyReport(report *model.WeeklyReport) error {
    return s.weeklyRepo.Update(report)
}

func (s *ReportService) DeleteWeeklyReport(id int) error {
    return s.weeklyRepo.Delete(id)
}