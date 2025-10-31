package model

import "gorm.io/gorm"

type Todo struct {
	gorm.Model
	Title string `json:"title" gorm:"not null"`
	Done  bool   `json:"done"`
}

func (Todo) TableName() string {
	return "todos"
}