package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Business struct {
	gorm.Model
	Id           uuid.UUID `gorm:"column:id;primary_key;index"`
	BusinessName string    `gorm:"column:business_name"`
	AddressID    string    `gorm:"column:address_id"`
	Tel          string    `gorm:"column:house_no;size:10"`
	Fax          string    `gorm:"column:house_no;size:10"`
	
}

func (Business) TableName() string {
	return "business"
}

func (a *Business) BeforeCreate(*gorm.DB) (err error) {
	if uuid.Equal(a.Id, uuid.Nil) {
		a.Id = uuid.NewV4()
	}
	return nil
}
