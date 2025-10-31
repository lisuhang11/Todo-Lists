package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		// 创建一个响应写入器包装器来捕获状态码
		ww := &responseWriterWrapper{ResponseWriter: w, statusCode: http.StatusOK}

		// 处理请求
		next.ServeHTTP(ww, r)

		// 记录请求信息
		duration := time.Since(startTime)
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, ww.statusCode, duration)
	})
}

// responseWriterWrapper 是 http.ResponseWriter 的包装器，用于捕获状态码
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriterWrapper) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}