package service

import (
	"todo-app/backend/internal/model"
	"todo-app/backend/internal/repository"
)

type TodoService struct {
	repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

// GetAllTodos 获取所有任务
func (s *TodoService) GetAllTodos() ([]model.Todo, error) {
	return s.repo.GetAll()
}

// GetTodoByID 根据ID获取任务
func (s *TodoService) GetTodoByID(id uint) (*model.Todo, error) {
	return s.repo.GetByID(id)
}

// CreateTodo 创建新任务
func (s *TodoService) CreateTodo(title string, done bool) (*model.Todo, error) {
	todo := &model.Todo{
		Title: title,
		Done:  done,
	}
	err := s.repo.Create(todo)
	return todo, err
}

// UpdateTodo 更新任务
func (s *TodoService) UpdateTodo(id uint, title string, done bool) (*model.Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	todo.Title = title
	todo.Done = done

	err = s.repo.Update(todo)
	return todo, err
}

// DeleteTodo 删除任务
func (s *TodoService) DeleteTodo(id uint) error {
	// 先检查任务是否存在
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// ToggleTodoStatus 切换任务状态
func (s *TodoService) ToggleTodoStatus(id uint) (*model.Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	todo.Done = !todo.Done
	err = s.repo.Update(todo)
	return todo, err
}

// ClearCompletedTodos 清除已完成任务
func (s *TodoService) ClearCompletedTodos() error {
	return s.repo.DeleteCompleted()
}
