package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"todo-app/backend/config"
	"todo-app/backend/internal/api"
	"todo-app/backend/internal/model"
	"todo-app/backend/internal/repository"
	"todo-app/backend/internal/service"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// CORS中间件
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 连接数据库
	db, err := gorm.Open(mysql.Open(cfg.GetDSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败: ", err)
	}

	// 自动迁移数据库结构
	if err := db.AutoMigrate(&model.Todo{}); err != nil {
		log.Fatal("数据库迁移失败: ", err)
	}

	// 初始化存储库、服务和处理器
	todoRepo := repository.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepo)
	todoHandler := api.NewTodoHandler(todoService)

	// 设置路由
	mux := http.NewServeMux()

	// API路由组
	mux.HandleFunc("/api/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			todoHandler.GetAllTodos(w, r)
		case "POST":
			todoHandler.CreateTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// 单个任务的路由，使用路径参数
	mux.HandleFunc("/api/todos/", func(w http.ResponseWriter, r *http.Request) {
		// 如果请求路径正好是 /api/todos/，重定向到 /api/todos
		if r.URL.Path == "/api/todos/" {
			http.Redirect(w, r, "/api/todos", http.StatusPermanentRedirect)
			return
		}
		
		// 处理路径参数的单个任务操作
		switch r.Method {
		case "GET":
			todoHandler.GetTodo(w, r)
		case "PUT":
			todoHandler.UpdateTodo(w, r)
		case "DELETE":
			todoHandler.DeleteTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// 静态文件服务处理函数
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 如果是API请求，保持原有处理
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": "Todo API Server",
				"version": "1.0.0",
				"endpoints": map[string]string{
					"GET /api/todos":              "获取所有任务",
					"POST /api/todos":             "创建新任务",
					"GET /api/todos/:id":          "获取单个任务",
					"PUT /api/todos/:id":          "更新任务",
					"DELETE /api/todos/:id":       "删除任务",
					"DELETE /api/todos/clear-completed": "清除已完成任务",
				},
			})
			return
		}

		// 确定前端文件路径（相对于后端目录）
		frontendDir := filepath.Join("..", "frontend")
		filePath := r.URL.Path
		if filePath == "/" {
			filePath = "/index.html"
		}

		// 构建完整文件路径
		fullPath := filepath.Join(frontendDir, filePath)

		// 检查文件是否存在
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			// 如果文件不存在，返回index.html以支持SPA路由
			indexPath := filepath.Join(frontendDir, "index.html")
			if _, err := os.Stat(indexPath); err == nil {
				http.ServeFile(w, r, indexPath)
				return
			}
			http.Error(w, "文件不存在", http.StatusNotFound)
			return
		}

		// 提供静态文件
		http.ServeFile(w, r, fullPath)
	})

	// 清除已完成任务的路由
	mux.HandleFunc("/api/todos/clear-completed", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			todoHandler.ClearCompletedTodos(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// 添加CORS中间件
	handler := corsMiddleware(mux)

	// 启动服务器
	addr := ":" + cfg.ServerPort
	log.Printf("服务器启动在 %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal("启动服务器失败: ", err)
	}
}