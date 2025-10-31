package repository

import (
	"todo-app/backend/internal/model"

	"gorm.io/gorm"
)

type TodoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

// GetAll 获取所有未删除的任务
func (r *TodoRepository) GetAll() ([]model.Todo, error) {
	var todos []model.Todo
	result := r.db.Where("deleted_at IS NULL").Find(&todos)
	return todos, result.Error
}

// GetByID 根据ID获取任务
func (r *TodoRepository) GetByID(id uint) (*model.Todo, error) {
	var todo model.Todo
	result := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&todo)
	if result.Error != nil {
		return nil, result.Error
	}
	return &todo, nil
}

// Create 创建新任务
func (r *TodoRepository) Create(todo *model.Todo) error {
	return r.db.Create(todo).Error
}

// Update 更新任务
func (r *TodoRepository) Update(todo *model.Todo) error {
	return r.db.Save(todo).Error
}

// Delete 软删除任务
func (r *TodoRepository) Delete(id uint) error {
	return r.db.Delete(&model.Todo{}, id).Error
}

// DeleteCompleted 批量删除已完成的任务
func (r *TodoRepository) DeleteCompleted() error {
	return r.db.Where("done = ? AND deleted_at IS NULL", true).Delete(&model.Todo{}).Error
}