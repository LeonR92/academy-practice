package users

import "time"

type User struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	Email     string    `gorm:"uniqueIndex;not null"`
	DOB       string    //YYYY-MM-DD
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
	IsActive  bool      `gorm:"default:true"`
}
