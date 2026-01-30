package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Service defines the interface for todo business logic
type Service interface {
	CreateTodo(req TodoRequest) (*Todo, error)
	GetAllTodos() ([]Todo, error)
	GetFilteredTodos(completed *bool, limit, offset int) ([]Todo, error)
	GetTodoByID(id uint) (*Todo, error)
	UpdateTodo(id uint, req TodoRequest) (*Todo, error)
	DeleteTodo(id uint) error
}

// service implements Service
type service struct {
	repo Repository
}

// NewService creates a new service instance
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// validateTodoRequest validates the TodoRequest
func validateTodoRequest(req TodoRequest) error {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return errors.New("title is required")
	}
	if len(req.Title) > 100 {
		return errors.New("title must be less than 100 characters")
	}
	if len(req.Description) > 500 {
		return errors.New("description must be less than 500 characters")
	}
	return nil
}

func (s *service) CreateTodo(req TodoRequest) (*Todo, error) {
	if err := validateTodoRequest(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Business rule: Prevent creating todos with duplicate titles (case-insensitive)
	existingTodos, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	for _, t := range existingTodos {
		if strings.EqualFold(t.Title, req.Title) {
			return nil, errors.New("a todo with this title already exists")
		}
	}

	todo := &Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
	}
	err = s.repo.Create(todo)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *service) GetAllTodos() ([]Todo, error) {
	return s.GetFilteredTodos(nil, -1, 0)
}

func (s *service) GetFilteredTodos(completed *bool, limit, offset int) ([]Todo, error) {
	// Set defaults and limits
	if limit <= 0 {
		limit = 10 // default
	}
	if limit > 100 {
		limit = 100 // max
	}
	if offset < 0 {
		offset = 0
	}

	return s.repo.GetFiltered(completed, limit, offset)
}

func (s *service) GetTodoByID(id uint) (*Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}
	return todo, nil
}

func (s *service) UpdateTodo(id uint, req TodoRequest) (*Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}

	if err := validateTodoRequest(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Business rule: Cannot change title if todo is completed
	if todo.Completed && req.Title != todo.Title {
		return nil, errors.New("cannot change title of a completed todo")
	}

	// Business rule: Prevent duplicate titles (excluding current todo)
	allTodos, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	for _, t := range allTodos {
		if t.ID != id && strings.EqualFold(t.Title, req.Title) {
			return nil, errors.New("a todo with this title already exists")
		}
	}

	todo.Title = req.Title
	todo.Description = req.Description
	todo.Completed = req.Completed

	err = s.repo.Update(todo)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *service) DeleteTodo(id uint) error {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("todo not found")
		}
		return err
	}

	// Business rule: Cannot delete completed todos
	if todo.Completed {
		return errors.New("cannot delete a completed todo")
	}

	return s.repo.Delete(id)
}