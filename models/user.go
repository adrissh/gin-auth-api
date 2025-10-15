package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID         int        `gorm:"primaryKey; autoIncrement" json:"id"`
	Uuid       uuid.UUID  `gorm:"type:uuid; not null" json:"uuid"`
	Username   string     `gorm:"not null; unique" json:"username"`
	Email      string     `gorm:"not null; unique" json:"email"`
	Password   string     `gorm:"not null" json:"password"`
	Name       string     `gorm:"not null" json:"name"`
	Last_login *time.Time `json:"last_login"`
	CreatedAt  time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}
