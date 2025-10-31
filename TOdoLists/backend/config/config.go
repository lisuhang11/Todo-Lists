package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ServerPort string
	DBConfig   DBConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func LoadConfig() *Config {
	// 尝试从.env文件加载环境变量
	loadEnvFile(".env")

	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBConfig: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", "root"),
			DBName:   getEnv("DB_NAME", "todo"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loadEnvFile 从.env文件中加载环境变量
func loadEnvFile(filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		// 如果文件不存在或无法打开，只记录错误而不中断程序
		fmt.Printf("警告: 无法打开%s文件: %v\n", filePath, err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 移除引号（如果有）
		if len(value) > 1 && ((value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}

		// 设置环境变量
		err := os.Setenv(key, value)
		if err != nil {
			fmt.Printf("警告: 无法设置环境变量 %s: %v\n", key, err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("警告: 读取%s文件时出错: %v\n", filePath, err)
	}
}

// GetDSN 生成数据库连接字符串
func (c *Config) GetDSN() string {
	db := c.DBConfig
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		db.User, db.Password, db.Host, db.Port, db.DBName)
}