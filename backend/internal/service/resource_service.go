package service

import (
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
)

type ResourceService struct {
    resourceRepo *repository.ResourceRepository
}

func NewResourceService() *ResourceService {
    return &ResourceService{
        resourceRepo: repository.NewResourceRepository(),
    }
}

func (s *ResourceService) CreateResource(resource *model.Resource) error {
    return s.resourceRepo.CreateResource(resource)
}

func (s *ResourceService) GetResourceByID(id int) (*model.Resource, error) {
    return s.resourceRepo.GetResourceByID(id)
}

func (s *ResourceService) ListResources(resourceType string, page, pageSize int) ([]*model.Resource, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.resourceRepo.ListResources(resourceType, page, pageSize)
}

func (s *ResourceService) UpdateResource(resource *model.Resource) error {
    return s.resourceRepo.UpdateResource(resource)
}

func (s *ResourceService) DeleteResource(id int) error {
    return s.resourceRepo.DeleteResource(id)
}

func (s *ResourceService) CreateBooking(booking *model.ResourceBooking) error {
    return s.resourceRepo.CreateBooking(booking)
}

func (s *ResourceService) ListBookings(resourceID, userID *int, startDate, endDate string, page, pageSize int) ([]*model.ResourceBooking, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.resourceRepo.ListBookings(resourceID, userID, startDate, endDate, page, pageSize)
}

func (s *ResourceService) UpdateBookingStatus(id int, status string) error {
    return s.resourceRepo.UpdateBookingStatus(id, status)
}

func (s *ResourceService) DeleteBooking(id int) error {
    return s.resourceRepo.DeleteBooking(id)
}

func (s *ResourceService) AddResourceLog(log *model.ResourceLog) error {
    return s.resourceRepo.AddResourceLog(log)
}

func (s *ResourceService) ListResourceLogs(resourceID *int, startDate, endDate string, page, pageSize int) ([]*model.ResourceLog, int, error) {
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    return s.resourceRepo.ListResourceLogs(resourceID, startDate, endDate, page, pageSize)
}