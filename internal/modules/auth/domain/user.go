package domain

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        string    `json:"id" db:"id" gorm:"primaryKey;type:varchar(255)"`
	Email     string    `json:"email" db:"email" gorm:"uniqueIndex;not null"`
	Password  string    `json:"-" db:"password" gorm:"not null"`
	Name      string    `json:"name" db:"name" gorm:"not null"`
	IsActive  bool      `json:"is_active" db:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}

func (u *User) HashPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}
