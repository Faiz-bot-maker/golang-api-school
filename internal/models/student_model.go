package models

import "time"

type StudentResponse struct {
	ID        uint      `json:"id"`
	NIS       string    `json:"nis"`
	FullName  string    `json:"full_name"`
	Gender    string    `json:"gender"`
	BirthDate time.Time `json:"birth_date"`
	Address   string    `json:"address"`
	Class     string    `json:"class"`
}
