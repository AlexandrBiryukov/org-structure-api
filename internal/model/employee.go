package model

import "time"

type Employee struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	DepartmentID int64      `json:"department_id" gorm:"index;not null"`
	FullName     string     `json:"full_name" gorm:"type:varchar(200);not null"`
	Position     string     `json:"position" gorm:"type:varchar(200);not null"`
	HiredAt      *time.Time `json:"hired_at" gorm:"type:date"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
}
