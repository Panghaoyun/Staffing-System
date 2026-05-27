package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type ProjectClockService struct {
    projectClockRepo *repository.ProjectClockRepository
}

func NewProjectClockService() *ProjectClockService {
    return &ProjectClockService{
        projectClockRepo: repository.NewProjectClockRepository(),
    }
}

func (s *ProjectClockService) CreateProjectClock(record *model.ProjectClockRecord) error {
    return s.projectClockRepo.Create(record)
}

func (s *ProjectClockService) GetProjectClockByID(id int) (*model.ProjectClockRecord, error) {
    return s.projectClockRepo.GetByID(id)
}

func (s *ProjectClockService) ListProjectClocks(userID *int, team, startDate, endDate string, page, pageSize int) ([]*model.ProjectClockRecord, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.projectClockRepo.List(userID, team, startDate, endDate, page, pageSize)
}

func (s *ProjectClockService) UpdateProjectClock(record *model.ProjectClockRecord) error {
    return s.projectClockRepo.Update(record)
}

func (s *ProjectClockService) DeleteProjectClock(id int) error {
    return s.projectClockRepo.Delete(id)
}

func (s *ProjectClockService) GetProjects() ([]*model.Project, error) {
    return s.projectClockRepo.GetProjects()
}