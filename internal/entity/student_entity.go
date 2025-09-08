package entity

import "time"

type Student struct {
	ID        uint      `gorm:"column:id;primaryKey" json:"id"`
	NIS       string    `gorm:"column:nis" json:"nis"`
	FullName  string    `gorm:"column:full_name" json:"full_name"`
	Gender    string    `gorm:"column:gender" json:"gender"`
	BirthDate time.Time `gorm:"column:birth_date" json:"birth_date"`
	Address   string    `gorm:"column:address" json:"address"`
	Class     string    `gorm:"column:class" json:"class"`
}

// pastikan sesuai dengan nama tabel di database kamu
func (Student) TableName() string {
	return "students"
}
