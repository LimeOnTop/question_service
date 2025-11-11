package models

import "time"

type Answer struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	QuestionID int64     `json:"question_id" gorm:"not null;index"`
	UserID     string    `json:"user_id" gorm:"type:uuid;not null"`
	Text       string    `json:"text" gorm:"type:text;not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"not null;default:now()"`
}
