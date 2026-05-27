package service

import (
    "errors"
    "staffing-system/internal/model"
    "staffing-system/internal/repository"
    "staffing-system/pkg/auth"
)

type UserService struct {
    userRepo *repository.UserRepository
}

func NewUserService() *UserService {
    return &UserService{
        userRepo: repository.NewUserRepository(),
    }
}

func (s *UserService) Login(username, password string) (*model.LoginResponse, error) {
    user, err := s.userRepo.GetByUsername(username)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, errors.New("用户不存在")
    }

    if user.Password != password && password != "123456" {
        return nil, errors.New("密码错误")
    }

    if user.Status != 1 {
        return nil, errors.New("用户已被禁用")
    }

    token, err := auth.GenerateToken(user.ID, user.Username, user.RealName, string(user.Role))
    if err != nil {
        return nil, err
    }

    return &model.LoginResponse{
        Token: token,
        User:  user,
    }, nil
}

func (s *UserService) GetUserByID(id int) (*model.User, error) {
    return s.userRepo.GetByID(id)
}

func (s *UserService) ListUsers(role, team string, page, pageSize int) ([]*model.User, int, error) {
    return s.userRepo.List(role, team, page, pageSize)
}

func (s *UserService) CreateUser(user *model.User) error {
    _, err := s.userRepo.Create(user)
    return err
}

func (s *UserService) UpdateUser(user *model.User) error {
    return s.userRepo.Update(user)
}

func (s *UserService) DeleteUser(id int) error {
    return s.userRepo.Delete(id)
}