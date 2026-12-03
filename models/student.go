package models

import (
	"go.laravel.com/date"
	"time"
)

type Student struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	Sex               string    `json:"sex"`
	BirthDate         date.Date `json:"birth_date"`
	WeightGrams       int64     `json:"weight_grams"`
	HeightMillimeters int64     `json:"height_millimeters"`
	Notes             string    `json:"notes"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
