package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"todo-app/backend/internal/service"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

// GetAllTodos 获取所有任务
func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.GetAllTodos()
	if err != nil {
		http.Error(w, "获取任务失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

// GetTodo 获取单个任务
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		http.Error(w, "无效的任务ID", http.StatusBadRequest)
		return
	}

	todo, err := h.service.GetTodoByID(id)
	if err != nil {
		http.Error(w, "任务不存在", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// CreateTodo 创建新任务
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求数据格式错误", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "任务标题不能为空", http.StatusBadRequest)
		return
	}

	todo, err := h.service.CreateTodo(req.Title, req.Done)
	if err != nil {
		http.Error(w, "创建任务失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// UpdateTodo 更新任务
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		http.Error(w, "无效的任务ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Title string `json:"title"`
		Done  *bool  `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求数据格式错误", http.StatusBadRequest)
		return
	}

	// 获取现有任务
	existingTodo, err := h.service.GetTodoByID(id)
	if err != nil {
		http.Error(w, "任务不存在", http.StatusNotFound)
		return
	}

	// 只更新提供的字段
	title := existingTodo.Title
	done := existingTodo.Done

	if req.Title != "" {
		title = req.Title
	}
	if req.Done != nil {
		done = *req.Done
	}

	todo, err := h.service.UpdateTodo(id, title, done)
	if err != nil {
		http.Error(w, "更新任务失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// DeleteTodo 删除任务
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		http.Error(w, "无效的任务ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteTodo(id)
	if err != nil {
		http.Error(w, "删除任务失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ClearCompletedTodos 清除已完成任务
func (h *TodoHandler) ClearCompletedTodos(w http.ResponseWriter, r *http.Request) {
	err := h.service.ClearCompletedTodos()
	if err != nil {
		http.Error(w, "清除已完成任务失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// extractIDFromPath 从URL路径中提取任务ID
func (h *TodoHandler) extractIDFromPath(path string) (uint, error) {
	// 假设路径格式为 /api/todos/123
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		return 0, strconv.ErrSyntax
	}

	idStr := parts[2]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint(id), nil
}