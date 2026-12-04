package services

import (
	"errors"
	"sync"
	"sync/atomic"

	"go-microservice/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidUser  = errors.New("invalid user")
)

type UserService struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID atomic.Int64
}

func NewUserService() *UserService {
	return &UserService{
		users: make(map[int]models.User),
	}
}

func (s *UserService) Create(user models.User) (models.User, error) {
	if err := user.Validate(); err != nil {
		return models.User{}, ErrInvalidUser
	}

	id := int(s.nextID.Add(1))
	user.ID = id

	s.mu.Lock()
	s.users[id] = user
	s.mu.Unlock()

	return user, nil
}

func (s *UserService) GetByID(id int) (models.User, error) {
	s.mu.RLock()
	user, ok := s.users[id]
	s.mu.RUnlock()

	if !ok {
		return models.User{}, ErrUserNotFound
	}
	return user, nil
}


func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock() 

	result := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

func (s *UserService) Update(id int, user models.User) (models.User, error) {
	if err := user.Validate(); err != nil {
		return models.User{}, ErrInvalidUser
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return models.User{}, ErrUserNotFound
	}

	user.ID = id 
	s.users[id] = user
	return user, nil
}

func (s *UserService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrUserNotFound
	}
	delete(s.users, id) 
	return nil
}